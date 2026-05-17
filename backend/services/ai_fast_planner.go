package services

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"mahasiswa-management/backend/models"
)

type FastPlanner struct {
	jurusanService   AgentJurusanService
	mahasiswaService MahasiswaInsightsService
	fallback         AgentPlanner
}

type MahasiswaInsightsService interface {
	FindDuplicateNames(ctx context.Context) ([]DuplicateNameGroup, error)
}

func NewFastPlanner(jurusanService AgentJurusanService, mahasiswaService MahasiswaInsightsService, fallback AgentPlanner) *FastPlanner {
	return &FastPlanner{jurusanService: jurusanService, mahasiswaService: mahasiswaService, fallback: fallback}
}

func (p *FastPlanner) Plan(ctx context.Context, request AgentRequest) (AgentPlan, error) {
	if shouldExportData(request.Prompt) {
		return planExportData(request.Prompt, request.Mode), nil
	}
	if shouldRejectDuplicateNIMOperation(request.Prompt) {
		return planRejectDuplicateNIMOperation(), nil
	}
	if shouldBulkDeleteAllMahasiswa(request.Prompt) {
		return planBulkDeleteAllMahasiswa(request.Mode), nil
	}
	if shouldCreateDummyMahasiswa(request.Prompt) && request.FileContent == "" {
		return p.planDummyMahasiswa(ctx, request)
	}
	return p.fallback.Plan(ctx, request)
}

func shouldExportData(prompt string) bool {
	value := strings.ToLower(prompt)
	hasExport := strings.Contains(value, "export") || strings.Contains(value, "ekspor") || strings.Contains(value, "download")
	hasKnownEntity := strings.Contains(value, "mahasiswa") || strings.Contains(value, "siswa") || strings.Contains(value, "jurusan")
	return hasExport && hasKnownEntity
}

func planExportData(prompt string, mode string) AgentPlan {
	format := extractExportFormat(prompt)
	value := strings.ToLower(prompt)
	entity := "mahasiswa"
	tool := "export_mahasiswa"
	filename := "data-mahasiswa"
	sort := "nama"
	if strings.Contains(value, "jurusan") {
		entity = "jurusan"
		tool = "export_jurusan"
		filename = "data-jurusan"
		sort = "nama_jurusan"
	}
	reply := fmt.Sprintf("Saya siapkan export semua data %s ke %s. Jalankan action plan untuk mengunduh file.", entity, strings.ToUpper(format))
	if mode == AgentModeFullAccess {
		reply = fmt.Sprintf("Saya akan export semua data %s ke %s dan file akan langsung diunduh.", entity, strings.ToUpper(format))
	}
	return AgentPlan{
		Reply: reply,
		Actions: []AgentAction{
			{
				Tool:    tool,
				Summary: fmt.Sprintf("Export data %s ke %s.", entity, strings.ToUpper(format)),
				Arguments: map[string]any{
					"format":   format,
					"filename": filename,
					"sort":     sort,
					"order":    "asc",
				},
			},
		},
		Warnings: []string{fmt.Sprintf("Export memakai endpoint backend list %s, bukan query database dari frontend.", entity)},
	}
}

func extractExportFormat(prompt string) string {
	value := strings.ToLower(prompt)
	switch {
	case strings.Contains(value, "csv"):
		return "csv"
	case strings.Contains(value, "excel") || strings.Contains(value, "xlsx") || strings.Contains(value, "xls"):
		return "excel"
	case strings.Contains(value, "pdf"):
		return "pdf"
	case strings.Contains(value, "json"):
		return "json"
	default:
		return "csv"
	}
}

func formatDuplicateNameReply(groups []DuplicateNameGroup) string {
	var builder strings.Builder
	builder.WriteString("Saya menemukan nama mahasiswa yang duplikat:\n")
	for _, group := range groups {
		builder.WriteString(fmt.Sprintf("- %s: %d data", group.Nama, group.Total))
		if len(group.NIMs) > 0 {
			builder.WriteString(" (NIM: ")
			builder.WriteString(strings.Join(group.NIMs, ", "))
			builder.WriteString(")")
		}
		builder.WriteString("\n")
	}
	return strings.TrimSpace(builder.String())
}

func shouldRejectDuplicateNIMOperation(prompt string) bool {
	value := strings.ToLower(prompt)
	hasDuplicate := strings.Contains(value, "duplikat") || strings.Contains(value, "duplicate") || strings.Contains(value, "ganda")
	hasNIM := strings.Contains(value, "nim")
	hasRiskyAction := strings.Contains(value, "hapus") || strings.Contains(value, "delete") || strings.Contains(value, "update")
	return hasDuplicate && hasNIM && hasRiskyAction
}

func planRejectDuplicateNIMOperation() AgentPlan {
	return AgentPlan{
		Reply:   "Saya tidak menjalankan aksi karena NIM mahasiswa didesain unik di database. Data NIM duplikat tidak seharusnya ada pada workflow aplikasi ini.",
		Actions: []AgentAction{},
		Warnings: []string{
			"Kolom NIM memiliki unique constraint, jadi penghapusan NIM duplikat bukan operasi normal aplikasi.",
			"Jika kamu curiga ada data corrupt, cek daftar mahasiswa atau cari NIM spesifik terlebih dahulu.",
		},
	}
}

func shouldBulkDeleteAllMahasiswa(prompt string) bool {
	value := strings.ToLower(prompt)
	hasDelete := strings.Contains(value, "hapus") || strings.Contains(value, "delete") || strings.Contains(value, "bersihkan")
	hasMahasiswa := strings.Contains(value, "mahasiswa") || strings.Contains(value, "siswa")
	hasAll := strings.Contains(value, "semua") || strings.Contains(value, "seluruh") || strings.Contains(value, "all")
	hasDuplicateContext := strings.Contains(value, "duplikat") || strings.Contains(value, "duplicate") || strings.Contains(value, "ganda")
	return hasDelete && hasMahasiswa && hasAll && !hasDuplicateContext
}

func planBulkDeleteAllMahasiswa(mode string) AgentPlan {
	reply := "Saya siapkan action plan untuk menghapus semua data mahasiswa. Jalankan hanya jika kamu sudah yakin."
	if mode == AgentModeFullAccess {
		reply = "Saya akan menghapus semua data mahasiswa melalui backend service."
	}
	return AgentPlan{
		Reply: reply,
		Actions: []AgentAction{
			{
				Tool:    "bulk_delete_mahasiswa",
				Summary: "Hapus semua data mahasiswa melalui service backend.",
				Arguments: map[string]any{
					"confirm_all": true,
					"sort":        "created_at",
					"order":       "asc",
				},
			},
		},
		Warnings: []string{
			"Penghapusan massal bersifat permanen dan tidak dapat dikembalikan.",
			"Action tetap memakai backend REST/service yang di-whitelist, bukan raw SQL atau query dari frontend.",
		},
	}
}

func (p *FastPlanner) planDummyMahasiswa(ctx context.Context, request AgentRequest) (AgentPlan, error) {
	jurusan, total, _, err := p.jurusanService.List(ctx, ListParams{Page: 1, Limit: 100, Sort: "nama_jurusan", Order: "asc"})
	if err != nil {
		return AgentPlan{}, err
	}
	if total == 0 || len(jurusan) == 0 {
		return AgentPlan{}, NewValidationError(map[string]string{"jurusan": "Belum ada jurusan. Buat jurusan dulu sebelum generate mahasiswa dummy"})
	}

	selectedJurusan := selectDummyJurusan(jurusan, request)
	count := extractRequestedCount(request.Prompt)
	items := make([]map[string]any, 0, count)
	nimSeed := strconv.FormatInt(time.Now().UnixNano(), 36)
	for index := 0; index < count; index++ {
		items = append(items, dummyMahasiswaItem(index, selectedJurusan.ID, nimSeed))
	}

	return AgentPlan{
		Reply: fmt.Sprintf("Saya siapkan %d data mahasiswa dummy memakai jurusan %s.", count, selectedJurusan.NamaJurusan),
		Actions: []AgentAction{
			{
				Tool:      "bulk_create_mahasiswa",
				Summary:   fmt.Sprintf("Buat %d mahasiswa dummy untuk testing.", count),
				Arguments: map[string]any{"items": items},
			},
		},
		Warnings: []string{"Fast path aktif: prompt dummy/testing diproses lokal agar response cepat."},
	}, nil
}

func shouldCreateDummyMahasiswa(prompt string) bool {
	value := strings.ToLower(prompt)
	hasMahasiswa := strings.Contains(value, "mahasiswa") || strings.Contains(value, "siswa")
	hasCreate := strings.Contains(value, "buat") || strings.Contains(value, "generate") || strings.Contains(value, "tambahkan")
	hasDummy := strings.Contains(value, "dummy") || strings.Contains(value, "dumy") || strings.Contains(value, "random") || strings.Contains(value, "testing") || strings.Contains(value, "contoh")
	return hasMahasiswa && hasCreate && hasDummy
}

func selectDummyJurusan(jurusan []models.Jurusan, request AgentRequest) models.Jurusan {
	contextText := strings.ToLower(request.Prompt + "\n" + request.ConversationContext)
	for _, item := range jurusan {
		if strings.Contains(contextText, strings.ToLower(item.NamaJurusan)) {
			return item
		}
	}
	if id := extractReferencedJurusanID(contextText); id > 0 {
		for _, item := range jurusan {
			if item.ID == id {
				return item
			}
		}
	}
	return jurusan[0]
}

func extractReferencedJurusanID(value string) uint {
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`jurusan[^\d]{0,20}id\s*#?\s*(\d+)`),
		regexp.MustCompile(`id\s*#?\s*(\d+)`),
	}
	for _, pattern := range patterns {
		matches := pattern.FindStringSubmatch(value)
		if len(matches) < 2 {
			continue
		}
		id, err := strconv.Atoi(matches[1])
		if err == nil && id > 0 {
			return uint(id)
		}
	}
	return 0
}

func extractRequestedCount(prompt string) int {
	matches := regexp.MustCompile(`\d+`).FindString(prompt)
	if matches == "" {
		return 1
	}
	var count int
	if _, err := fmt.Sscanf(matches, "%d", &count); err != nil || count < 1 {
		return 1
	}
	if count > 50 {
		return 50
	}
	return count
}

func dummyMahasiswaItem(index int, jurusanID uint, nimSeed string) map[string]any {
	names := []string{
		"Raka Pratama",
		"Anisa Putri",
		"Bagas Saputra",
		"Dinda Maharani",
		"Fajar Nugraha",
		"Nabila Azzahra",
		"Reno Firmansyah",
		"Salsa Kirana",
	}
	name := names[index%len(names)]
	birthYear := 2002 + (index % 5)
	birthDate := time.Date(birthYear, time.Month((index%12)+1), (index%24)+1, 0, 0, 0, 0, time.UTC)
	age := time.Now().Year() - birthYear
	nim := fmt.Sprintf("AI%s%02d", strings.ToUpper(nimSeed), index+1)

	return map[string]any{
		"nim":           nim,
		"nama":          name,
		"umur":          age,
		"tanggal_lahir": birthDate.Format("2006-01-02"),
		"alamat":        fmt.Sprintf("Jl. Akademik No. %d", index+1),
		"email":         fmt.Sprintf("ai.%d.%d@example.com", time.Now().UnixNano()%100000, index+1),
		"jurusan_id":    jurusanID,
	}
}
