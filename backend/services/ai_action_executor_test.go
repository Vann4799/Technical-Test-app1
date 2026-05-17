package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"mahasiswa-management/backend/models"
)

type fakeAgentMahasiswaService struct {
	created          []MahasiswaInput
	deleted          []uint
	duplicates       []DuplicateNameGroup
	listData         []models.Mahasiswa
	listTotal        int64
	lastListParams   MahasiswaListParams
	duplicateNIMOnce bool
}

func (f *fakeAgentMahasiswaService) Create(ctx context.Context, input MahasiswaInput) (*models.Mahasiswa, error) {
	if f.duplicateNIMOnce {
		f.duplicateNIMOnce = false
		return nil, NewValidationError(map[string]string{"nim": "NIM sudah digunakan"})
	}
	f.created = append(f.created, input)
	return &models.Mahasiswa{NIM: input.NIM, Nama: input.Nama, JurusanID: input.JurusanID}, nil
}

func (f *fakeAgentMahasiswaService) Update(ctx context.Context, id uint, input MahasiswaInput) (*models.Mahasiswa, error) {
	return nil, nil
}

func (f *fakeAgentMahasiswaService) Delete(ctx context.Context, id uint) error {
	f.deleted = append(f.deleted, id)
	return nil
}

func (f *fakeAgentMahasiswaService) FindByNIM(ctx context.Context, nim string) (*models.Mahasiswa, error) {
	return &models.Mahasiswa{ID: uint(len(nim)), NIM: nim}, nil
}

func (f *fakeAgentMahasiswaService) FindDuplicateNames(ctx context.Context) ([]DuplicateNameGroup, error) {
	return f.duplicates, nil
}

func (f *fakeAgentMahasiswaService) List(ctx context.Context, params MahasiswaListParams) ([]models.Mahasiswa, int64, MahasiswaListParams, error) {
	f.lastListParams = params
	return f.listData, f.listTotal, params, nil
}

type fakeAgentJurusanService struct{}

func (f fakeAgentJurusanService) Create(ctx context.Context, input JurusanInput) (*models.Jurusan, error) {
	return &models.Jurusan{NamaJurusan: input.NamaJurusan}, nil
}

func TestActionExecutorDeleteMahasiswaResolvesNIMThroughMahasiswaService(t *testing.T) {
	mahasiswaService := &fakeAgentMahasiswaService{}
	executor := NewActionExecutor(fakeAgentJurusanService{}, mahasiswaService)

	result, err := executor.Execute(context.Background(), AgentPlan{
		Actions: []AgentAction{
			{
				Tool:      "delete_mahasiswa",
				Arguments: map[string]any{"nim": "5220411300"},
			},
		},
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Deleted != 1 {
		t.Fatalf("expected one deleted record, got %d", result.Deleted)
	}
	if len(mahasiswaService.deleted) != 1 || mahasiswaService.deleted[0] != uint(len("5220411300")) {
		t.Fatalf("expected delete by resolved id, got %#v", mahasiswaService.deleted)
	}
}

func (f fakeAgentJurusanService) List(ctx context.Context, params ListParams) ([]models.Jurusan, int64, ListParams, error) {
	return nil, 0, params, nil
}

func TestActionExecutorCleanupDuplicateNamesDeletesAllButFirstNIMPerGroup(t *testing.T) {
	mahasiswaService := &fakeAgentMahasiswaService{
		duplicates: []DuplicateNameGroup{
			{Nama: "reno", Total: 3, NIMs: []string{"1001", "1002", "1003"}},
			{Nama: "anisa", Total: 2, NIMs: []string{"2001", "2002"}},
		},
	}
	executor := NewActionExecutor(fakeAgentJurusanService{}, mahasiswaService)

	result, err := executor.Execute(context.Background(), AgentPlan{
		Actions: []AgentAction{
			{Tool: "cleanup_duplicate_mahasiswa_names"},
		},
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Deleted != 3 {
		t.Fatalf("expected three deleted records, got %d", result.Deleted)
	}
	if len(mahasiswaService.deleted) != 3 {
		t.Fatalf("expected Delete to be called three times, got %d", len(mahasiswaService.deleted))
	}
}

func TestActionExecutorBulkDeleteMahasiswaDeletesListedRecordsThroughService(t *testing.T) {
	mahasiswaService := &fakeAgentMahasiswaService{
		listTotal: 2,
		listData: []models.Mahasiswa{
			{ID: 11, NIM: "M001", Nama: "Reno"},
			{ID: 12, NIM: "M002", Nama: "Anisa"},
		},
	}
	executor := NewActionExecutor(fakeAgentJurusanService{}, mahasiswaService)

	result, err := executor.Execute(context.Background(), AgentPlan{
		Actions: []AgentAction{
			{
				Tool: "bulk_delete_mahasiswa",
				Arguments: map[string]any{
					"confirm_all": true,
					"sort":        "created_at",
					"order":       "asc",
				},
			},
		},
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Deleted != 2 {
		t.Fatalf("expected two deleted records, got %d", result.Deleted)
	}
	if len(mahasiswaService.deleted) != 2 || mahasiswaService.deleted[0] != 11 || mahasiswaService.deleted[1] != 12 {
		t.Fatalf("expected Delete to be called for listed IDs, got %#v", mahasiswaService.deleted)
	}
	if mahasiswaService.lastListParams.Limit != 10000 {
		t.Fatalf("expected bulk delete to fetch large backend page, got limit %d", mahasiswaService.lastListParams.Limit)
	}
}

func TestActionExecutorBulkDeleteMahasiswaRequiresConfirmAllWithoutFilter(t *testing.T) {
	executor := NewActionExecutor(fakeAgentJurusanService{}, &fakeAgentMahasiswaService{})

	_, err := executor.Execute(context.Background(), AgentPlan{
		Actions: []AgentAction{
			{Tool: "bulk_delete_mahasiswa", Arguments: map[string]any{}},
		},
	})

	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestActionExecutorBulkCreateMahasiswaUsesMahasiswaService(t *testing.T) {
	mahasiswaService := &fakeAgentMahasiswaService{}
	executor := NewActionExecutor(fakeAgentJurusanService{}, mahasiswaService)

	result, err := executor.Execute(context.Background(), AgentPlan{
		Actions: []AgentAction{
			{
				Tool: "bulk_create_mahasiswa",
				Arguments: map[string]any{
					"items": []any{
						map[string]any{
							"nim":           "2201001",
							"nama":          "Reno Saputra",
							"umur":          22,
							"tanggal_lahir": "2004-02-17",
							"alamat":        "Jl. Merdeka No. 10",
							"email":         "reno@example.com",
							"jurusan_id":    float64(1),
						},
					},
				},
			},
		},
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Created != 1 {
		t.Fatalf("expected one created record, got %d", result.Created)
	}
	if len(mahasiswaService.created) != 1 {
		t.Fatalf("expected service Create to be called once, got %d", len(mahasiswaService.created))
	}
	expectedBirthDate, _ := time.Parse("2006-01-02", "2004-02-17")
	if !mahasiswaService.created[0].TanggalLahir.Equal(expectedBirthDate) {
		t.Fatalf("unexpected birth date: %v", mahasiswaService.created[0].TanggalLahir)
	}
}

func TestActionExecutorRegeneratesAINIMWhenBulkCreateHitsDuplicateNIM(t *testing.T) {
	mahasiswaService := &fakeAgentMahasiswaService{duplicateNIMOnce: true}
	executor := NewActionExecutor(fakeAgentJurusanService{}, mahasiswaService)

	result, err := executor.Execute(context.Background(), AgentPlan{
		Actions: []AgentAction{
			{
				Tool: "bulk_create_mahasiswa",
				Arguments: map[string]any{
					"items": []any{
						map[string]any{
							"nim":           "AI123456",
							"nama":          "Reno Saputra",
							"umur":          22,
							"tanggal_lahir": "2004-02-17",
							"alamat":        "Jl. Merdeka No. 10",
							"email":         "reno@example.com",
							"jurusan_id":    float64(1),
						},
					},
				},
			},
		},
	})

	if err != nil {
		t.Fatalf("expected duplicate AI NIM to be regenerated, got %v", err)
	}
	if result.Created != 1 {
		t.Fatalf("expected one created record, got %d", result.Created)
	}
	if len(mahasiswaService.created) != 1 {
		t.Fatalf("expected one successful create, got %d", len(mahasiswaService.created))
	}
	if mahasiswaService.created[0].NIM == "AI123456" {
		t.Fatalf("expected AI NIM to be regenerated after duplicate, got %s", mahasiswaService.created[0].NIM)
	}
}

func TestActionExecutorDoesNotRegenerateManualNIMWhenDuplicate(t *testing.T) {
	mahasiswaService := &fakeAgentMahasiswaService{duplicateNIMOnce: true}
	executor := NewActionExecutor(fakeAgentJurusanService{}, mahasiswaService)

	_, err := executor.Execute(context.Background(), AgentPlan{
		Actions: []AgentAction{
			{
				Tool: "bulk_create_mahasiswa",
				Arguments: map[string]any{
					"items": []any{
						map[string]any{
							"nim":           "5220411300",
							"nama":          "Reno Saputra",
							"umur":          22,
							"tanggal_lahir": "2004-02-17",
							"alamat":        "Jl. Merdeka No. 10",
							"email":         "reno@example.com",
							"jurusan_id":    float64(1),
						},
					},
				},
			},
		},
	})

	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected manual duplicate NIM to stay validation error, got %v", err)
	}
}

func TestActionExecutorListMahasiswaReturnsReadableDetails(t *testing.T) {
	mahasiswaService := &fakeAgentMahasiswaService{
		listTotal: 2,
		listData: []models.Mahasiswa{
			{NIM: "SI001", Nama: "Andi Pratama", JurusanID: 3, Jurusan: models.Jurusan{NamaJurusan: "Sistem Informasi"}},
			{NIM: "SI002", Nama: "Sari Putri", JurusanID: 3, Jurusan: models.Jurusan{NamaJurusan: "Sistem Informasi"}},
		},
	}
	executor := NewActionExecutor(fakeAgentJurusanService{}, mahasiswaService)

	result, err := executor.Execute(context.Background(), AgentPlan{
		Actions: []AgentAction{
			{
				Tool: "list_mahasiswa",
				Arguments: map[string]any{
					"jurusan_id": float64(3),
					"limit":      float64(10),
				},
			},
		},
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mahasiswaService.lastListParams.JurusanID == nil || *mahasiswaService.lastListParams.JurusanID != 3 {
		t.Fatalf("expected jurusan_id filter 3, got %#v", mahasiswaService.lastListParams.JurusanID)
	}
	if len(result.Details) != 1 {
		t.Fatalf("expected one detail entry, got %#v", result.Details)
	}
	if !strings.Contains(result.Details[0], "Total mahasiswa: 2") || !strings.Contains(result.Details[0], "SI001") {
		t.Fatalf("expected readable mahasiswa details, got %q", result.Details[0])
	}
}
