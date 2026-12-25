package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"commerce-platform/internal/domain/refundcancellation"
	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/pkg/safehtml"
	"golang.org/x/net/html"
)

func (s *EditableStorefrontPolicyService) ListPublishedPolicyTargetLocales(ctx context.Context) ([]string, error) {
	if s == nil || s.settings == nil {
		return nil, errors.New("editable storefront policy service is unavailable")
	}
	records, err := s.settings.ListPublicSettingsByKeyAndLocales(ctx, s.settingsKey, locales.EnabledLocaleCodes())
	if err != nil {
		return nil, fmt.Errorf("load %s publication status: %w", s.settingsKey, err)
	}
	published := make([]string, 0, len(records))
	for _, record := range records {
		if record.Locale == "zh_cn" {
			continue
		}
		policy, err := decodePolicy(record.Value)
		if err == nil && refundCancellationPolicyHasPublishedBody(policy) {
			published = append(published, record.Locale)
		}
	}
	return published, nil
}

func (s *RefundCancellationPolicyService) ListPublishedRefundCancellationPolicyTargetLocales(ctx context.Context) ([]string, error) {
	return s.ListPublishedPolicyTargetLocales(ctx)
}

func refundCancellationPolicyHasPublishedBody(policy refundcancellation.Policy) bool {
	for _, section := range policy.Sections {
		if section.Image != nil || len(section.Bullets) > 0 {
			return true
		}
		if refundCancellationPolicyRichTextHasPublishedContent(section.Body) {
			return true
		}
	}
	return false
}

func refundCancellationPolicyRichTextHasPublishedContent(body string) bool {
	if body == "" {
		return false
	}
	sanitized, err := safehtml.Sanitize(body)
	if err != nil {
		return false
	}
	tokens := html.NewTokenizer(strings.NewReader(sanitized))
	for kind := tokens.Next(); kind != html.ErrorToken; kind = tokens.Next() {
		if kind == html.TextToken && strings.TrimSpace(string(tokens.Text())) != "" {
			return true
		}
		if kind == html.StartTagToken || kind == html.SelfClosingTagToken {
			tag := tokens.Token()
			for _, attr := range tag.Attr {
				if tag.Data == "img" && attr.Key == "src" && strings.TrimSpace(attr.Val) != "" {
					return true
				}
			}
		}
	}
	return false
}
