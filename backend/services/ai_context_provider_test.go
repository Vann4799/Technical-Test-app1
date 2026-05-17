package services

import (
	"context"
	"strings"
	"testing"
)

func TestBackendAgentContextProviderIncludesAvailableJurusanAndDuplicateNames(t *testing.T) {
	provider := NewBackendAgentContextProvider(
		fakeFastPlannerJurusanService{},
		fakeFastPlannerMahasiswaInsights{
			duplicates: []DuplicateNameGroup{
				{Nama: "reno", Total: 2, NIMs: []string{"1001", "1002"}},
			},
		},
	)

	snapshot, err := provider.Build(context.Background())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(snapshot, "Jurusan tersedia") || !strings.Contains(snapshot, "informatika") {
		t.Fatalf("expected jurusan context, got %q", snapshot)
	}
	if !strings.Contains(snapshot, "Nama mahasiswa duplikat") || !strings.Contains(snapshot, "1002") {
		t.Fatalf("expected duplicate name context, got %q", snapshot)
	}
}
