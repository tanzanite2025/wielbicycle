package repository

import (
	"errors"
	"fmt"
	"strings"

	"commerce-platform/internal/domain/homevisualtile"

	"gorm.io/gorm"
)

var (
	ErrVisualShowcaseTranslationReviewStale        = errors.New("visual showcase translation review is stale")
	ErrVisualShowcaseTranslationSourceImageUnsaved = errors.New("visual showcase translation source image is unsaved or changed")
)

func (r *HomeVisualTileRepository) ListVisualShowcaseTranslationTargetCards(collectionKey string, locales []string) (map[string]map[int]homevisualtile.Tile, error) {
	var cards []homevisualtile.Tile
	if err := r.db.Where("showcase_key = ? AND locale IN ?", collectionKey, locales).Find(&cards).Error; err != nil {
		return nil, err
	}
	byLocale := make(map[string]map[int]homevisualtile.Tile, len(locales))
	for _, locale := range locales {
		byLocale[locale] = make(map[int]homevisualtile.Tile)
	}
	for _, card := range cards {
		byLocale[card.Locale][card.DesktopOrder] = card
	}
	return byLocale, nil
}

func (r *HomeVisualTileRepository) SaveVisualShowcaseCardTranslations(collectionKey, sourceLocale string, changes []homevisualtile.VisualShowcaseCardTranslationChange) error {
	return runWithDedicatedPublicObjectNamespaceTransactionLock(r.db.Statement.Context, r.db, dedicatedHomeVisualObjectNamespace, func(tx *gorm.DB) error {
		locales := []string{sourceLocale}
		for _, change := range changes {
			locales = append(locales, change.Locale)
		}
		cards, err := r.WithTx(tx).ListVisualShowcaseTranslationTargetCards(collectionKey, locales)
		if err != nil {
			return err
		}
		var newCards []homevisualtile.Tile
		for _, change := range changes {
			current := cards[change.Locale][change.DesktopOrder]
			if change.Create {
				source := cards[sourceLocale][change.DesktopOrder]
				if current.ID != 0 {
					return fmt.Errorf("%w: %s slot %d", ErrVisualShowcaseTranslationReviewStale, change.Locale, change.DesktopOrder)
				}
				if source.ID == 0 || source.StorageKey != change.SourceStorageKey {
					return fmt.Errorf("%w: slot %d", ErrVisualShowcaseTranslationSourceImageUnsaved, change.DesktopOrder)
				}
				newCard := homevisualtile.Tile{
					TileSetKey: collectionKey, Locale: change.Locale, DesktopOrder: change.DesktopOrder,
					ImageURL: source.ImageURL, ThumbnailURL: source.ThumbnailURL, StorageKey: source.StorageKey,
					MobilePairIndex: source.MobilePairIndex, LayoutVariant: source.LayoutVariant,
					Width: source.Width, Height: source.Height, IsPublished: true, Title: *change.Text.Title,
				}
				if strings.TrimSpace(newCard.ThumbnailURL) == "" {
					newCard.ThumbnailURL = source.ImageURL
				}
				if change.Text.Caption != nil {
					newCard.Caption = *change.Text.Caption
				}
				if change.Text.AltText != nil {
					newCard.AltText = *change.Text.AltText
				}
				newCards = append(newCards, newCard)
				continue
			}
			if current.ID == 0 || current.ID != change.ReviewedItemID || !current.UpdatedAt.Equal(change.ReviewedUpdatedAt) {
				return fmt.Errorf("%w: %s slot %d", ErrVisualShowcaseTranslationReviewStale, change.Locale, change.DesktopOrder)
			}
			updates := make(map[string]any, 3)
			if change.Text.Title != nil {
				updates["title"] = *change.Text.Title
			}
			if change.Text.Caption != nil {
				updates["caption"] = *change.Text.Caption
			}
			if change.Text.AltText != nil {
				updates["alt_text"] = *change.Text.AltText
			}
			if err := tx.Model(&current).Updates(updates).Error; err != nil {
				return err
			}
		}
		if len(newCards) == 0 {
			return nil
		}
		if r.validateImageBindings == nil {
			return ErrVisualShowcaseTransactionalImageBindingValidationUnavailable
		}
		if err := r.validateImageBindings(tx, newCards, nil); err != nil {
			return err
		}
		return tx.Create(&newCards).Error
	})
}
