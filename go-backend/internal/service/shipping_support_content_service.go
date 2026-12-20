package service

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/repository"
)

const shippingSupportContentKey = "shipping_support_content"

type ShippingSupportContent struct {
	Overview       string `json:"overview"`
	DeliveryIssues string `json:"delivery_issues"`
	UpdatedAt      string `json:"updated_at,omitempty"`
}

type ShippingSupportContentResult struct {
	Content         ShippingSupportContent `json:"content"`
	Locale          string                 `json:"locale"`
	RequestedLocale string                 `json:"requested_locale"`
	Fallback        bool                   `json:"fallback"`
}

type ShippingSupportContentService struct {
	settings                       *repository.SettingRepository
	storefrontHTMLCacheInvalidator *StorefrontHTMLCacheInvalidator
}

func NewShippingSupportContentService(settings *repository.SettingRepository) *ShippingSupportContentService {
	return &ShippingSupportContentService{settings: settings}
}

func (s *ShippingSupportContentService) SetStorefrontHTMLCacheInvalidator(invalidator *StorefrontHTMLCacheInvalidator) {
	if s != nil {
		s.storefrontHTMLCacheInvalidator = invalidator
	}
}

func (s *ShippingSupportContentService) Get(locale string, publicOnly bool) (ShippingSupportContentResult, error) {
	if s == nil || s.settings == nil {
		return ShippingSupportContentResult{}, errors.New("shipping support content service is unavailable")
	}
	requested := normalizePolicyLocale(locale)
	for _, candidate := range policyLocaleFallbacks(requested) {
		var record *setting.Setting
		var err error
		if publicOnly {
			record, err = s.settings.GetPublic(shippingSupportContentKey, candidate)
		} else {
			record, err = s.settings.Get(shippingSupportContentKey, candidate)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		}
		if err != nil {
			return ShippingSupportContentResult{}, err
		}
		var content ShippingSupportContent
		if err := json.Unmarshal([]byte(record.Value), &content); err != nil {
			return ShippingSupportContentResult{}, errors.New("stored shipping support content is invalid JSON")
		}
		return ShippingSupportContentResult{Content: content, Locale: candidate, RequestedLocale: requested, Fallback: candidate != requested}, nil
	}
	return ShippingSupportContentResult{RequestedLocale: requested, Locale: "en", Fallback: true}, nil
}

func (s *ShippingSupportContentService) Update(locale string, content ShippingSupportContent) (ShippingSupportContentResult, error) {
	if s == nil || s.settings == nil {
		return ShippingSupportContentResult{}, errors.New("shipping support content service is unavailable")
	}
	locale = strings.TrimSpace(locale)
	if locale == "" {
		return ShippingSupportContentResult{}, errors.New("locale is required")
	}
	locale = normalizePolicyLocale(locale)
	content.Overview = strings.TrimSpace(content.Overview)
	content.DeliveryIssues = strings.TrimSpace(content.DeliveryIssues)
	content.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	payload, err := json.Marshal(content)
	if err != nil {
		return ShippingSupportContentResult{}, err
	}
	if err := s.settings.BatchSet([]setting.Setting{{Key: shippingSupportContentKey, Value: string(payload), Type: "json", Locale: locale, Group: "shipping_support", IsPublic: true, Description: "Editable shipping and delivery support content"}}); err != nil {
		return ShippingSupportContentResult{}, err
	}
	if s.storefrontHTMLCacheInvalidator != nil {
		s.storefrontHTMLCacheInvalidator.PurgeAllAsync("shipping support content updated")
	}
	return ShippingSupportContentResult{Content: content, Locale: locale, RequestedLocale: locale}, nil
}
