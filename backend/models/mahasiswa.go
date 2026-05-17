package models

import "time"

type Mahasiswa struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	NIM          string    `gorm:"size:20;uniqueIndex;not null" json:"nim"`
	Nama         string    `gorm:"size:100;not null" json:"nama"`
	Umur         int       `gorm:"not null" json:"umur"`
	TanggalLahir time.Time `gorm:"type:date;not null" json:"tanggal_lahir"`
	Alamat       string    `gorm:"type:text;not null" json:"alamat"`
	Email        string    `gorm:"size:100;uniqueIndex:idx_mahasiswa_email,where:email <> ''" json:"email,omitempty"`
	JurusanID    uint      `gorm:"not null;index" json:"jurusan_id"`
	Jurusan      Jurusan   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"jurusan,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Mahasiswa) TableName() string {
	return "mahasiswa"
}
