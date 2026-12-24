package translation

import "time"

// ProviderCredential stores the reference and health state of one provider
// credential. The secret itself is resolved by the secret-management boundary
// and never belongs in this model.
type ProviderCredential struct {
	ID                      uint       `gorm:"primaryKey" json:"id"`
	ProviderConfigurationID uint       `gorm:"not null;index" json:"provider_configuration_id"`
	SecretReference         string     `gorm:"size:255;not null" json:"secret_reference"`
	Priority                int        `gorm:"not null;default:100;index" json:"priority"`
	Enabled                 bool       `gorm:"not null;default:true;index" json:"enabled"`
	CooldownUntil           *time.Time `json:"cooldown_until,omitempty"`
	LastSuccessAt           *time.Time `json:"last_success_at,omitempty"`
	LastFailureAt           *time.Time `json:"last_failure_at,omitempty"`
	FailureCount            int        `gorm:"not null;default:0" json:"failure_count"`
	UsageWindowStartedAt    *time.Time `json:"usage_window_started_at,omitempty"`
	UsedCharacters          int64      `gorm:"not null;default:0" json:"used_characters"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`
}

// TableName keeps the persistence name explicit and stable for migrations.
func (ProviderCredential) TableName() string {
	return "translation_provider_credentials"
}
