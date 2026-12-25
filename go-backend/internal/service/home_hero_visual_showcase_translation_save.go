package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"commerce-platform/internal/domain/homevisualtile"
	"commerce-platform/internal/pkg/locales"
)

func (s *HomeVisualTileService) SaveReviewedHomeHeroCardTranslations(ctx context.Context, changes []homevisualtile.VisualShowcaseCardTranslationChange) error {
	if s == nil || s.repo == nil {
		return ErrHomeVisualTileStorageUnavailable
	}
	if len(changes) == 0 || len(changes) > HomeHeroVisualShowcaseMaximumItemCount*(len(locales.EnabledLocaleCodes())-1) {
		return ErrInvalidHomeHeroTranslation
	}
	type localizedSlot struct {
		locale string
		order  int
	}
	seen := make(map[localizedSlot]bool, len(changes))
	for index := range changes {
		change := &changes[index]
		slot := localizedSlot{change.Locale, change.DesktopOrder}
		if !locales.IsSupportedCode(change.Locale) || change.Locale == homeHeroTranslationSourceLocale ||
			change.DesktopOrder < 1 || change.DesktopOrder > HomeHeroVisualShowcaseMaximumItemCount || seen[slot] {
			return ErrInvalidHomeHeroTranslation
		}
		seen[slot] = true
		if change.Create {
			change.SourceStorageKey = strings.TrimSpace(change.SourceStorageKey)
			if change.ReviewedItemID != 0 || change.SourceStorageKey == "" || change.Text.Title == nil {
				return ErrInvalidHomeHeroTranslation
			}
		} else if change.ReviewedItemID == 0 || change.ReviewedUpdatedAt.IsZero() {
			return ErrInvalidHomeHeroTranslation
		}
		if change.Text.Title == nil && change.Text.Caption == nil && change.Text.AltText == nil {
			return ErrInvalidHomeHeroTranslation
		}
		for _, field := range []**string{&change.Text.Title, &change.Text.Caption, &change.Text.AltText} {
			if *field != nil {
				value := strings.TrimSpace(**field)
				*field = &value
			}
		}
		if change.Text.Title != nil && *change.Text.Title == "" {
			return ErrHomeVisualTileTitleRequired
		}
		if (change.Text.Title != nil && utf8.RuneCountInString(*change.Text.Title) > homevisualtile.VisualShowcaseTitleMaximumCharacters) ||
			(change.Text.AltText != nil && utf8.RuneCountInString(*change.Text.AltText) > homevisualtile.VisualShowcaseAltTextMaximumCharacters) {
			return fmt.Errorf("%w: title or alt text is too long for %s slot %d", ErrInvalidHomeHeroTranslation, change.Locale, change.DesktopOrder)
		}
	}
	return s.repo.WithContext(ctx).SaveVisualShowcaseCardTranslations(HomeHeroVisualShowcaseTileSetKey, homeHeroTranslationSourceLocale, changes)
}
