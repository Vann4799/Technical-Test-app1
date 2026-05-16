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

type GormJurusanRepository struct {
	db *gorm.DB
}

func NewJurusanRepository(db *gorm.DB) *GormJurusanRepository {
	return &GormJurusanRepository{db: db}
}

func (r *GormJurusanRepository) Create(ctx context.Context, jurusan *models.Jurusan) error {
	return r.db.WithContext(ctx).Create(jurusan).Error
}

func (r *GormJurusanRepository) Update(ctx context.Context, jurusan *models.Jurusan) error {
	return r.db.WithContext(ctx).Save(jurusan).Error
}

func (r *GormJurusanRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Jurusan{}, id).Error
}

func (r *GormJurusanRepository) FindByID(ctx context.Context, id uint) (*models.Jurusan, error) {
	var jurusan models.Jurusan
	if err := r.db.WithContext(ctx).First(&jurusan, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, services.ErrNotFound
		}
		return nil, err
	}
	return &jurusan, nil
}

func (r *GormJurusanRepository) FindByName(ctx context.Context, name string, excludeID *uint) (*models.Jurusan, error) {
	var jurusan models.Jurusan
	query := r.db.WithContext(ctx).Where("LOWER(nama_jurusan) = LOWER(?)", name)
	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}
	if err := query.First(&jurusan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, services.ErrNotFound
		}
		return nil, err
	}
	return &jurusan, nil
}

func (r *GormJurusanRepository) List(ctx context.Context, params services.ListParams) ([]models.Jurusan, int64, error) {
	var data []models.Jurusan
	var total int64
	query := r.db.WithContext(ctx).Model(&models.Jurusan{})
	if params.Search != "" {
		search := "%" + strings.ToLower(params.Search) + "%"
		query = query.Where(
			"LOWER(nama_jurusan) LIKE ? OR LOWER(fakultas) LIKE ? OR LOWER(jenjang) LIKE ?",
			search,
			search,
			search,
		)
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
