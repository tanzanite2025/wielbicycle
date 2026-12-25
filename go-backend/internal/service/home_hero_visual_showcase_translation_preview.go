package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"commerce-platform/internal/domain/homevisualtile"
	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/pkg/translation"
)

const homeHeroTranslationSourceLocale = "zh_cn"

var (
	ErrInvalidHomeHeroTranslation             = errors.New("invalid homepage visual showcase translation")
	ErrHomeHeroTranslationProviderUnavailable = errors.New("homepage visual showcase translation provider is not configured")
)

type HomeHeroTranslationSourceCard struct {
	DesktopOrder int    `json:"desktop_order"`
	StorageKey   string `json:"storage_key"`
	Title        string `json:"title"`
	Caption      string `json:"caption"`
	AltText      string `json:"alt_text"`
}

type HomeHeroTranslationPreviewRequest struct {
	SourceLocale string                          `json:"source_locale"`
	Cards        []HomeHeroTranslationSourceCard `json:"cards"`
}

type HomeHeroCardTranslationPreview struct {
	homevisualtile.VisualShowcaseCardTranslationChange
	CurrentText *homevisualtile.VisualShowcaseCardTextChanges `json:"current_text,omitempty"`
}

type homeHeroTranslationTextEntry struct {
	cardIndex int
	field     string
	text      string
}

func (s *HomeVisualTileService) PreviewHomeHeroCardTranslations(ctx context.Context, provider translation.BatchTextTranslationProvider, request HomeHeroTranslationPreviewRequest) ([]HomeHeroCardTranslationPreview, error) {
	if request.SourceLocale != homeHeroTranslationSourceLocale || len(request.Cards) == 0 || len(request.Cards) > HomeHeroVisualShowcaseMaximumItemCount {
		return nil, ErrInvalidHomeHeroTranslation
	}

	var entries []homeHeroTranslationTextEntry
	positions := make(map[int]bool, len(request.Cards))
	for index, card := range request.Cards {
		if card.DesktopOrder < 1 || card.DesktopOrder > HomeHeroVisualShowcaseMaximumItemCount || positions[card.DesktopOrder] || strings.TrimSpace(card.Title) == "" || strings.TrimSpace(card.StorageKey) == "" {
			return nil, fmt.Errorf("%w: slot %d requires a unique position, image and title", ErrInvalidHomeHeroTranslation, card.DesktopOrder)
		}
		positions[card.DesktopOrder] = true
		for _, source := range []struct{ field, value string }{{"title", card.Title}, {"caption", card.Caption}, {"alt_text", card.AltText}} {
			text := strings.TrimSpace(source.value)
			if utf8.RuneCountInString(text) > translation.VolcengineTranslateTextMaximumBatchCharacters {
				return nil, fmt.Errorf("%w: text exceeds %d characters in slot %d", ErrInvalidHomeHeroTranslation, translation.VolcengineTranslateTextMaximumBatchCharacters, card.DesktopOrder)
			}
			if text != "" {
				entries = append(entries, homeHeroTranslationTextEntry{cardIndex: index, field: source.field, text: text})
			}
		}
	}
	if provider == nil || s == nil || s.repo == nil {
		return nil, ErrHomeHeroTranslationProviderUnavailable
	}

	targets := make([]string, 0)
	for _, locale := range locales.EnabledLocaleCodes() {
		if locale != homeHeroTranslationSourceLocale {
			targets = append(targets, locale)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	reviewedCards, err := s.repo.WithContext(ctx).ListVisualShowcaseTranslationTargetCards(HomeHeroVisualShowcaseTileSetKey, targets)
	if err != nil {
		return nil, err
	}
	rowsByLocale := make(map[string][]HomeHeroCardTranslationPreview, len(targets))
	for _, locale := range targets {
		rows := make([]HomeHeroCardTranslationPreview, len(request.Cards))
		for index, card := range request.Cards {
			current := reviewedCards[locale][card.DesktopOrder]
			rows[index].VisualShowcaseCardTranslationChange = homevisualtile.VisualShowcaseCardTranslationChange{
				Locale: locale, DesktopOrder: card.DesktopOrder, Create: current.ID == 0,
				ReviewedItemID: current.ID, ReviewedUpdatedAt: current.UpdatedAt,
			}
			if current.ID == 0 {
				rows[index].SourceStorageKey = strings.TrimSpace(card.StorageKey)
			} else {
				rows[index].CurrentText = &homevisualtile.VisualShowcaseCardTextChanges{
					Title: &current.Title, Caption: &current.Caption, AltText: &current.AltText,
				}
			}
		}
		rowsByLocale[locale] = rows
	}

	for start := 0; start < len(entries); {
		texts := make([]string, 0, translation.VolcengineTranslateTextMaximumBatchEntries)
		end, characterCount := start, 0
		for end < len(entries) && len(texts) < translation.VolcengineTranslateTextMaximumBatchEntries {
			characterCount += utf8.RuneCountInString(entries[end].text)
			if characterCount > translation.VolcengineTranslateTextMaximumBatchCharacters {
				break
			}
			texts = append(texts, entries[end].text)
			end++
		}
		translated, err := provider.TranslateTextsToLocales(ctx, translation.BatchTextTranslationRequest{
			SourceLocale: request.SourceLocale, TargetLocales: targets, Texts: texts, ContentType: translation.TranslationProviderContentTypePlainText,
		})
		if err != nil {
			return nil, err
		}
		for _, locale := range targets {
			if len(translated[locale]) != len(texts) {
				return nil, fmt.Errorf("incomplete homepage visual showcase translations for %s", locale)
			}
			for index, entry := range entries[start:end] {
				value := strings.TrimSpace(translated[locale][index])
				if value == "" {
					return nil, fmt.Errorf("empty homepage visual showcase translation for %s", locale)
				}
				fields := &rowsByLocale[locale][entry.cardIndex].Text
				switch entry.field {
				case "title":
					fields.Title = &value
				case "caption":
					fields.Caption = &value
				case "alt_text":
					fields.AltText = &value
				}
			}
		}
		start = end
	}

	result := make([]HomeHeroCardTranslationPreview, 0, len(targets)*len(request.Cards))
	for _, locale := range targets {
		result = append(result, rowsByLocale[locale]...)
	}
	return result, nil
}
