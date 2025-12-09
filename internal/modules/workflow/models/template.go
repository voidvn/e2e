package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Template struct {
	ID           string    `gorm:"type:uuid;primary_key" json:"id"`
	UserID       string    `gorm:"type:uuid;not null;index" json:"userId"`
	Name         string    `gorm:"not null" json:"name"`
	Category     string    `gorm:"not null" json:"category"`
	PreviewText  string    `gorm:"type:text" json:"previewText"`
	PreviewImage string    `gorm:"type:text" json:"previewImage"`
	Description  string    `gorm:"type:text" json:"description"`
	JSON         string    `gorm:"type:text;not null" json:"json"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (t *Template) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	return nil
}

func (Template) TableName() string {
	return "templates"
}
