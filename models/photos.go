package models

import (
	"time"

	"github.com/google/uuid"
)

type Photo struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Title        string    `gorm:"type:varchar(255);not null"`
	Description  string    `gorm:"type:text"`
	ImageURL     string    `gorm:"column:image_url;type:varchar(2048);not null"`
	ThumbnailURL string    `gorm:"column:thumbnail_url;type:varchar(2048)"`
	Camera       string    `gorm:"type:varchar(100)"`
	Lens         string    `gorm:"type:varchar(100)"`
	Location     string    `gorm:"type:varchar(255)"`
	UserID       string    `gorm:"column:user_id;type:uuid;default:gen_random_uuid()"`
	TakenAt      *time.Time
	Featured     bool      `gorm:"default:false"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`

	Albums []Album `gorm:"many2many:photos_album;"`
}

type Album struct {
	ID           uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name         string     `gorm:"type:varchar(255);not null"`
	Slug         string     `gorm:"type:varchar(255);unique;not null"`
	Description  string     `gorm:"type:text"`
	CoverPhotoID *uuid.UUID `gorm:"column:cover_photo_id"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`

	CoverPhoto *Photo `gorm:"foreignKey:CoverPhotoID"`

	Photos []Photo `gorm:"many2many:photos_album;"`
}

type PhotoAlbum struct {
	PhotoID uuid.UUID `gorm:"type:uuid;primaryKey"`
	AlbumID uuid.UUID `gorm:"type:uuid;primaryKey"`

	Photo Photo `gorm:"foreignKey:PhotoID"`
	Album Album `gorm:"foreignKey:AlbumID"`
}

func (PhotoAlbum) TableName() string {
	return "photos_album"
}
