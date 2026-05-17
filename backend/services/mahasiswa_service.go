package services

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"mahasiswa-management/backend/models"
)

type MahasiswaRepository interface {
	Create(ctx context.Context, mahasiswa *models.Mahasiswa) error
	Update(ctx context.Context, mahasiswa *models.Mahasiswa) error
	Delete(ctx context.Context, id uint) error
	FindByID(ctx context.Context, id uint) (*models.Mahasiswa, error)
	FindByNIM(ctx context.Context, nim string, excludeID *uint) (*models.Mahasiswa, error)
	FindDuplicateNames(ctx context.Context) ([]DuplicateNameGroup, error)
	List(ctx context.Context, params MahasiswaListParams) ([]models.Mahasiswa, int64, error)
}

type DuplicateNameGroup struct {
	Nama  string   `json:"nama"`
	Total int64    `json:"total"`
	NIMs  []string `json:"nims"`
}

type MahasiswaInput struct {
	NIM          string    `json:"nim"`
	Nama         string    `json:"nama"`
	Umur         int       `json:"umur"`
	TanggalLahir time.Time `json:"tanggal_lahir"`
	Alamat       string    `json:"alamat"`
	Email        string    `json:"email"`
	JurusanID    uint      `json:"jurusan_id"`
}

type MahasiswaService struct {
	repo        MahasiswaRepository
	jurusanRepo JurusanRepository
}

func NewMahasiswaService(repo MahasiswaRepository, jurusanRepo JurusanRepository) *MahasiswaService {
	return &MahasiswaService{repo: repo, jurusanRepo: jurusanRepo}
}

func (s *MahasiswaService) Create(ctx context.Context, input MahasiswaInput) (*models.Mahasiswa, error) {
	cleaned, err := s.validateInput(ctx, input, nil)
	if err != nil {
		return nil, err
	}
	mahasiswa := &models.Mahasiswa{
		NIM:          cleaned.NIM,
		Nama:         cleaned.Nama,
		Umur:         cleaned.Umur,
		TanggalLahir: cleaned.TanggalLahir,
		Alamat:       cleaned.Alamat,
		Email:        cleaned.Email,
		JurusanID:    cleaned.JurusanID,
	}
	if err := s.repo.Create(ctx, mahasiswa); err != nil {
		return nil, err
	}
	return mahasiswa, nil
}

func (s *MahasiswaService) Update(ctx context.Context, id uint, input MahasiswaInput) (*models.Mahasiswa, error) {
	mahasiswa, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	cleaned, err := s.validateInput(ctx, input, &id)
	if err != nil {
		return nil, err
	}
	mahasiswa.NIM = cleaned.NIM
	mahasiswa.Nama = cleaned.Nama
	mahasiswa.Umur = cleaned.Umur
	mahasiswa.TanggalLahir = cleaned.TanggalLahir
	mahasiswa.Alamat = cleaned.Alamat
	mahasiswa.Email = cleaned.Email
	mahasiswa.JurusanID = cleaned.JurusanID
	if err := s.repo.Update(ctx, mahasiswa); err != nil {
		return nil, err
	}
	return mahasiswa, nil
}

func (s *MahasiswaService) Delete(ctx context.Context, id uint) error {
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *MahasiswaService) FindByID(ctx context.Context, id uint) (*models.Mahasiswa, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *MahasiswaService) FindByNIM(ctx context.Context, nim string) (*models.Mahasiswa, error) {
	return s.repo.FindByNIM(ctx, strings.TrimSpace(nim), nil)
}

func (s *MahasiswaService) FindDuplicateNames(ctx context.Context) ([]DuplicateNameGroup, error) {
	return s.repo.FindDuplicateNames(ctx)
}

func (s *MahasiswaService) List(ctx context.Context, params MahasiswaListParams) ([]models.Mahasiswa, int64, MahasiswaListParams, error) {
	params.ListParams = NormalizeListParams(params.ListParams, map[string]bool{
		"nama":       true,
		"nim":        true,
		"created_at": true,
	}, "nama")
	data, total, err := s.repo.List(ctx, params)
	return data, total, params, err
}

func (s *MahasiswaService) validateInput(ctx context.Context, input MahasiswaInput, excludeID *uint) (MahasiswaInput, error) {
	cleaned := MahasiswaInput{
		NIM:          strings.TrimSpace(input.NIM),
		Nama:         strings.TrimSpace(input.Nama),
		Umur:         input.Umur,
		TanggalLahir: input.TanggalLahir,
		Alamat:       strings.TrimSpace(input.Alamat),
		Email:        strings.TrimSpace(input.Email),
		JurusanID:    input.JurusanID,
	}
	fields := map[string]string{}
	if cleaned.NIM == "" {
		fields["nim"] = "NIM wajib diisi"
	}
	if cleaned.Nama == "" {
		fields["nama"] = "Nama wajib diisi"
	}
	if cleaned.Umur <= 0 {
		fields["umur"] = "Umur wajib lebih dari 0"
	}
	if cleaned.TanggalLahir.IsZero() {
		fields["tanggal_lahir"] = "Tanggal lahir wajib diisi"
	}
	if cleaned.Alamat == "" {
		fields["alamat"] = "Alamat wajib diisi"
	}
	if cleaned.JurusanID == 0 {
		fields["jurusan_id"] = "Jurusan wajib dipilih"
	}
	if cleaned.Email != "" {
		if _, err := mail.ParseAddress(cleaned.Email); err != nil {
			fields["email"] = "Email tidak valid"
		}
	}
	if len(fields) > 0 {
		return cleaned, NewValidationError(fields)
	}
	if _, err := s.jurusanRepo.FindByID(ctx, cleaned.JurusanID); err != nil {
		if errors.Is(err, ErrNotFound) {
			fields["jurusan_id"] = "Jurusan tidak ditemukan"
			return cleaned, NewValidationError(fields)
		}
		return cleaned, err
	}
	existing, err := s.repo.FindByNIM(ctx, cleaned.NIM, excludeID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return cleaned, err
	}
	if existing != nil {
		fields["nim"] = "NIM sudah digunakan"
		return cleaned, NewValidationError(fields)
	}
	return cleaned, nil
}
