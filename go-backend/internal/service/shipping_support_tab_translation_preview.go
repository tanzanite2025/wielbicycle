package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/pkg/translation"
)

var ErrInvalidShippingSupportTabTranslation = errors.New("invalid shipping support tab translation")

type ShippingSupportTabTranslationRequest struct {
	Tab          ShippingSupportContentTab `json:"tab"`
	SourceLocale string                    `json:"source_locale"`
	TargetLocale string                    `json:"target_locale"`
	HTML         string                    `json:"html"`
}

type ShippingSupportTabTranslationPreview struct {
	Tab              ShippingSupportContentTab `json:"tab"`
	TargetLocale     string                    `json:"target_locale"`
	HTML             string                    `json:"html"`
	ExpectedVersion  string                    `json:"expected_version"`
	HasTargetContent bool                      `json:"has_target_content"`
}

func (s *ShippingSupportContentService) PreviewShippingSupportTabTranslation(ctx context.Context, provider translation.BatchTextTranslationProvider, request ShippingSupportTabTranslationRequest) (ShippingSupportTabTranslationPreview, error) {
	result := ShippingSupportTabTranslationPreview{}
	if shippingSupportTabSettingsKeys[request.Tab] == "" || request.SourceLocale != "zh_cn" || request.TargetLocale == "zh_cn" || !locales.IsSupportedCode(request.TargetLocale) {
		return result, ErrInvalidShippingSupportTabTranslation
	}
	body := strings.TrimSpace(request.HTML)
	var batch policyRichTextTranslationBatch
	if err := batch.addRichTextField(&body); err != nil {
		return result, fmt.Errorf("%w: %v", ErrInvalidShippingSupportTabTranslation, err)
	}
	if len(batch.segments) == 0 {
		return result, fmt.Errorf("%w: the selected tab must contain translatable text", ErrInvalidShippingSupportTabTranslation)
	}
	if err := batch.validateProviderLimits(); err != nil {
		return result, fmt.Errorf("%w: %v", ErrInvalidShippingSupportTabTranslation, err)
	}
	if provider == nil {
		return result, ErrHomeSEOTranslationProviderUnavailable
	}
	target, err := s.Get(request.TargetLocale, false)
	if err != nil {
		return result, err
	}
	status := target.Tabs[request.Tab]
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if err := batch.translateToLocale(ctx, provider, request.SourceLocale, request.TargetLocale); err != nil {
		return result, err
	}
	return ShippingSupportTabTranslationPreview{
		Tab: request.Tab, TargetLocale: request.TargetLocale, HTML: body, ExpectedVersion: *status.Version,
		HasTargetContent: !status.Fallback && (status.Version != nil && *status.Version != "" || strings.TrimSpace(target.Content.shippingSupportTabBody(request.Tab)) != ""),
	}, nil
}
