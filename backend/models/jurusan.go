package models

import "time"

type Jurusan struct {
	ID          uint        `gorm:"primaryKey" json:"id"`
	NamaJurusan string      `gorm:"size:100;uniqueIndex;not null" json:"nama_jurusan"`
	Fakultas    string      `gorm:"size:100;not null" json:"fakultas"`
	Jenjang     string      `gorm:"size:20;not null" json:"jenjang"`
	Mahasiswa   []Mahasiswa `gorm:"foreignKey:JurusanID" json:"mahasiswa,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

func (Jurusan) TableName() string {
	return "jurusan"
}
