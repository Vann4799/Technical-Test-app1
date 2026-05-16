package repositories

import (
	"context"

	"gorm.io/gorm"
	"mahasiswa-management/backend/models"
)

type DashboardRepository struct {
	db *gorm.DB
}

type JurusanStat struct {
	JurusanID   uint   `json:"jurusan_id"`
	NamaJurusan string `json:"nama_jurusan"`
	Total       int64  `json:"total"`
}

type DashboardSummary struct {
	TotalMahasiswa int64         `json:"total_mahasiswa"`
	TotalJurusan   int64         `json:"total_jurusan"`
	ByJurusan      []JurusanStat `json:"by_jurusan"`
}

func NewDashboardRepository(db *gorm.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) Summary(ctx context.Context) (*DashboardSummary, error) {
	var summary DashboardSummary
	if err := r.db.WithContext(ctx).Model(&models.Mahasiswa{}).Count(&summary.TotalMahasiswa).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&models.Jurusan{}).Count(&summary.TotalJurusan).Error; err != nil {
		return nil, err
	}
	err := r.db.WithContext(ctx).
		Table("jurusan").
		Select("jurusan.id as jurusan_id, jurusan.nama_jurusan, COUNT(mahasiswa.id) as total").
		Joins("LEFT JOIN mahasiswa ON mahasiswa.jurusan_id = jurusan.id").
		Group("jurusan.id, jurusan.nama_jurusan").
		Order("jurusan.nama_jurusan asc").
		Scan(&summary.ByJurusan).Error
	if err != nil {
		return nil, err
	}
	return &summary, nil
}
