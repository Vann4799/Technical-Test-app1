package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"mahasiswa-management/backend/models"
)

type AgentJurusanService interface {
	Create(ctx context.Context, input JurusanInput) (*models.Jurusan, error)
	List(ctx context.Context, params ListParams) ([]models.Jurusan, int64, ListParams, error)
}

type AgentMahasiswaService interface {
	Create(ctx context.Context, input MahasiswaInput) (*models.Mahasiswa, error)
	Update(ctx context.Context, id uint, input MahasiswaInput) (*models.Mahasiswa, error)
	Delete(ctx context.Context, id uint) error
	FindByNIM(ctx context.Context, nim string) (*models.Mahasiswa, error)
	FindDuplicateNames(ctx context.Context) ([]DuplicateNameGroup, error)
	List(ctx context.Context, params MahasiswaListParams) ([]models.Mahasiswa, int64, MahasiswaListParams, error)
}

type ActionExecutor struct {
	jurusanService   AgentJurusanService
	mahasiswaService AgentMahasiswaService
}

func NewActionExecutor(jurusanService AgentJurusanService, mahasiswaService AgentMahasiswaService) *ActionExecutor {
	return &ActionExecutor{jurusanService: jurusanService, mahasiswaService: mahasiswaService}
}

func (e *ActionExecutor) Execute(ctx context.Context, plan AgentPlan) (AgentExecutionResult, error) {
	result := AgentExecutionResult{}
	for _, action := range plan.Actions {
		switch action.Tool {
		case "create_jurusan":
			if err := e.createJurusan(ctx, action.Arguments); err != nil {
				result.Failed++
				return result, err
			}
			result.Created++
		case "create_mahasiswa":
			if err := e.createMahasiswa(ctx, action.Arguments); err != nil {
				result.Failed++
				return result, err
			}
			result.Created++
		case "bulk_create_mahasiswa":
			created, err := e.bulkCreateMahasiswa(ctx, action.Arguments)
			if err != nil {
				result.Failed++
				return result, err
			}
			result.Created += created
		case "update_mahasiswa":
			if err := e.updateMahasiswa(ctx, action.Arguments); err != nil {
				result.Failed++
				return result, err
			}
			result.Updated++
		case "delete_mahasiswa":
			if err := e.deleteMahasiswa(ctx, action.Arguments); err != nil {
				result.Failed++
				return result, err
			}
			result.Deleted++
		case "bulk_delete_mahasiswa":
			deleted, details, err := e.bulkDeleteMahasiswa(ctx, action.Arguments)
			if err != nil {
				result.Failed++
				return result, err
			}
			result.Deleted += deleted
			result.Details = append(result.Details, details)
		case "find_duplicate_mahasiswa_names":
			details, err := e.findDuplicateMahasiswaNames(ctx)
			if err != nil {
				result.Failed++
				return result, err
			}
			result.Details = append(result.Details, details)
		case "cleanup_duplicate_mahasiswa_names":
			deleted, details, err := e.cleanupDuplicateMahasiswaNames(ctx)
			if err != nil {
				result.Failed++
				return result, err
			}
			result.Deleted += deleted
			result.Details = append(result.Details, details)
		case "list_mahasiswa", "search_mahasiswa":
			details, err := e.listMahasiswa(ctx, action.Arguments)
			if err != nil {
				result.Failed++
				return result, err
			}
			result.Details = append(result.Details, details)
		case "export_mahasiswa":
			exportFile, details, err := e.exportMahasiswa(ctx, action.Arguments)
			if err != nil {
				result.Failed++
				return result, err
			}
			result.ExportFile = exportFile
			result.Details = append(result.Details, details)
		case "export_jurusan":
			exportFile, details, err := e.exportJurusan(ctx, action.Arguments)
			if err != nil {
				result.Failed++
				return result, err
			}
			result.ExportFile = exportFile
			result.Details = append(result.Details, details)
		case "list_jurusan", "search_jurusan", "dashboard_summary", "analyze_uploaded_file":
			result.Details = append(result.Details, fmt.Sprintf("Tool %s hanya menghasilkan konteks/preview.", action.Tool))
		default:
			return result, NewValidationError(map[string]string{"tool": "Tool AI tidak diizinkan: " + action.Tool})
		}
	}
	return result, nil
}

func (e *ActionExecutor) exportJurusan(ctx context.Context, args map[string]any) (*AgentExportFile, string, error) {
	var payload struct {
		Format   string `json:"format"`
		Filename string `json:"filename"`
		Search   string `json:"search"`
		Sort     string `json:"sort"`
		Order    string `json:"order"`
	}
	if err := decodeAgentArgs(args, &payload); err != nil {
		return nil, "", err
	}
	format := normalizeExportFormat(payload.Format)
	if format == "" {
		return nil, "", NewValidationError(map[string]string{"format": "Format export harus csv, excel, pdf, atau json"})
	}
	sort := strings.TrimSpace(payload.Sort)
	if sort == "" {
		sort = "nama_jurusan"
	}
	order := strings.TrimSpace(payload.Order)
	if order == "" {
		order = "asc"
	}
	data, total, _, err := e.jurusanService.List(ctx, ListParams{
		Search: payload.Search,
		Page:   1,
		Limit:  10000,
		Sort:   sort,
		Order:  order,
	})
	if err != nil {
		return nil, "", err
	}
	filename := strings.TrimSpace(payload.Filename)
	if filename == "" {
		filename = "data-jurusan"
	}
	rows := make([]map[string]any, 0, len(data))
	for _, item := range data {
		rows = append(rows, map[string]any{
			"ID":           item.ID,
			"Nama Jurusan": item.NamaJurusan,
			"Fakultas":     item.Fakultas,
			"Jenjang":      item.Jenjang,
			"Dibuat":       item.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	exportFile := &AgentExportFile{
		Entity:   "jurusan",
		Format:   format,
		Filename: filename,
		Title:    "Data Jurusan",
		Rows:     rows,
	}
	return exportFile, fmt.Sprintf("File export %s untuk %d data jurusan siap didownload.", strings.ToUpper(format), total), nil
}

func (e *ActionExecutor) exportMahasiswa(ctx context.Context, args map[string]any) (*AgentExportFile, string, error) {
	var payload struct {
		Format   string `json:"format"`
		Filename string `json:"filename"`
	}
	if err := decodeAgentArgs(args, &payload); err != nil {
		return nil, "", err
	}
	format := normalizeExportFormat(payload.Format)
	if format == "" {
		return nil, "", NewValidationError(map[string]string{"format": "Format export harus csv, excel, pdf, atau json"})
	}

	params, err := decodeMahasiswaListArgs(args)
	if err != nil {
		return nil, "", err
	}
	params.Page = 1
	params.Limit = 10000
	data, total, _, err := e.mahasiswaService.List(ctx, params)
	if err != nil {
		return nil, "", err
	}
	filename := strings.TrimSpace(payload.Filename)
	if filename == "" {
		filename = "data-mahasiswa"
	}
	rows := make([]map[string]any, 0, len(data))
	for _, item := range data {
		rows = append(rows, map[string]any{
			"ID":            item.ID,
			"NIM":           item.NIM,
			"Nama":          item.Nama,
			"Umur":          item.Umur,
			"Tanggal Lahir": item.TanggalLahir.Format("2006-01-02"),
			"Alamat":        item.Alamat,
			"Email":         item.Email,
			"Jurusan":       item.Jurusan.NamaJurusan,
			"Fakultas":      item.Jurusan.Fakultas,
			"Jenjang":       item.Jurusan.Jenjang,
		})
	}
	exportFile := &AgentExportFile{
		Entity:   "mahasiswa",
		Format:   format,
		Filename: filename,
		Title:    "Data Mahasiswa",
		Rows:     rows,
	}
	return exportFile, fmt.Sprintf("File export %s untuk %d data mahasiswa siap didownload.", strings.ToUpper(format), total), nil
}

func normalizeExportFormat(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "csv":
		return "csv"
	case "xls", "xlsx", "excel":
		return "excel"
	case "pdf":
		return "pdf"
	case "json":
		return "json"
	default:
		return ""
	}
}

func (e *ActionExecutor) listMahasiswa(ctx context.Context, args map[string]any) (string, error) {
	params, err := decodeMahasiswaListArgs(args)
	if err != nil {
		return "", err
	}
	data, total, normalized, err := e.mahasiswaService.List(ctx, params)
	if err != nil {
		return "", err
	}
	return formatMahasiswaListDetails(data, total, normalized), nil
}

func (e *ActionExecutor) findDuplicateMahasiswaNames(ctx context.Context) (string, error) {
	groups, err := e.mahasiswaService.FindDuplicateNames(ctx)
	if err != nil {
		return "", err
	}
	if len(groups) == 0 {
		return "Tidak ditemukan nama mahasiswa duplikat.", nil
	}
	return formatDuplicateNameReply(groups), nil
}

func decodeMahasiswaListArgs(args map[string]any) (MahasiswaListParams, error) {
	var payload struct {
		Search    string `json:"search"`
		JurusanID uint   `json:"jurusan_id"`
		Page      int    `json:"page"`
		Limit     int    `json:"limit"`
		Sort      string `json:"sort"`
		Order     string `json:"order"`
	}
	if err := decodeAgentArgs(args, &payload); err != nil {
		return MahasiswaListParams{}, err
	}
	params := MahasiswaListParams{
		ListParams: ListParams{
			Search: payload.Search,
			Page:   payload.Page,
			Limit:  payload.Limit,
			Sort:   payload.Sort,
			Order:  payload.Order,
		},
	}
	if payload.JurusanID > 0 {
		params.JurusanID = &payload.JurusanID
	}
	if params.Page == 0 {
		params.Page = 1
	}
	if params.Limit == 0 {
		params.Limit = 10
	}
	if params.Sort == "" {
		params.Sort = "nama"
	}
	if params.Order == "" {
		params.Order = "asc"
	}
	return params, nil
}

func formatMahasiswaListDetails(data []models.Mahasiswa, total int64, params MahasiswaListParams) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("Total mahasiswa: %d", total))
	if params.JurusanID != nil {
		builder.WriteString(fmt.Sprintf(" di jurusan ID %d", *params.JurusanID))
	}
	if params.Search != "" {
		builder.WriteString(fmt.Sprintf(" untuk pencarian %q", params.Search))
	}
	builder.WriteString(".")
	if len(data) == 0 {
		builder.WriteString("\nTidak ada data mahasiswa yang cocok.")
		return builder.String()
	}
	builder.WriteString("\n")
	for _, item := range data {
		jurusanName := "-"
		if item.Jurusan.NamaJurusan != "" {
			jurusanName = item.Jurusan.NamaJurusan
		}
		builder.WriteString(fmt.Sprintf("- %s - %s (%s)\n", item.NIM, item.Nama, jurusanName))
	}
	return strings.TrimSpace(builder.String())
}

func (e *ActionExecutor) cleanupDuplicateMahasiswaNames(ctx context.Context) (int, string, error) {
	groups, err := e.mahasiswaService.FindDuplicateNames(ctx)
	if err != nil {
		return 0, "", err
	}
	deleted := 0
	for _, group := range groups {
		if len(group.NIMs) < 2 {
			continue
		}
		for _, nim := range group.NIMs[1:] {
			if err := e.deleteMahasiswa(ctx, map[string]any{"nim": nim}); err != nil {
				return deleted, "", err
			}
			deleted++
		}
	}
	return deleted, fmt.Sprintf("Cleanup duplikat nama mahasiswa selesai. %d data dihapus dan satu data per nama disisakan.", deleted), nil
}

func (e *ActionExecutor) bulkDeleteMahasiswa(ctx context.Context, args map[string]any) (int, string, error) {
	var payload struct {
		ConfirmAll bool `json:"confirm_all"`
	}
	if err := decodeAgentArgs(args, &payload); err != nil {
		return 0, "", err
	}
	params, err := decodeMahasiswaListArgs(args)
	if err != nil {
		return 0, "", err
	}
	hasFilter := strings.TrimSpace(params.Search) != "" || params.JurusanID != nil
	if !hasFilter && !payload.ConfirmAll {
		return 0, "", NewValidationError(map[string]string{
			"confirm_all": "confirm_all wajib true untuk hapus semua mahasiswa tanpa filter",
		})
	}

	params.Page = 1
	params.Limit = 10000
	if params.Sort == "" {
		params.Sort = "created_at"
	}
	if params.Order == "" {
		params.Order = "asc"
	}
	data, total, _, err := e.mahasiswaService.List(ctx, params)
	if err != nil {
		return 0, "", err
	}
	if total > int64(len(data)) {
		return 0, "", NewValidationError(map[string]string{
			"limit": "Jumlah data terlalu besar untuk bulk delete sekali jalan. Gunakan filter jurusan atau search.",
		})
	}

	deleted := 0
	for _, item := range data {
		if err := e.mahasiswaService.Delete(ctx, item.ID); err != nil {
			return deleted, "", err
		}
		deleted++
	}
	scope := "semua mahasiswa"
	if params.JurusanID != nil {
		scope = fmt.Sprintf("mahasiswa di jurusan ID %d", *params.JurusanID)
	}
	if strings.TrimSpace(params.Search) != "" {
		scope = fmt.Sprintf("mahasiswa yang cocok dengan pencarian %q", params.Search)
	}
	return deleted, fmt.Sprintf("Bulk delete %s selesai. %d data dihapus melalui backend service.", scope, deleted), nil
}

func (e *ActionExecutor) createJurusan(ctx context.Context, args map[string]any) error {
	var input JurusanInput
	if err := decodeAgentArgs(args, &input); err != nil {
		return err
	}
	_, err := e.jurusanService.Create(ctx, input)
	return err
}

func (e *ActionExecutor) createMahasiswa(ctx context.Context, args map[string]any) error {
	input, err := decodeMahasiswaArgs(args)
	if err != nil {
		return err
	}
	_, err = e.mahasiswaService.Create(ctx, input)
	return err
}

func (e *ActionExecutor) bulkCreateMahasiswa(ctx context.Context, args map[string]any) (int, error) {
	var payload struct {
		Items []map[string]any `json:"items"`
	}
	if err := decodeAgentArgs(args, &payload); err != nil {
		return 0, err
	}
	if len(payload.Items) == 0 {
		return 0, NewValidationError(map[string]string{"items": "Data mahasiswa wajib diisi"})
	}
	created := 0
	for _, item := range payload.Items {
		input, err := decodeMahasiswaArgs(item)
		if err != nil {
			return created, err
		}
		if _, err := e.createMahasiswaWithGeneratedNIMRetry(ctx, input); err != nil {
			return created, err
		}
		created++
	}
	return created, nil
}

func (e *ActionExecutor) createMahasiswaWithGeneratedNIMRetry(ctx context.Context, input MahasiswaInput) (*models.Mahasiswa, error) {
	mahasiswa, err := e.mahasiswaService.Create(ctx, input)
	if err == nil {
		return mahasiswa, nil
	}
	if !isDuplicateNIMValidation(err) || !isAIGeneratedNIM(input.NIM) {
		return nil, err
	}
	for attempt := 1; attempt <= 5; attempt++ {
		input.NIM = generateAIMahasiswaNIM(attempt)
		mahasiswa, err = e.mahasiswaService.Create(ctx, input)
		if err == nil {
			return mahasiswa, nil
		}
		if !isDuplicateNIMValidation(err) {
			return nil, err
		}
	}
	return nil, err
}

func isDuplicateNIMValidation(err error) bool {
	var validation ValidationError
	if !errors.As(err, &validation) {
		return false
	}
	value := strings.ToLower(validation.Fields["nim"])
	return strings.Contains(value, "digunakan") || strings.Contains(value, "exists") || strings.Contains(value, "duplicate")
}

func isAIGeneratedNIM(nim string) bool {
	return strings.HasPrefix(strings.ToUpper(strings.TrimSpace(nim)), "AI")
}

func generateAIMahasiswaNIM(attempt int) string {
	seed := strings.ToUpper(strconv.FormatInt(time.Now().UnixNano(), 36))
	return fmt.Sprintf("AI%s%02d", seed, attempt)
}

func (e *ActionExecutor) updateMahasiswa(ctx context.Context, args map[string]any) error {
	var payload struct {
		ID uint `json:"id"`
	}
	if err := decodeAgentArgs(args, &payload); err != nil {
		return err
	}
	if payload.ID == 0 {
		return NewValidationError(map[string]string{"id": "ID mahasiswa wajib diisi"})
	}
	input, err := decodeMahasiswaArgs(args)
	if err != nil {
		return err
	}
	_, err = e.mahasiswaService.Update(ctx, payload.ID, input)
	return err
}

func (e *ActionExecutor) deleteMahasiswa(ctx context.Context, args map[string]any) error {
	var payload struct {
		ID  uint   `json:"id"`
		NIM string `json:"nim"`
	}
	if err := decodeAgentArgs(args, &payload); err != nil {
		return err
	}
	if payload.ID == 0 && payload.NIM != "" {
		mahasiswa, err := e.mahasiswaService.FindByNIM(ctx, payload.NIM)
		if err != nil {
			return err
		}
		payload.ID = mahasiswa.ID
	}
	if payload.ID == 0 {
		return NewValidationError(map[string]string{"id": "ID mahasiswa wajib diisi"})
	}
	return e.mahasiswaService.Delete(ctx, payload.ID)
}

func decodeMahasiswaArgs(args map[string]any) (MahasiswaInput, error) {
	var payload struct {
		NIM          string `json:"nim"`
		Nama         string `json:"nama"`
		Umur         int    `json:"umur"`
		TanggalLahir string `json:"tanggal_lahir"`
		Alamat       string `json:"alamat"`
		Email        string `json:"email"`
		JurusanID    uint   `json:"jurusan_id"`
	}
	if err := decodeAgentArgs(args, &payload); err != nil {
		return MahasiswaInput{}, err
	}
	birthDate, err := time.Parse("2006-01-02", payload.TanggalLahir)
	if err != nil {
		return MahasiswaInput{}, NewValidationError(map[string]string{"tanggal_lahir": "Tanggal lahir harus format YYYY-MM-DD"})
	}
	return MahasiswaInput{
		NIM:          payload.NIM,
		Nama:         payload.Nama,
		Umur:         payload.Umur,
		TanggalLahir: birthDate,
		Alamat:       payload.Alamat,
		Email:        payload.Email,
		JurusanID:    payload.JurusanID,
	}, nil
}

func decodeAgentArgs(args map[string]any, target any) error {
	raw, err := json.Marshal(args)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return NewValidationError(map[string]string{"arguments": "Format arguments AI tidak valid"})
	}
	return nil
}
