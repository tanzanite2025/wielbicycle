package downloaddocument

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

// DownloadDocument is a customer-facing document record that points to a
// registered media asset. The PDF bytes remain owned by the media library.
type DownloadDocument struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	Title           string         `gorm:"size:240;not null" json:"title"`
	Summary         string         `gorm:"type:text" json:"summary"`
	Category        string         `gorm:"size:80;not null;index" json:"category"`
	Locale          string         `gorm:"size:20;not null;index" json:"locale"`
	Version         string         `gorm:"size:80" json:"version"`
	ApplicableScope string         `gorm:"type:text" json:"applicable_scope"`
	FileAssetID     uint           `gorm:"not null;index" json:"file_asset_id"`
	Status          string         `gorm:"size:20;not null;default:'draft';index" json:"status"`
	SortOrder       int            `gorm:"not null;default:0;index" json:"sort_order"`
	PublishedAt     *time.Time     `json:"published_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (DownloadDocument) TableName() string {
	return "download_documents"
}

func (document *DownloadDocument) Normalize() {
	if document == nil {
		return
	}
	document.Title = strings.TrimSpace(document.Title)
	document.Summary = strings.TrimSpace(document.Summary)
	document.Category = strings.TrimSpace(document.Category)
	document.Locale = strings.ToLower(strings.TrimSpace(document.Locale))
	document.Version = strings.TrimSpace(document.Version)
	document.ApplicableScope = strings.TrimSpace(document.ApplicableScope)
	document.Status = strings.ToLower(strings.TrimSpace(document.Status))
	if document.Status == "" {
		document.Status = "draft"
	}
	if document.Locale == "" {
		document.Locale = "en"
	}
}
