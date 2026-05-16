package services

import (
	"context"
	"errors"
	"strings"

	"mahasiswa-management/backend/models"
)

type JurusanRepository interface {
	Create(ctx context.Context, jurusan *models.Jurusan) error
	Update(ctx context.Context, jurusan *models.Jurusan) error
	Delete(ctx context.Context, id uint) error
	FindByID(ctx context.Context, id uint) (*models.Jurusan, error)
	FindByName(ctx context.Context, name string, excludeID *uint) (*models.Jurusan, error)
	List(ctx context.Context, params ListParams) ([]models.Jurusan, int64, error)
}

type JurusanInput struct {
	NamaJurusan string `json:"nama_jurusan"`
	Fakultas    string `json:"fakultas"`
	Jenjang     string `json:"jenjang"`
}

type JurusanService struct {
	repo JurusanRepository
}

func NewJurusanService(repo JurusanRepository) *JurusanService {
	return &JurusanService{repo: repo}
}

func (s *JurusanService) Create(ctx context.Context, input JurusanInput) (*models.Jurusan, error) {
	cleaned, err := s.validateInput(input, nil)
	if err != nil {
		return nil, err
	}
	jurusan := &models.Jurusan{
		NamaJurusan: cleaned.NamaJurusan,
		Fakultas:    cleaned.Fakultas,
		Jenjang:     cleaned.Jenjang,
	}
	if err := s.repo.Create(ctx, jurusan); err != nil {
		return nil, err
	}
	return jurusan, nil
}

func (s *JurusanService) Update(ctx context.Context, id uint, input JurusanInput) (*models.Jurusan, error) {
	jurusan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	cleaned, err := s.validateInput(input, &id)
	if err != nil {
		return nil, err
	}
	jurusan.NamaJurusan = cleaned.NamaJurusan
	jurusan.Fakultas = cleaned.Fakultas
	jurusan.Jenjang = cleaned.Jenjang
	if err := s.repo.Update(ctx, jurusan); err != nil {
		return nil, err
	}
	return jurusan, nil
}

func (s *JurusanService) Delete(ctx context.Context, id uint) error {
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *JurusanService) FindByID(ctx context.Context, id uint) (*models.Jurusan, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *JurusanService) List(ctx context.Context, params ListParams) ([]models.Jurusan, int64, ListParams, error) {
	params = NormalizeListParams(params, map[string]bool{
		"nama_jurusan": true,
		"fakultas":     true,
		"jenjang":      true,
		"created_at":   true,
	}, "nama_jurusan")
	data, total, err := s.repo.List(ctx, params)
	return data, total, params, err
}

func (s *JurusanService) validateInput(input JurusanInput, excludeID *uint) (JurusanInput, error) {
	cleaned := JurusanInput{
		NamaJurusan: strings.TrimSpace(input.NamaJurusan),
		Fakultas:    strings.TrimSpace(input.Fakultas),
		Jenjang:     strings.TrimSpace(input.Jenjang),
	}
	fields := map[string]string{}
	if len(cleaned.NamaJurusan) < 3 {
		fields["nama_jurusan"] = "Nama jurusan wajib minimal 3 karakter"
	}
	if cleaned.Fakultas == "" {
		fields["fakultas"] = "Fakultas wajib diisi"
	}
	if cleaned.Jenjang == "" {
		fields["jenjang"] = "Jenjang wajib diisi"
	}
	if len(fields) > 0 {
		return cleaned, NewValidationError(fields)
	}
	existing, err := s.repo.FindByName(context.Background(), cleaned.NamaJurusan, excludeID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return cleaned, err
	}
	if existing != nil {
		fields["nama_jurusan"] = "Nama jurusan sudah digunakan"
		return cleaned, NewValidationError(fields)
	}
	return cleaned, nil
}
