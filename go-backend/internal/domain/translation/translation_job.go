package translation

import (
	"time"

	"gorm.io/datatypes"
)

// Job represents one user-requested translation operation across one resource
// and one or more target locales.
type Job struct {
	ID                uint            `gorm:"primaryKey" json:"id"`
	IdempotencyKey    string          `gorm:"size:255;not null;uniqueIndex" json:"idempotency_key"`
	ResourceType      ResourceType    `gorm:"size:80;not null;index" json:"resource_type"`
	ResourceID        uint            `gorm:"not null;index" json:"resource_id"`
	SourceLocale      string          `gorm:"size:20;not null" json:"source_locale"`
	TargetLocales     datatypes.JSON  `gorm:"type:jsonb;not null;default:'[]'" json:"target_locales"`
	TranslationMode   TranslationMode `gorm:"size:40;not null;default:'missing_only'" json:"translation_mode"`
	Status            JobStatus       `gorm:"size:40;not null;default:'draft';index" json:"status"`
	RequestedByUserID *uint           `gorm:"index" json:"requested_by_user_id,omitempty"`
	TotalItems        int             `gorm:"not null;default:0" json:"total_items"`
	CompletedItems    int             `gorm:"not null;default:0" json:"completed_items"`
	FailedItems       int             `gorm:"not null;default:0" json:"failed_items"`
	ProviderPolicy    string          `gorm:"size:80;not null;default:'primary_with_fallback'" json:"provider_policy"`
	CreatedAt         time.Time       `json:"created_at"`
	StartedAt         *time.Time      `json:"started_at,omitempty"`
	CompletedAt       *time.Time      `json:"completed_at,omitempty"`
}

// TableName keeps the persistence name explicit and stable for migrations.
func (Job) TableName() string {
	return "translation_jobs"
}
