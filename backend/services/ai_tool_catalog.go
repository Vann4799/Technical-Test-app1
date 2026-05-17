package services

import (
	"encoding/json"
	"strings"
)

type AgentToolCatalog struct {
	Tools []AgentToolDefinition `json:"tools"`
}

type AgentToolDefinition struct {
	Name              string         `json:"name"`
	Description       string         `json:"description"`
	RequiredArguments []string       `json:"required_arguments,omitempty"`
	OptionalArguments []string       `json:"optional_arguments,omitempty"`
	ArgumentsSchema   map[string]any `json:"arguments_schema,omitempty"`
	Risk              string         `json:"risk"`
}

func DefaultAgentToolCatalog() AgentToolCatalog {
	return AgentToolCatalog{
		Tools: []AgentToolDefinition{
			{
				Name:        "list_jurusan",
				Description: "Ambil daftar jurusan dengan pagination dan sorting.",
				OptionalArguments: []string{
					"page", "limit", "sort", "order",
				},
				ArgumentsSchema: map[string]any{
					"page":  "number, default 1",
					"limit": "number, default 10",
					"sort":  "nama_jurusan|created_at",
					"order": "asc|desc",
				},
				Risk: "read",
			},
			{
				Name:              "search_jurusan",
				Description:       "Cari jurusan berdasarkan nama jurusan, fakultas, atau jenjang.",
				RequiredArguments: []string{"search"},
				OptionalArguments: []string{"page", "limit", "sort", "order"},
				ArgumentsSchema: map[string]any{
					"search": "string",
					"page":   "number, default 1",
					"limit":  "number, default 10",
					"sort":   "nama_jurusan|created_at",
					"order":  "asc|desc",
				},
				Risk: "read",
			},
			{
				Name:              "create_jurusan",
				Description:       "Buat data jurusan baru.",
				RequiredArguments: []string{"nama_jurusan", "fakultas", "jenjang"},
				ArgumentsSchema: map[string]any{
					"nama_jurusan": "string, minimal 3 karakter, unique",
					"fakultas":     "string",
					"jenjang":      "string, contoh S1/D3/S2",
				},
				Risk: "write",
			},
			{
				Name:              "create_mahasiswa",
				Description:       "Buat satu data mahasiswa.",
				RequiredArguments: []string{"nim", "nama", "umur", "tanggal_lahir", "alamat", "jurusan_id"},
				OptionalArguments: []string{"email"},
				ArgumentsSchema: map[string]any{
					"nim":           "string, unique",
					"nama":          "string",
					"umur":          "number > 0",
					"tanggal_lahir": "YYYY-MM-DD",
					"alamat":        "string",
					"email":         "string email optional",
					"jurusan_id":    "number, id jurusan yang sudah ada",
				},
				Risk: "write",
			},
			{
				Name:              "bulk_create_mahasiswa",
				Description:       "Buat banyak data mahasiswa sekaligus dari prompt atau file.",
				RequiredArguments: []string{"items"},
				ArgumentsSchema: map[string]any{
					"items": "array of create_mahasiswa payload",
				},
				Risk: "write",
			},
			{
				Name:              "update_mahasiswa",
				Description:       "Update data mahasiswa berdasarkan id mahasiswa.",
				RequiredArguments: []string{"id", "nim", "nama", "umur", "tanggal_lahir", "alamat", "jurusan_id"},
				OptionalArguments: []string{"email"},
				ArgumentsSchema: map[string]any{
					"id":            "number",
					"nim":           "string",
					"nama":          "string",
					"umur":          "number > 0",
					"tanggal_lahir": "YYYY-MM-DD",
					"alamat":        "string",
					"email":         "string email optional",
					"jurusan_id":    "number",
				},
				Risk: "destructive",
			},
			{
				Name:              "delete_mahasiswa",
				Description:       "Hapus satu mahasiswa berdasarkan id atau nim.",
				RequiredArguments: []string{"nim"},
				OptionalArguments: []string{"id"},
				ArgumentsSchema: map[string]any{
					"id":  "number optional jika nim tersedia",
					"nim": "string optional jika id tersedia",
				},
				Risk: "destructive",
			},
			{
				Name:              "bulk_delete_mahasiswa",
				Description:       "Hapus banyak mahasiswa melalui backend service. Gunakan untuk perintah hapus semua mahasiswa atau hapus mahasiswa berdasarkan filter yang jelas.",
				RequiredArguments: []string{"confirm_all"},
				OptionalArguments: []string{"search", "jurusan_id", "sort", "order"},
				ArgumentsSchema: map[string]any{
					"confirm_all": "boolean true jika user eksplisit meminta hapus semua mahasiswa tanpa filter",
					"search":      "string optional untuk membatasi nama/NIM",
					"jurusan_id":  "number optional untuk membatasi jurusan",
					"sort":        "nama|nim|created_at",
					"order":       "asc|desc",
				},
				Risk: "destructive",
			},
			{
				Name:              "search_mahasiswa",
				Description:       "Cari mahasiswa berdasarkan nama atau NIM, bisa filter jurusan.",
				RequiredArguments: []string{"search"},
				OptionalArguments: []string{"jurusan_id", "page", "limit", "sort", "order"},
				ArgumentsSchema: map[string]any{
					"search":     "string",
					"jurusan_id": "number optional",
					"page":       "number, default 1",
					"limit":      "number, default 10",
					"sort":       "nama|nim|created_at",
					"order":      "asc|desc",
				},
				Risk: "read",
			},
			{
				Name:              "list_mahasiswa",
				Description:       "Ambil daftar mahasiswa dengan search/filter/sort/pagination.",
				OptionalArguments: []string{"search", "jurusan_id", "page", "limit", "sort", "order"},
				ArgumentsSchema: map[string]any{
					"search":     "string optional",
					"jurusan_id": "number optional",
					"page":       "number, default 1",
					"limit":      "number, default 10",
					"sort":       "nama|nim|created_at",
					"order":      "asc|desc",
				},
				Risk: "read",
			},
			{
				Name:              "export_mahasiswa",
				Description:       "Export data mahasiswa ke file yang bisa didownload frontend. Gunakan saat user meminta export/download data mahasiswa ke CSV, Excel, PDF, atau JSON.",
				RequiredArguments: []string{"format"},
				OptionalArguments: []string{"search", "jurusan_id", "sort", "order", "filename"},
				ArgumentsSchema: map[string]any{
					"format":     "csv|excel|pdf|json",
					"search":     "string optional",
					"jurusan_id": "number optional",
					"sort":       "nama|nim|created_at",
					"order":      "asc|desc",
					"filename":   "string optional tanpa ekstensi",
				},
				Risk: "read",
			},
			{
				Name:              "export_jurusan",
				Description:       "Export data jurusan ke file yang bisa didownload frontend. Gunakan saat user meminta export/download data jurusan ke CSV, Excel, PDF, atau JSON.",
				RequiredArguments: []string{"format"},
				OptionalArguments: []string{"search", "sort", "order", "filename"},
				ArgumentsSchema: map[string]any{
					"format":   "csv|excel|pdf|json",
					"search":   "string optional",
					"sort":     "nama_jurusan|fakultas|jenjang|created_at",
					"order":    "asc|desc",
					"filename": "string optional tanpa ekstensi",
				},
				Risk: "read",
			},
			{
				Name:        "find_duplicate_mahasiswa_names",
				Description: "Cari nama mahasiswa yang duplikat memakai query backend, termasuk daftar NIM per nama.",
				Risk:        "read",
			},
			{
				Name:        "cleanup_duplicate_mahasiswa_names",
				Description: "Hapus data mahasiswa dengan nama duplikat dan sisakan satu data per nama berdasarkan urutan NIM.",
				Risk:        "destructive",
			},
			{
				Name:        "dashboard_summary",
				Description: "Ambil ringkasan total mahasiswa, total jurusan, dan distribusi jurusan.",
				Risk:        "read",
			},
			{
				Name:              "analyze_uploaded_file",
				Description:       "Analisa konten file CSV/XLSX/PDF yang sudah diekstrak backend.",
				RequiredArguments: []string{"file_name"},
				Risk:              "read",
			},
		},
	}
}

func RenderAgentToolCatalog(catalog AgentToolCatalog) string {
	raw, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return `{"tools":[]}`
	}
	return strings.TrimSpace(string(raw))
}
