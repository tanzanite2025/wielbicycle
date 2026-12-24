package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"commerce-platform/internal/domain/seo"
	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/pkg/translation"
)

const homeSEOTranslationSourceLocale = "zh_cn"

var ErrHomeSEOTranslationProviderUnavailable = errors.New("home SEO translation provider is not configured")

type HomeSEOTranslationPreviewRequest struct {
	SourceLocale string `json:"source_locale"`
	seo.Settings
}

type HomeSEOTranslationPreviewRow struct {
	Locale          string `json:"locale"`
	MetaTitle       string `json:"meta_title,omitempty"`
	MetaDescription string `json:"meta_description,omitempty"`
	ValidationError string `json:"validation_error,omitempty"`
}

// HomeSEOTranslationPreviewService works only with the editor's submitted text.
// It has no dependency on the settings repository or the storefront cache.
type HomeSEOTranslationPreviewService struct {
	provider translation.BatchTextTranslationProvider
}

func NewHomeSEOTranslationPreviewService(provider translation.BatchTextTranslationProvider) *HomeSEOTranslationPreviewService {
	return &HomeSEOTranslationPreviewService{provider: provider}
}

func (s *HomeSEOTranslationPreviewService) PreviewHomeSEOTranslations(ctx context.Context, request HomeSEOTranslationPreviewRequest) ([]HomeSEOTranslationPreviewRow, error) {
	if request.SourceLocale != homeSEOTranslationSourceLocale {
		return nil, fmt.Errorf("%w: source_locale must be zh_cn", ErrInvalidSEOSettings)
	}
	source, err := normalizeSEOSettings(request.Settings)
	if err != nil {
		return nil, err
	}
	var texts []string
	for _, value := range []string{source.MetaTitle, source.MetaDescription} {
		if value != "" {
			texts = append(texts, value)
		}
	}
	if len(texts) == 0 {
		return nil, fmt.Errorf("%w: enter a Chinese title or description", ErrInvalidSEOSettings)
	}
	if s.provider == nil {
		return nil, ErrHomeSEOTranslationProviderUnavailable
	}

	var targets []string
	for _, locale := range locales.EnabledLocaleCodes() {
		if locale != homeSEOTranslationSourceLocale {
			targets = append(targets, locale)
		}
	}
	translations, err := s.provider.TranslateTextsToLocales(ctx, translation.BatchTextTranslationRequest{
		SourceLocale:  homeSEOTranslationSourceLocale,
		TargetLocales: targets,
		Texts:         texts,
		ContentType:   translation.TranslationProviderContentTypePlainText,
	})
	if err != nil {
		return nil, err
	}

	rows := make([]HomeSEOTranslationPreviewRow, 0, len(targets))
	for _, locale := range targets {
		translated := translations[locale]
		if len(translated) != len(texts) {
			return nil, fmt.Errorf("incomplete home SEO translation for %s", locale)
		}
		for _, text := range translated {
			if strings.TrimSpace(text) == "" {
				return nil, fmt.Errorf("empty home SEO translation for %s", locale)
			}
		}
		row := HomeSEOTranslationPreviewRow{Locale: locale}
		if source.MetaTitle != "" {
			row.MetaTitle = strings.TrimSpace(translated[0])
		}
		if source.MetaDescription != "" {
			row.MetaDescription = strings.TrimSpace(translated[len(translated)-1])
		}
		if _, err := normalizeSEOSettings(seo.Settings{MetaTitle: row.MetaTitle, MetaDescription: row.MetaDescription}); err != nil {
			row.ValidationError = err.Error()
		}
		rows = append(rows, row)
	}
	return rows, nil
}
