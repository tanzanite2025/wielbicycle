package translation

import (
	"time"

	"gorm.io/datatypes"
)

// JobItem represents one source field and target-locale translation inside a
// job. It is the unit of retry, provider selection, validation, and review.
type JobItem struct {
	ID                      uint           `gorm:"primaryKey" json:"id"`
	TranslationJobID        uint           `gorm:"not null;index" json:"translation_job_id"`
	IdempotencyKey          string         `gorm:"size:255;not null;uniqueIndex" json:"idempotency_key"`
	ResourceType            ResourceType   `gorm:"size:80;not null;index" json:"resource_type"`
	ResourceID              uint           `gorm:"not null;index" json:"resource_id"`
	FieldPath               string         `gorm:"size:255;not null" json:"field_path"`
	SourceLocale            string         `gorm:"size:20;not null" json:"source_locale"`
	TargetLocale            string         `gorm:"size:20;not null" json:"target_locale"`
	SourceText              string         `gorm:"type:text;not null" json:"source_text"`
	TranslatedText          string         `gorm:"type:text;not null;default:''" json:"translated_text"`
	Status                  JobItemStatus  `gorm:"size:40;not null;default:'queued';index" json:"status"`
	ProviderConfigurationID *uint          `gorm:"index" json:"provider_configuration_id,omitempty"`
	ProviderCredentialID    *uint          `gorm:"index" json:"provider_credential_id,omitempty"`
	ProviderModel           string         `gorm:"size:160;not null;default:''" json:"provider_model"`
	AttemptCount            int            `gorm:"not null;default:0" json:"attempt_count"`
	ValidationErrors        datatypes.JSON `gorm:"type:jsonb;not null;default:'[]'" json:"validation_errors"`
	ReviewedByUserID        *uint          `gorm:"index" json:"reviewed_by_user_id,omitempty"`
	ReviewedAt              *time.Time     `json:"reviewed_at,omitempty"`
	PublishedAt             *time.Time     `json:"published_at,omitempty"`
	CreatedAt               time.Time      `json:"created_at"`
	UpdatedAt               time.Time      `json:"updated_at"`
}

// TableName keeps the persistence name explicit and stable for migrations.
func (JobItem) TableName() string {
	return "translation_job_items"
}
