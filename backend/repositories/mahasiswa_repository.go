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

func (r *GormMahasiswaRepository) FindDuplicateNames(ctx context.Context) ([]services.DuplicateNameGroup, error) {
	var rows []struct {
		Nama    string
		Total   int64
		NIMList string `gorm:"column:nim_list"`
	}
	err := r.db.WithContext(ctx).
		Model(&models.Mahasiswa{}).
		Select("LOWER(TRIM(nama)) as nama, COUNT(*) as total, STRING_AGG(nim, ', ' ORDER BY nim) as nim_list").
		Group("LOWER(TRIM(nama))").
		Having("COUNT(*) > 1").
		Order("total desc, nama asc").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	groups := make([]services.DuplicateNameGroup, 0, len(rows))
	for _, row := range rows {
		groups = append(groups, services.DuplicateNameGroup{
			Nama:  row.Nama,
			Total: row.Total,
			NIMs:  splitNIMList(row.NIMList),
		})
	}
	return groups, nil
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

func splitNIMList(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		result = append(result, strings.TrimSpace(part))
	}
	return result
}
