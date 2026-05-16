package services

import (
	"context"
	"errors"
	"testing"

	"mahasiswa-management/backend/models"
)

type fakeJurusanRepository struct {
	created       *models.Jurusan
	existingByID  *models.Jurusan
	nameAvailable bool
}

func (f *fakeJurusanRepository) Create(ctx context.Context, jurusan *models.Jurusan) error {
	f.created = jurusan
	return nil
}

func (f *fakeJurusanRepository) Update(ctx context.Context, jurusan *models.Jurusan) error {
	return nil
}

func (f *fakeJurusanRepository) Delete(ctx context.Context, id uint) error {
	return nil
}

func (f *fakeJurusanRepository) FindByID(ctx context.Context, id uint) (*models.Jurusan, error) {
	if f.existingByID == nil {
		return nil, ErrNotFound
	}
	return f.existingByID, nil
}

func (f *fakeJurusanRepository) FindByName(ctx context.Context, name string, excludeID *uint) (*models.Jurusan, error) {
	if f.nameAvailable {
		return nil, ErrNotFound
	}
	return &models.Jurusan{ID: 99, NamaJurusan: name}, nil
}

func (f *fakeJurusanRepository) List(ctx context.Context, params ListParams) ([]models.Jurusan, int64, error) {
	return nil, 0, nil
}

func TestJurusanServiceCreateRejectsShortName(t *testing.T) {
	repo := &fakeJurusanRepository{nameAvailable: true}
	service := NewJurusanService(repo)

	_, err := service.Create(context.Background(), JurusanInput{
		NamaJurusan: "IT",
		Fakultas:    "Teknik",
		Jenjang:     "S1",
	})

	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
	if repo.created != nil {
		t.Fatal("repository must not be called when input is invalid")
	}
}

func TestJurusanServiceCreateRejectsDuplicateName(t *testing.T) {
	repo := &fakeJurusanRepository{nameAvailable: false}
	service := NewJurusanService(repo)

	_, err := service.Create(context.Background(), JurusanInput{
		NamaJurusan: "Informatika",
		Fakultas:    "Teknik",
		Jenjang:     "S1",
	})

	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestJurusanServiceCreateStoresValidJurusan(t *testing.T) {
	repo := &fakeJurusanRepository{nameAvailable: true}
	service := NewJurusanService(repo)

	result, err := service.Create(context.Background(), JurusanInput{
		NamaJurusan: "Informatika",
		Fakultas:    "Teknik",
		Jenjang:     "S1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.NamaJurusan != "Informatika" || result.Fakultas != "Teknik" || result.Jenjang != "S1" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if repo.created == nil {
		t.Fatal("expected repository Create to be called")
	}
}
