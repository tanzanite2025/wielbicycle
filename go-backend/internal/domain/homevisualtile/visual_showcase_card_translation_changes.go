package homevisualtile

import "time"

const (
	VisualShowcaseTitleMaximumCharacters   = 255
	VisualShowcaseAltTextMaximumCharacters = 500
)

// VisualShowcaseCardTextChanges distinguishes an omitted field from an intentionally empty caption or alt text.
type VisualShowcaseCardTextChanges struct {
	Title   *string `json:"title,omitempty"`
	Caption *string `json:"caption,omitempty"`
	AltText *string `json:"alt_text,omitempty"`
}

type VisualShowcaseCardVersion struct {
	DesktopOrder int       `json:"desktop_order"`
	ID           uint      `json:"id"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (version VisualShowcaseCardVersion) MatchesCard(card Tile) bool {
	return version.ID == card.ID && (version.ID == 0 || version.UpdatedAt.Equal(card.UpdatedAt))
}

type VisualShowcaseCardTranslationChange struct {
	Locale            string                        `json:"locale"`
	DesktopOrder      int                           `json:"desktop_order"`
	Create            bool                          `json:"create"`
	SourceStorageKey  string                        `json:"source_storage_key,omitempty"`
	ReviewedItemID    uint                          `json:"reviewed_item_id"`
	ReviewedUpdatedAt time.Time                     `json:"reviewed_updated_at"`
	Text              VisualShowcaseCardTextChanges `json:"text"`
}
