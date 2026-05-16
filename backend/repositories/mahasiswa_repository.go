package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"mahasiswa-management/backend/models"
	"mahasiswa-management/backend/services"
)

type GormMahasiswaRepository struct {
	db *gorm.DB
}

func NewMahasiswaRepository(db *gorm.DB) *GormMahasiswaRepository {
	return &GormMahasiswaRepository{db: db}
}

func (r *GormMahasiswaRepository) Create(ctx context.Context, mahasiswa *models.Mahasiswa) error {
	return r.db.WithContext(ctx).Create(mahasiswa).Preload("Jurusan").First(mahasiswa, mahasiswa.ID).Error
}

func (r *GormMahasiswaRepository) Update(ctx context.Context, mahasiswa *models.Mahasiswa) error {
	if err := r.db.WithContext(ctx).Save(mahasiswa).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Preload("Jurusan").First(mahasiswa, mahasiswa.ID).Error
}

func (r *GormMahasiswaRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Mahasiswa{}, id).Error
}

func (r *GormMahasiswaRepository) FindByID(ctx context.Context, id uint) (*models.Mahasiswa, error) {
	var mahasiswa models.Mahasiswa
	if err := r.db.WithContext(ctx).Preload("Jurusan").First(&mahasiswa, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, services.ErrNotFound
		}
		return nil, err
	}
	return &mahasiswa, nil
}

func (r *GormMahasiswaRepository) FindByNIM(ctx context.Context, nim string, excludeID *uint) (*models.Mahasiswa, error) {
	var mahasiswa models.Mahasiswa
	query := r.db.WithContext(ctx).Where("LOWER(nim) = LOWER(?)", nim)
	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}
	if err := query.First(&mahasiswa).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, services.ErrNotFound
		}
		return nil, err
	}
	return &mahasiswa, nil
}

func (r *GormMahasiswaRepository) List(ctx context.Context, params services.MahasiswaListParams) ([]models.Mahasiswa, int64, error) {
	var data []models.Mahasiswa
	var total int64
	query := r.db.WithContext(ctx).Model(&models.Mahasiswa{}).Preload("Jurusan")
	if params.Search != "" {
		search := "%" + strings.ToLower(params.Search) + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(nim) LIKE ?", search, search)
	}
	if params.JurusanID != nil {
		query = query.Where("jurusan_id = ?", *params.JurusanID)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	order := fmt.Sprintf("%s %s", params.Sort, params.Order)
	if err := query.Order(order).Limit(params.Limit).Offset(offset).Find(&data).Error; err != nil {
		return nil, 0, err
	}
	return data, total, nil
}
