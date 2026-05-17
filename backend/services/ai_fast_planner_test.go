package services

import (
	"context"
	"testing"

	"mahasiswa-management/backend/models"
)

type fakeSlowPlanner struct {
	called bool
}

func (f *fakeSlowPlanner) Plan(ctx context.Context, request AgentRequest) (AgentPlan, error) {
	f.called = true
	return AgentPlan{Reply: "slow planner"}, nil
}

type fakeFastPlannerJurusanService struct {
	jurusan []models.Jurusan
}

func (f fakeFastPlannerJurusanService) Create(ctx context.Context, input JurusanInput) (*models.Jurusan, error) {
	return nil, nil
}

func (f fakeFastPlannerJurusanService) List(ctx context.Context, params ListParams) ([]models.Jurusan, int64, ListParams, error) {
	if len(f.jurusan) > 0 {
		return f.jurusan, int64(len(f.jurusan)), params, nil
	}
	data := []models.Jurusan{
		{ID: 2, NamaJurusan: "informatika", Fakultas: "Sains & Teknologi", Jenjang: "S1"},
	}
	return data, int64(len(data)), params, nil
}

type fakeFastPlannerMahasiswaInsights struct {
	duplicates []DuplicateNameGroup
}

func (f fakeFastPlannerMahasiswaInsights) FindDuplicateNames(ctx context.Context) ([]DuplicateNameGroup, error) {
	return f.duplicates, nil
}

func TestFastPlannerCreatesDummyMahasiswaPlanWithoutCallingFallback(t *testing.T) {
	fallback := &fakeSlowPlanner{}
	planner := NewFastPlanner(fakeFastPlannerJurusanService{}, fakeFastPlannerMahasiswaInsights{}, fallback)

	plan, err := planner.Plan(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "buatkan 1 data mahasiswa dummy untuk testing. Gunakan jurusan yang sudah ada di database.",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fallback.called {
		t.Fatal("dummy prompt should be handled without calling DeepSeek")
	}
	if len(plan.Actions) != 1 {
		t.Fatalf("expected one action, got %d", len(plan.Actions))
	}
	if plan.Actions[0].Tool != "bulk_create_mahasiswa" {
		t.Fatalf("expected bulk_create_mahasiswa, got %s", plan.Actions[0].Tool)
	}
	items, ok := plan.Actions[0].Arguments["items"].([]map[string]any)
	if !ok || len(items) != 1 {
		t.Fatalf("expected one generated mahasiswa item, got %#v", plan.Actions[0].Arguments["items"])
	}
	if items[0]["jurusan_id"] != uint(2) {
		t.Fatalf("expected jurusan_id 2, got %#v", items[0]["jurusan_id"])
	}
}

func TestFastPlannerCreatesDummyMahasiswaForJurusanFromConversationContext(t *testing.T) {
	fallback := &fakeSlowPlanner{}
	planner := NewFastPlanner(
		fakeFastPlannerJurusanService{
			jurusan: []models.Jurusan{
				{ID: 2, NamaJurusan: "informatika", Fakultas: "Sains & Teknologi", Jenjang: "S1"},
				{ID: 3, NamaJurusan: "Sistem Informasi", Fakultas: "Sains & Teknologi", Jenjang: "S1"},
			},
		},
		fakeFastPlannerMahasiswaInsights{},
		fallback,
	)

	plan, err := planner.Plan(context.Background(), AgentRequest{
		Mode:                AgentModePreview,
		Prompt:              "sekarang buat data mahasiswa dijurusan itu, dumy saja buat 2 data mahasiswa aja",
		ConversationContext: "agent: Jurusan Sistem Informasi akan dibuat dengan fakultas Sains & Teknologi dan jenjang S1.\nagent: Action plan berhasil dieksekusi.",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fallback.called {
		t.Fatal("dummy typo prompt should be handled without calling DeepSeek")
	}
	items, ok := plan.Actions[0].Arguments["items"].([]map[string]any)
	if !ok || len(items) != 2 {
		t.Fatalf("expected two generated mahasiswa items, got %#v", plan.Actions[0].Arguments["items"])
	}
	for _, item := range items {
		if item["jurusan_id"] != uint(3) {
			t.Fatalf("expected generated mahasiswa for Sistem Informasi jurusan ID 3, got %#v", item["jurusan_id"])
		}
	}
}

func TestFastPlannerFallsBackForNonDummyPrompt(t *testing.T) {
	fallback := &fakeSlowPlanner{}
	planner := NewFastPlanner(fakeFastPlannerJurusanService{}, fakeFastPlannerMahasiswaInsights{}, fallback)

	_, err := planner.Plan(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "tolong analisa file upload saya",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !fallback.called {
		t.Fatal("non-dummy prompt should call fallback planner")
	}
}

func TestFastPlannerLetsDeepSeekPlanDeleteMahasiswaByNIM(t *testing.T) {
	fallback := &fakeSlowPlanner{}
	planner := NewFastPlanner(fakeFastPlannerJurusanService{}, fakeFastPlannerMahasiswaInsights{}, fallback)

	_, err := planner.Plan(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "hapus data mahasiswa dengan nim 5220411300",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !fallback.called {
		t.Fatal("generic delete by NIM should be planned by DeepSeek tool catalog")
	}
}

func TestFastPlannerRejectsDuplicateNIMDeletionBecauseNIMIsUnique(t *testing.T) {
	fallback := &fakeSlowPlanner{}
	planner := NewFastPlanner(fakeFastPlannerJurusanService{}, fakeFastPlannerMahasiswaInsights{}, fallback)

	plan, err := planner.Plan(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "hapus data yang nim nya duplikat",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fallback.called {
		t.Fatal("duplicate NIM request should be handled by safety planner")
	}
	if len(plan.Actions) != 0 {
		t.Fatalf("expected no actions for unsafe duplicate NIM request, got %d", len(plan.Actions))
	}
	if len(plan.Warnings) == 0 {
		t.Fatal("expected warning explaining unique NIM constraint")
	}
}

func TestFastPlannerCreatesBulkDeleteMahasiswaPlanWithoutCallingFallback(t *testing.T) {
	fallback := &fakeSlowPlanner{}
	planner := NewFastPlanner(fakeFastPlannerJurusanService{}, fakeFastPlannerMahasiswaInsights{}, fallback)

	plan, err := planner.Plan(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "sekarang hapus semua data mahasiswa yang ada",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fallback.called {
		t.Fatal("bulk delete all prompt should be handled by fast planner")
	}
	if len(plan.Actions) != 1 {
		t.Fatalf("expected one action, got %d", len(plan.Actions))
	}
	if plan.Actions[0].Tool != "bulk_delete_mahasiswa" {
		t.Fatalf("expected bulk_delete_mahasiswa, got %s", plan.Actions[0].Tool)
	}
	if plan.Actions[0].Arguments["confirm_all"] != true {
		t.Fatalf("expected confirm_all true, got %#v", plan.Actions[0].Arguments["confirm_all"])
	}
	if len(plan.Warnings) == 0 {
		t.Fatal("expected destructive warning")
	}
}

func TestFastPlannerLetsDeepSeekPlanDuplicateNameLookup(t *testing.T) {
	fallback := &fakeSlowPlanner{}
	planner := NewFastPlanner(
		fakeFastPlannerJurusanService{},
		fakeFastPlannerMahasiswaInsights{
			duplicates: []DuplicateNameGroup{
				{Nama: "reno", Total: 2, NIMs: []string{"1001", "1002"}},
			},
		},
		fallback,
	)

	_, err := planner.Plan(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "saya minta anda untuk cari data nama mahasiswa yang duplikat",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !fallback.called {
		t.Fatal("duplicate name lookup should be planned by DeepSeek with backend context")
	}
}

func TestFastPlannerLetsDeepSeekPlanCleanupDuplicateNames(t *testing.T) {
	fallback := &fakeSlowPlanner{}
	planner := NewFastPlanner(
		fakeFastPlannerJurusanService{},
		fakeFastPlannerMahasiswaInsights{
			duplicates: []DuplicateNameGroup{
				{Nama: "reno", Total: 3, NIMs: []string{"1001", "1002", "1003"}},
				{Nama: "anisa", Total: 2, NIMs: []string{"2001", "2002"}},
			},
		},
		fallback,
	)

	_, err := planner.Plan(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "hapus dan sisakan satu nama saja agar rapi",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !fallback.called {
		t.Fatal("duplicate cleanup should be planned by DeepSeek with backend context")
	}
}
