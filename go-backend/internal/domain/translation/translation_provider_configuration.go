package translation

import (
	"time"

	"gorm.io/datatypes"
)

// ProviderConfiguration stores non-secret settings for one translation
// service provider. Credentials are stored separately and are never included
// in this model.
type ProviderConfiguration struct {
	ID                     uint           `gorm:"primaryKey" json:"id"`
	ProviderCode           string         `gorm:"size:100;not null;uniqueIndex" json:"provider_code"`
	DisplayName            string         `gorm:"size:160;not null" json:"display_name"`
	BaseURL                string         `gorm:"type:text;not null" json:"base_url"`
	Priority               int            `gorm:"not null;default:100;index" json:"priority"`
	Enabled                bool           `gorm:"not null;default:false;index" json:"enabled"`
	SupportedSourceLocales datatypes.JSON `gorm:"type:jsonb;not null;default:'[]'" json:"supported_source_locales"`
	SupportedTargetLocales datatypes.JSON `gorm:"type:jsonb;not null;default:'[]'" json:"supported_target_locales"`
	TimeoutSeconds         int            `gorm:"not null;default:60" json:"timeout_seconds"`
	DailyCharacterLimit    *int64         `json:"daily_character_limit,omitempty"`
	MonthlyCostLimit       *float64       `json:"monthly_cost_limit,omitempty"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
}

// TableName keeps the persistence name explicit and stable for migrations.
func (ProviderConfiguration) TableName() string {
	return "translation_provider_configs"
}
