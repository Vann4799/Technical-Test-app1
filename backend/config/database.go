package config

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"mahasiswa-management/backend/models"
)

func ConnectDatabase() (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		Env("DB_HOST", "localhost"),
		Env("DB_USER", "postgres"),
		Env("DB_PASSWORD", "password"),
		Env("DB_NAME", "mahasiswa_db"),
		Env("DB_PORT", "5432"),
	)

	var db *gorm.DB
	var err error
	for attempt := 1; attempt <= 10; attempt++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			sqlDB, pingErr := db.DB()
			if pingErr == nil {
				err = sqlDB.Ping()
			}
		}
		if err == nil {
			return db, nil
		}
		time.Sleep(2 * time.Second)
	}
	return nil, err
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&models.Jurusan{}, &models.Mahasiswa{})
}
