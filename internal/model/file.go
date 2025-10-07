package model

import (
	"time"

	"gorm.io/gorm"
)

type File struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:text;not null;unique" json:"name"`
	Path      string         `gorm:"type:text;not null" json:"path"`
	Size      int64          `gorm:"not null" json:"size"`
	MimeType  string         `gorm:"type:text" json:"mimetype"`
	Downloads uint           `gorm:"default:0" json:"downloads"`
	IsPublic  bool           `gorm:"default:true" json:"is_public"`
	UserIP    string         `gorm:"type:text" json:"user_ip"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type FileDownload struct {
	ID        uint   `gorm:"primaryKey"`
	FileID    uint   `gorm:"not null;index"`
	IPAddress string `gorm:"type:text;not null"`
	CreatedAt time.Time
}
