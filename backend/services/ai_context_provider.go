package services

import (
	"context"
	"fmt"
	"strings"
)

type AgentContextProvider interface {
	Build(ctx context.Context) (string, error)
}

type StaticAgentContextProvider string

func (p StaticAgentContextProvider) Build(ctx context.Context) (string, error) {
	return string(p), nil
}

type BackendAgentContextProvider struct {
	jurusanService   AgentJurusanService
	mahasiswaService MahasiswaInsightsService
}

func NewBackendAgentContextProvider(jurusanService AgentJurusanService, mahasiswaService MahasiswaInsightsService) *BackendAgentContextProvider {
	return &BackendAgentContextProvider{jurusanService: jurusanService, mahasiswaService: mahasiswaService}
}

func (p *BackendAgentContextProvider) Build(ctx context.Context) (string, error) {
	var builder strings.Builder
	jurusan, total, _, err := p.jurusanService.List(ctx, ListParams{Page: 1, Limit: 20, Sort: "nama_jurusan", Order: "asc"})
	if err != nil {
		return "", err
	}
	builder.WriteString(fmt.Sprintf("Jurusan tersedia (%d total):\n", total))
	if len(jurusan) == 0 {
		builder.WriteString("- Belum ada jurusan.\n")
	}
	for _, item := range jurusan {
		builder.WriteString(fmt.Sprintf("- ID %d: %s, %s, %s\n", item.ID, item.NamaJurusan, item.Fakultas, item.Jenjang))
	}

	duplicates, err := p.mahasiswaService.FindDuplicateNames(ctx)
	if err != nil {
		return "", err
	}
	builder.WriteString("\nNama mahasiswa duplikat:\n")
	if len(duplicates) == 0 {
		builder.WriteString("- Tidak ada nama duplikat saat ini.\n")
	}
	for _, group := range duplicates {
		builder.WriteString(fmt.Sprintf("- %s: %d data", group.Nama, group.Total))
		if len(group.NIMs) > 0 {
			builder.WriteString(" (NIM: ")
			builder.WriteString(strings.Join(group.NIMs, ", "))
			builder.WriteString(")")
		}
		builder.WriteString("\n")
	}
	return strings.TrimSpace(builder.String()), nil
}
