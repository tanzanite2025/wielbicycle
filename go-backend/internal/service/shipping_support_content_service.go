package service

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/repository"
)

const shippingSupportContentKey = "shipping_support_content"

type ShippingSupportContentTab string

const (
	ShippingSupportOverviewTab       ShippingSupportContentTab = "overview"
	ShippingSupportDeliveryIssuesTab ShippingSupportContentTab = "delivery_issues"
)

var shippingSupportTabSettingsKeys = map[ShippingSupportContentTab]string{
	ShippingSupportOverviewTab:       "shipping_support_content_overview",
	ShippingSupportDeliveryIssuesTab: "shipping_support_content_delivery_issues",
}

var ErrInvalidShippingSupportContentTab = errors.New("invalid shipping support content tab or locale")

type ShippingSupportContent struct {
	Overview       string `json:"overview"`
	DeliveryIssues string `json:"delivery_issues"`
	UpdatedAt      string `json:"updated_at,omitempty"`
}

type ShippingSupportContentResult struct {
	Content         ShippingSupportContent                                        `json:"content"`
	Locale          string                                                        `json:"locale"`
	RequestedLocale string                                                        `json:"requested_locale"`
	Fallback        bool                                                          `json:"fallback"`
	Tabs            map[ShippingSupportContentTab]ShippingSupportContentTabStatus `json:"tabs"`
}

type ShippingSupportContentTabStatus struct {
	Locale   string  `json:"locale"`
	Fallback bool    `json:"fallback"`
	Version  *string `json:"version,omitempty"`
}

type ShippingSupportContentTabResult struct {
	Tab       ShippingSupportContentTab `json:"tab"`
	Locale    string                    `json:"locale"`
	HTML      string                    `json:"html"`
	Version   string                    `json:"version"`
	UpdatedAt string                    `json:"updated_at"`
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
	result := ShippingSupportContentResult{
		Locale: "en", RequestedLocale: requested, Fallback: true,
		Tabs: make(map[ShippingSupportContentTab]ShippingSupportContentTabStatus, len(shippingSupportTabSettingsKeys)),
	}
	for _, candidate := range policyLocaleFallbacks(requested) {
		content, statuses, err := s.loadShippingSupportTabsForExactLocale(candidate, publicOnly)
		if err != nil {
			return ShippingSupportContentResult{}, err
		}
		for tab, status := range statuses {
			if _, exists := result.Tabs[tab]; exists {
				continue
			}
			status.Fallback = candidate != requested
			if status.Fallback && !publicOnly {
				missingVersion := ""
				status.Version = &missingVersion
			}
			result.Tabs[tab] = status
			result.Content.setShippingSupportTabBody(tab, content.shippingSupportTabBody(tab))
		}
		if candidate == requested && len(statuses) > 0 {
			result.Locale = requested
			result.Fallback = false
		}
		if result.Content.UpdatedAt == "" {
			result.Content.UpdatedAt = content.UpdatedAt
		}
		if len(result.Tabs) == len(shippingSupportTabSettingsKeys) {
			break
		}
	}
	for tab := range shippingSupportTabSettingsKeys {
		if _, exists := result.Tabs[tab]; !exists {
			status := ShippingSupportContentTabStatus{Locale: "en", Fallback: true}
			if !publicOnly {
				missingVersion := ""
				status.Version = &missingVersion
			}
			result.Tabs[tab] = status
		}
	}
	return result, nil
}

func (s *ShippingSupportContentService) loadShippingSupportTabsForExactLocale(locale string, publicOnly bool) (ShippingSupportContent, map[ShippingSupportContentTab]ShippingSupportContentTabStatus, error) {
	keys := []string{shippingSupportContentKey, shippingSupportTabSettingsKeys[ShippingSupportOverviewTab], shippingSupportTabSettingsKeys[ShippingSupportDeliveryIssuesTab]}
	records, err := s.settings.GetByKeys(keys, locale)
	if err != nil {
		return ShippingSupportContent{}, nil, err
	}
	byKey := make(map[string]setting.Setting, len(records))
	for _, record := range records {
		if !publicOnly || record.IsPublic {
			byKey[record.Key] = record
		}
	}
	var content ShippingSupportContent
	statuses := make(map[ShippingSupportContentTab]ShippingSupportContentTabStatus, len(shippingSupportTabSettingsKeys))
	legacy, hasLegacy := byKey[shippingSupportContentKey]
	if hasLegacy && len(byKey) < len(keys) && json.Unmarshal([]byte(legacy.Value), &content) != nil {
		return ShippingSupportContent{}, nil, errors.New("stored shipping support content is invalid JSON")
	}
	for tab, key := range shippingSupportTabSettingsKeys {
		status := ShippingSupportContentTabStatus{Locale: locale}
		version := ""
		if current, exists := byKey[key]; exists {
			content.setShippingSupportTabBody(tab, current.Value)
			updatedAt := current.UpdatedAt.UTC().Format(time.RFC3339Nano)
			version = updatedAt
			if previousUpdate, err := time.Parse(time.RFC3339Nano, content.UpdatedAt); err != nil || current.UpdatedAt.After(previousUpdate) {
				content.UpdatedAt = updatedAt
			}
		} else if !hasLegacy {
			continue
		}
		if !publicOnly {
			status.Version = &version
		}
		statuses[tab] = status
	}
	return content, statuses, nil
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
	records := make([]setting.Setting, 0, len(shippingSupportTabSettingsKeys))
	for tab := range shippingSupportTabSettingsKeys {
		records = append(records, newShippingSupportTabSetting(locale, tab, content.shippingSupportTabBody(tab)))
	}
	if err := s.settings.BatchSet(records); err != nil {
		return ShippingSupportContentResult{}, err
	}
	s.purgeShippingSupportContentCache()
	return s.Get(locale, false)
}

func (s *ShippingSupportContentService) UpdateShippingSupportTab(locale string, tab ShippingSupportContentTab, body, expectedVersion string) (ShippingSupportContentTabResult, error) {
	if s == nil || s.settings == nil {
		return ShippingSupportContentTabResult{}, errors.New("shipping support content service is unavailable")
	}
	if !locales.IsSupportedCode(locale) || shippingSupportTabSettingsKeys[tab] == "" {
		return ShippingSupportContentTabResult{}, ErrInvalidShippingSupportContentTab
	}
	record := newShippingSupportTabSetting(locale, tab, body)
	if err := s.settings.SetWithExpectedVersion(&record, expectedVersion); err != nil {
		return ShippingSupportContentTabResult{}, err
	}
	s.purgeShippingSupportContentCache()
	version := record.UpdatedAt.UTC().Format(time.RFC3339Nano)
	return ShippingSupportContentTabResult{Tab: tab, Locale: locale, HTML: record.Value, Version: version, UpdatedAt: version}, nil
}

func newShippingSupportTabSetting(locale string, tab ShippingSupportContentTab, body string) setting.Setting {
	return setting.Setting{Key: shippingSupportTabSettingsKeys[tab], Value: strings.TrimSpace(body), Type: "string", Locale: locale, Group: "shipping_support", IsPublic: true, Description: "Editable shipping and delivery support tab content"}
}

func (content ShippingSupportContent) shippingSupportTabBody(tab ShippingSupportContentTab) string {
	if tab == ShippingSupportOverviewTab {
		return content.Overview
	}
	return content.DeliveryIssues
}

func (content *ShippingSupportContent) setShippingSupportTabBody(tab ShippingSupportContentTab, body string) {
	if tab == ShippingSupportOverviewTab {
		content.Overview = body
	} else {
		content.DeliveryIssues = body
	}
}

func (s *ShippingSupportContentService) purgeShippingSupportContentCache() {
	if s.storefrontHTMLCacheInvalidator != nil {
		s.storefrontHTMLCacheInvalidator.PurgeAllAsync("shipping support content updated")
	}
}
