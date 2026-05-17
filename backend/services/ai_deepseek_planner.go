package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type DeepSeekPlanner struct {
	apiKey          string
	baseURL         string
	model           string
	httpClient      *http.Client
	toolCatalog     AgentToolCatalog
	contextProvider AgentContextProvider
}

func NewDeepSeekPlanner(apiKey string, baseURL string, model string) *DeepSeekPlanner {
	if baseURL == "" {
		baseURL = "https://api.deepseek.com"
	}
	if model == "" {
		model = "deepseek-v4-flash"
	}
	return &DeepSeekPlanner{
		apiKey:      apiKey,
		baseURL:     strings.TrimRight(baseURL, "/"),
		model:       model,
		httpClient:  &http.Client{Timeout: 90 * time.Second},
		toolCatalog: DefaultAgentToolCatalog(),
	}
}

func (p *DeepSeekPlanner) WithContextProvider(provider AgentContextProvider) *DeepSeekPlanner {
	p.contextProvider = provider
	return p
}

func (p *DeepSeekPlanner) Plan(ctx context.Context, request AgentRequest) (AgentPlan, error) {
	if strings.TrimSpace(p.apiKey) == "" {
		return AgentPlan{}, NewValidationError(map[string]string{"deepseek": "DEEPSEEK_API_KEY belum diatur di backend"})
	}

	appContext := ""
	if p.contextProvider != nil {
		value, err := p.contextProvider.Build(ctx)
		if err != nil {
			return AgentPlan{}, err
		}
		appContext = value
	}

	maxTokens := 1200
	if strings.TrimSpace(request.FileContent) != "" {
		maxTokens = 6000
	}

	plan, err := p.requestPlan(ctx, request, appContext, maxTokens)
	if err != nil {
		return AgentPlan{}, err
	}
	if shouldImportMahasiswaFromFile(request) && !hasWriteMahasiswaImportAction(plan) {
		strictRequest := request
		strictRequest.Prompt = "PENTING: user ingin memasukkan/import data mahasiswa dari file ke aplikasi. Jangan gunakan analyze_uploaded_file. Wajib kembalikan action bulk_create_mahasiswa berisi items valid dari file. Jika ada baris tidak valid, lewati baris itu dan tulis warnings. Prompt asli: " + request.Prompt
		plan, err = p.requestPlan(ctx, strictRequest, appContext, maxTokens)
		if err != nil {
			return AgentPlan{}, err
		}
	}
	return plan, nil
}

func (p *DeepSeekPlanner) requestPlan(ctx context.Context, request AgentRequest, appContext string, maxTokens int) (AgentPlan, error) {
	payload := deepSeekChatRequest{
		Model: p.model,
		Messages: []deepSeekMessage{
			{Role: "system", Content: agentSystemPrompt(p.toolCatalog)},
			{Role: "user", Content: buildAgentUserPrompt(request, appContext)},
		},
		Temperature:    0.2,
		MaxTokens:      maxTokens,
		Thinking:       map[string]string{"type": "disabled"},
		ResponseFormat: map[string]string{"type": "json_object"},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return AgentPlan{}, err
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return AgentPlan{}, err
	}
	httpRequest.Header.Set("Authorization", "Bearer "+p.apiKey)
	httpRequest.Header.Set("Content-Type", "application/json")

	response, err := p.httpClient.Do(httpRequest)
	if err != nil {
		if isTimeoutError(err) {
			return AgentPlan{}, NewAIProviderError("DeepSeek timeout. Coba ulangi prompt yang lebih singkat atau tunggu beberapa saat.")
		}
		return AgentPlan{}, NewAIProviderError("DeepSeek tidak bisa dihubungi: " + err.Error())
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return AgentPlan{}, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return AgentPlan{}, NewAIProviderError(fmt.Sprintf("DeepSeek mengembalikan status %d: %s", response.StatusCode, limitText(string(responseBody), 400)))
	}

	var chatResponse deepSeekChatResponse
	if err := json.Unmarshal(responseBody, &chatResponse); err != nil {
		return AgentPlan{}, err
	}
	if len(chatResponse.Choices) == 0 {
		return AgentPlan{}, NewAIProviderError("DeepSeek tidak mengembalikan response")
	}

	content, err := extractJSONContent(chatResponse.Choices[0].Message.Content)
	if err != nil {
		return AgentPlan{}, err
	}
	var plan AgentPlan
	if err := json.Unmarshal([]byte(content), &plan); err != nil {
		return AgentPlan{}, NewValidationError(map[string]string{
			"agent": "Response AI tidak sesuai format action plan. Coba ulangi prompt atau gunakan file CSV/XLSX jika PDF tidak terbaca rapi.",
		})
	}
	if strings.TrimSpace(plan.Reply) == "" {
		plan.Reply = "Saya menyiapkan action plan sesuai prompt."
	}
	plan = normalizeModelGeneratedPlan(plan)
	return plan, nil
}

type deepSeekChatRequest struct {
	Model          string            `json:"model"`
	Messages       []deepSeekMessage `json:"messages"`
	Temperature    float64           `json:"temperature"`
	MaxTokens      int               `json:"max_tokens"`
	Thinking       map[string]string `json:"thinking"`
	ResponseFormat map[string]string `json:"response_format"`
}

type deepSeekMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type deepSeekChatResponse struct {
	Choices []struct {
		Message deepSeekMessage `json:"message"`
	} `json:"choices"`
}

func agentSystemPrompt(catalog AgentToolCatalog) string {
	return `Kamu adalah AI Agent untuk Sistem Manajemen Data Mahasiswa.
Kamu hanya boleh mengembalikan JSON valid tanpa markdown.
Schema response:
{
  "reply": "jawaban singkat untuk user",
  "warnings": ["catatan risiko atau data ambigu"],
  "actions": [
    {
      "tool": "nama_tool_whitelist",
      "summary": "ringkasan aksi",
      "arguments": {}
    }
  ]
}

TOOL CATALOG:
` + RenderAgentToolCatalog(catalog) + `

Jangan pernah membuat raw SQL, shell command, akses env, atau tool di luar whitelist.
Semua payload mahasiswa wajib memakai field: nim, nama, umur, tanggal_lahir format YYYY-MM-DD, alamat, email optional, jurusan_id.
Semua payload jurusan wajib memakai field: nama_jurusan, fakultas, jenjang.
Jika user meminta data random/dummy/testing/contoh, kamu boleh membuat data realistis yang lengkap.
Jika membuat data mahasiswa dan user tidak menyebut jurusan_id, gunakan jurusan dari APP CONTEXT jika tersedia; jika tidak tersedia, gunakan tool search_jurusan dulu.
Gunakan CONVERSATION CONTEXT untuk memahami follow-up pendek seperti "ya betul", "sama seperti tadi", "buatkan sama", atau hanya menyebut nama entity.
Jika percakapan sebelumnya sedang membahas pembuatan jurusan, prompt lanjutan yang hanya berisi nama seperti "Sistem Informasi" tetap harus dipahami sebagai nama_jurusan, bukan mahasiswa.
Jika user meminta jurusan baru dengan fakultas/jenjang sama seperti jurusan lain di APP CONTEXT, gunakan nilai fakultas dan jenjang jurusan tersebut untuk create_jurusan.
Jika user meminta pencarian data, gunakan tool read yang paling spesifik dan jawab dari APP CONTEXT jika konteks sudah cukup.
Jika user meminta follow-up seperti "hapus yang tadi" atau "sisakan satu", gunakan APP CONTEXT terakhir dalam request untuk menyusun action plan yang eksplisit.
Jika APP CONTEXT berisi "Nama mahasiswa duplikat" dan user meminta cari/cek/lihat nama duplikat, reply wajib mencantumkan nama, total data, dan NIM dari APP CONTEXT.
Jika user meminta hapus/bersihkan/rapikan nama duplikat atau meminta "sisakan satu", gunakan tool cleanup_duplicate_mahasiswa_names, bukan menyusun banyak delete_mahasiswa manual.
Jika user eksplisit meminta hapus semua/seluruh data mahasiswa, gunakan tool bulk_delete_mahasiswa dengan confirm_all true.
Jika user upload file dan meminta masukkan/import/tambahkan data mahasiswa ke app, jangan gunakan analyze_uploaded_file sebagai aksi akhir. Gunakan bulk_create_mahasiswa dengan items lengkap dari file; analyze_uploaded_file hanya boleh dipakai jika user memang minta analisis saja.
Jika data tidak lengkap dan user tidak meminta random/dummy/testing/contoh, jangan menebak terlalu jauh; masukkan warning dan action preview yang aman.
Untuk operasi destructive, reply wajib menyebut dampak dan actions wajib eksplisit.`
}

func buildAgentUserPrompt(request AgentRequest, appContext string) string {
	var builder strings.Builder
	builder.WriteString("Mode: ")
	builder.WriteString(request.Mode)
	if strings.TrimSpace(appContext) != "" {
		builder.WriteString("\n\nAPP CONTEXT dari backend REST/service saat ini:\n")
		builder.WriteString(appContext)
	}
	if strings.TrimSpace(request.ConversationContext) != "" {
		builder.WriteString("\n\nCONVERSATION CONTEXT dari chat terakhir:\n")
		builder.WriteString(limitText(request.ConversationContext, 4000))
	}
	builder.WriteString("\nPrompt user:\n")
	builder.WriteString(request.Prompt)
	if request.FileName != "" && request.FileContent != "" {
		builder.WriteString("\n\nFile uploaded: ")
		builder.WriteString(request.FileName)
		builder.WriteString("\nExtracted content:\n")
		builder.WriteString(request.FileContent)
	}
	return builder.String()
}

func extractJSONContent(content string) (string, error) {
	content = strings.TrimSpace(content)
	lower := strings.ToLower(content)
	if strings.HasPrefix(lower, "```json") {
		content = strings.TrimSpace(content[len("```json"):])
	} else if strings.HasPrefix(content, "```") {
		content = strings.TrimSpace(content[len("```"):])
	}
	if strings.HasSuffix(content, "```") {
		content = strings.TrimSpace(content[:len(content)-len("```")])
	}
	if strings.HasPrefix(content, "{") && strings.HasSuffix(content, "}") {
		return content, nil
	}

	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start >= 0 && end > start {
		return strings.TrimSpace(content[start : end+1]), nil
	}
	return "", NewValidationError(map[string]string{
		"agent": "Response AI tidak berisi JSON action plan yang valid",
	})
}

func normalizeModelGeneratedPlan(plan AgentPlan) AgentPlan {
	if hasAgentTool(plan, "cleanup_duplicate_mahasiswa_names") {
		plan.Reply = "Saya menyiapkan action plan cleanup duplikat nama mahasiswa. Jumlah data yang benar akan dihitung oleh backend saat action plan dieksekusi."
		plan.Warnings = []string{
			"Penghapusan data bersifat permanen dan tidak dapat dikembalikan.",
			"Backend akan menyisakan satu data pertama per nama berdasarkan urutan NIM.",
		}
	}
	return plan
}

func hasAgentTool(plan AgentPlan, tool string) bool {
	for _, action := range plan.Actions {
		if action.Tool == tool {
			return true
		}
	}
	return false
}

func hasWriteMahasiswaImportAction(plan AgentPlan) bool {
	return hasAgentTool(plan, "bulk_create_mahasiswa") || hasAgentTool(plan, "create_mahasiswa")
}

func shouldImportMahasiswaFromFile(request AgentRequest) bool {
	if strings.TrimSpace(request.FileContent) == "" {
		return false
	}
	value := strings.ToLower(request.Prompt)
	hasMahasiswa := strings.Contains(value, "mahasiswa") || strings.Contains(value, "siswa")
	hasImport := strings.Contains(value, "masukan") ||
		strings.Contains(value, "masukkan") ||
		strings.Contains(value, "input") ||
		strings.Contains(value, "import") ||
		strings.Contains(value, "tambahkan") ||
		strings.Contains(value, "tambah") ||
		strings.Contains(value, "buat")
	return hasMahasiswa && hasImport
}

func isTimeoutError(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Timeout() {
		return true
	}
	return false
}
