package translation

import "time"

// GlossaryTerm stores one preferred translation or protected term.
type GlossaryTerm struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	SourceLocale string    `gorm:"size:20;not null" json:"source_locale"`
	SourceTerm   string    `gorm:"type:text;not null" json:"source_term"`
	TargetLocale string    `gorm:"size:20;not null" json:"target_locale"`
	TargetTerm   string    `gorm:"type:text;not null" json:"target_term"`
	TermType     string    `gorm:"size:40;not null" json:"term_type"`
	Enabled      bool      `gorm:"not null;default:true;index" json:"enabled"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName keeps the persistence name explicit and stable for migrations.
func (GlossaryTerm) TableName() string {
	return "translation_glossary_terms"
}
