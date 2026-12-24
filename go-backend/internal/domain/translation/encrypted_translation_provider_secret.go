package translation

import "time"

// EncryptedProviderSecret holds the sealed value addressed by a provider credential's secret reference.
type EncryptedProviderSecret struct {
	SecretReference string    `gorm:"primaryKey;size:255" json:"-"`
	EncryptedValue  string    `gorm:"type:text;not null" json:"-"`
	UpdatedAt       time.Time `gorm:"not null" json:"-"`
}

func (EncryptedProviderSecret) TableName() string { return "translation_provider_secrets" }
