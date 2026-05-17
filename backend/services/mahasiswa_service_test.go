package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"mahasiswa-management/backend/models"
)

type fakeMahasiswaRepository struct {
	created      *models.Mahasiswa
	nimAvailable bool
}

func (f *fakeMahasiswaRepository) Create(ctx context.Context, mahasiswa *models.Mahasiswa) error {
	f.created = mahasiswa
	return nil
}

func (f *fakeMahasiswaRepository) Update(ctx context.Context, mahasiswa *models.Mahasiswa) error {
	return nil
}

func (f *fakeMahasiswaRepository) Delete(ctx context.Context, id uint) error {
	return nil
}

func (f *fakeMahasiswaRepository) FindByID(ctx context.Context, id uint) (*models.Mahasiswa, error) {
	return nil, ErrNotFound
}

func (f *fakeMahasiswaRepository) FindByNIM(ctx context.Context, nim string, excludeID *uint) (*models.Mahasiswa, error) {
	if f.nimAvailable {
		return nil, ErrNotFound
	}
	return &models.Mahasiswa{ID: 88, NIM: nim}, nil
}

func (f *fakeMahasiswaRepository) FindDuplicateNames(ctx context.Context) ([]DuplicateNameGroup, error) {
	return nil, nil
}

func (f *fakeMahasiswaRepository) List(ctx context.Context, params MahasiswaListParams) ([]models.Mahasiswa, int64, error) {
	return nil, 0, nil
}

type fakeJurusanLookupRepository struct {
	exists bool
}

func (f *fakeJurusanLookupRepository) Create(ctx context.Context, jurusan *models.Jurusan) error {
	return nil
}

func (f *fakeJurusanLookupRepository) Update(ctx context.Context, jurusan *models.Jurusan) error {
	return nil
}

func (f *fakeJurusanLookupRepository) Delete(ctx context.Context, id uint) error {
	return nil
}

func (f *fakeJurusanLookupRepository) FindByID(ctx context.Context, id uint) (*models.Jurusan, error) {
	if !f.exists {
		return nil, ErrNotFound
	}
	return &models.Jurusan{ID: id, NamaJurusan: "Informatika"}, nil
}

func (f *fakeJurusanLookupRepository) FindByName(ctx context.Context, name string, excludeID *uint) (*models.Jurusan, error) {
	return nil, ErrNotFound
}

func (f *fakeJurusanLookupRepository) List(ctx context.Context, params ListParams) ([]models.Jurusan, int64, error) {
	return nil, 0, nil
}

func validMahasiswaInput() MahasiswaInput {
	birthDate, _ := time.Parse("2006-01-02", "2002-03-14")
	return MahasiswaInput{
		NIM:          "2201001",
		Nama:         "Ivan Saputra",
		Umur:         22,
		TanggalLahir: birthDate,
		Alamat:       "Jl. Merdeka No. 10",
		Email:        "ivan@example.com",
		JurusanID:    1,
	}
}

func TestMahasiswaServiceCreateRejectsInvalidAge(t *testing.T) {
	input := validMahasiswaInput()
	input.Umur = 0
	repo := &fakeMahasiswaRepository{nimAvailable: true}
	service := NewMahasiswaService(repo, &fakeJurusanLookupRepository{exists: true})

	_, err := service.Create(context.Background(), input)

	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
	if repo.created != nil {
		t.Fatal("repository must not be called when input is invalid")
	}
}

func TestMahasiswaServiceCreateRejectsMissingJurusan(t *testing.T) {
	repo := &fakeMahasiswaRepository{nimAvailable: true}
	service := NewMahasiswaService(repo, &fakeJurusanLookupRepository{exists: false})

	_, err := service.Create(context.Background(), validMahasiswaInput())

	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestMahasiswaServiceCreateRejectsDuplicateNIM(t *testing.T) {
	repo := &fakeMahasiswaRepository{nimAvailable: false}
	service := NewMahasiswaService(repo, &fakeJurusanLookupRepository{exists: true})

	_, err := service.Create(context.Background(), validMahasiswaInput())

	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestMahasiswaServiceCreateStoresValidMahasiswa(t *testing.T) {
	repo := &fakeMahasiswaRepository{nimAvailable: true}
	service := NewMahasiswaService(repo, &fakeJurusanLookupRepository{exists: true})

	result, err := service.Create(context.Background(), validMahasiswaInput())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.NIM != "2201001" || result.Nama != "Ivan Saputra" || result.JurusanID != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if repo.created == nil {
		t.Fatal("expected repository Create to be called")
	}
}
