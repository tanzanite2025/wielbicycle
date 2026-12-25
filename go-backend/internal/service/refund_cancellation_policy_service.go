package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	orderdomain "commerce-platform/internal/domain/order"
	refundcancellationdomain "commerce-platform/internal/domain/refundcancellation"
	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/repository"
	"gorm.io/gorm"
)

type RefundCancellationPolicyResult struct {
	Policy          refundcancellationdomain.Policy `json:"policy"`
	Locale          string                          `json:"locale"`
	RequestedLocale string                          `json:"requested_locale"`
	Fallback        bool                            `json:"fallback"`
	Version         *string                         `json:"version,omitempty"`
}

type RefundCancellationPolicyService struct {
	*EditableStorefrontPolicyService
}

type EditableStorefrontPolicyService struct {
	settings                       *repository.SettingRepository
	storefrontHTMLCacheInvalidator *StorefrontHTMLCacheInvalidator
	settingsKey                    string
	settingsGroup                  string
	policyName                     string
	defaultEnglishPolicy           func() refundcancellationdomain.Policy
}

func NewRefundCancellationPolicyService(settings *repository.SettingRepository) *RefundCancellationPolicyService {
	return &RefundCancellationPolicyService{&EditableStorefrontPolicyService{
		settings:             settings,
		settingsKey:          refundcancellationdomain.Key,
		settingsGroup:        refundcancellationdomain.Group,
		policyName:           "refund and cancellation policy",
		defaultEnglishPolicy: refundcancellationdomain.DefaultPolicy,
	}}
}

func (s *EditableStorefrontPolicyService) SetStorefrontHTMLCacheInvalidator(invalidator *StorefrontHTMLCacheInvalidator) {
	s.storefrontHTMLCacheInvalidator = invalidator
}

func (s *EditableStorefrontPolicyService) GetPublic(locale string) (RefundCancellationPolicyResult, error) {
	return s.get(locale, true)
}

func (s *EditableStorefrontPolicyService) GetAdmin(locale string) (RefundCancellationPolicyResult, error) {
	return s.get(locale, false)
}

func (s *EditableStorefrontPolicyService) Update(locale string, policy refundcancellationdomain.Policy, expectedVersion ...string) (RefundCancellationPolicyResult, error) {
	if s == nil || s.settings == nil {
		return RefundCancellationPolicyResult{}, errors.New("editable storefront policy service is unavailable")
	}

	locale = normalizePolicyLocale(locale)
	normalized, err := refundcancellationdomain.Normalize(policy)
	if err != nil {
		return RefundCancellationPolicyResult{}, err
	}
	normalized.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	payload, err := json.Marshal(normalized)
	if err != nil {
		return RefundCancellationPolicyResult{}, err
	}
	record := setting.Setting{
		Key:         s.settingsKey,
		Value:       string(payload),
		Type:        "json",
		Locale:      locale,
		Group:       s.settingsGroup,
		IsPublic:    true,
		Description: "Editable " + s.policyName + " content",
	}
	var version *string
	if len(expectedVersion) != 0 {
		if err := s.settings.SetWithExpectedVersion(&record, expectedVersion[0]); err != nil {
			return RefundCancellationPolicyResult{}, err
		}
		storedVersion := record.UpdatedAt.UTC().Format(time.RFC3339Nano)
		version = &storedVersion
	} else {
		records := []setting.Setting{record}
		if err := s.settings.BatchSet(records); err != nil {
			return RefundCancellationPolicyResult{}, err
		}
		record = records[0]
	}
	if record.Value != string(payload) {
		normalized, err = decodePolicy(record.Value)
		if err != nil {
			return RefundCancellationPolicyResult{}, err
		}
	}
	s.storefrontHTMLCacheInvalidator.PurgeAllAsync(s.policyName + " updated")

	return RefundCancellationPolicyResult{
		Policy:          normalized,
		Locale:          locale,
		RequestedLocale: locale,
		Fallback:        false,
		Version:         version,
	}, nil
}

func (s *RefundCancellationPolicyService) BuildOrderDisclosure(
	settings *repository.SettingRepository,
	orderID uint,
	locale string,
	policyURL string,
	source string,
	consentedAt *time.Time,
) (*orderdomain.PolicyDisclosure, error) {
	if orderID == 0 {
		return nil, errors.New("order id is required for policy disclosure")
	}
	if settings == nil {
		return nil, errors.New("refund and cancellation policy settings repository is unavailable")
	}

	// The order snapshot must match the public policy rendered to the buyer.
	// Never capture an admin-only draft as historical customer evidence.
	result, err := s.getWithSettings(settings, locale, true)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(result.Policy)
	if err != nil {
		return nil, fmt.Errorf("marshal refund and cancellation policy snapshot: %w", err)
	}
	hash := sha256.Sum256(payload)
	hashValue := hex.EncodeToString(hash[:])
	if strings.TrimSpace(policyURL) == "" {
		policyURL = "/support/refund-cancellation"
	}
	if strings.TrimSpace(source) == "" {
		source = "checkout_order_creation"
	}
	disclosedAt := time.Now().UTC()
	var normalizedConsent *time.Time
	if consentedAt != nil && !consentedAt.IsZero() {
		value := consentedAt.UTC()
		normalizedConsent = &value
	}

	return &orderdomain.PolicyDisclosure{
		OrderID:         orderID,
		PolicyKey:       refundcancellationdomain.Key,
		Locale:          result.Locale,
		RequestedLocale: result.RequestedLocale,
		Fallback:        result.Fallback,
		PolicyVersion:   "sha256:" + hashValue,
		PolicyHash:      hashValue,
		PolicyJSON:      string(payload),
		PolicyURL:       strings.TrimSpace(policyURL),
		DisclosedAt:     disclosedAt,
		ConsentedAt:     normalizedConsent,
		Source:          source,
	}, nil
}

func (s *EditableStorefrontPolicyService) get(locale string, publicOnly bool) (RefundCancellationPolicyResult, error) {
	if s == nil || s.settings == nil {
		return RefundCancellationPolicyResult{}, errors.New("editable storefront policy service is unavailable")
	}
	return s.getWithSettings(s.settings, locale, publicOnly)
}

func (s *EditableStorefrontPolicyService) getWithSettings(settings *repository.SettingRepository, locale string, publicOnly bool) (RefundCancellationPolicyResult, error) {
	requestedLocale := normalizePolicyLocale(locale)
	candidateLocales := policyLocaleFallbacks(requestedLocale)
	// The storefront already has a localized warranty policy for every language.
	// Use it until an administrator publishes that language's editable version.
	if publicOnly && s.defaultEnglishPolicy == nil {
		candidateLocales = []string{requestedLocale}
	}
	for _, candidateLocale := range candidateLocales {
		var record *setting.Setting
		var err error
		if publicOnly {
			record, err = settings.GetPublic(s.settingsKey, candidateLocale)
		} else {
			record, err = settings.Get(s.settingsKey, candidateLocale)
		}
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return RefundCancellationPolicyResult{}, fmt.Errorf("load %s for locale %q: %w", s.settingsKey, candidateLocale, err)
		}

		policy, err := decodePolicy(record.Value)
		if err != nil {
			return RefundCancellationPolicyResult{}, err
		}
		if publicOnly && s.defaultEnglishPolicy == nil && !refundCancellationPolicyHasPublishedBody(policy) {
			continue
		}
		var version *string
		if !publicOnly {
			storedVersion := ""
			if candidateLocale == requestedLocale {
				storedVersion = record.UpdatedAt.UTC().Format(time.RFC3339Nano)
			}
			version = &storedVersion
		}
		return RefundCancellationPolicyResult{
			Policy:          policy,
			Locale:          candidateLocale,
			RequestedLocale: requestedLocale,
			Fallback:        candidateLocale != requestedLocale,
			Version:         version,
		}, nil
	}

	var defaultPolicy refundcancellationdomain.Policy
	defaultLocale := requestedLocale
	if s.defaultEnglishPolicy != nil {
		defaultPolicy = s.defaultEnglishPolicy()
		defaultLocale = "en"
	}
	policy, err := refundcancellationdomain.Normalize(defaultPolicy)
	if err != nil {
		return RefundCancellationPolicyResult{}, err
	}
	var version *string
	if !publicOnly {
		missingVersion := ""
		version = &missingVersion
	}
	return RefundCancellationPolicyResult{
		Policy:          policy,
		Locale:          defaultLocale,
		RequestedLocale: requestedLocale,
		Fallback:        true,
		Version:         version,
	}, nil
}

func decodePolicy(value string) (refundcancellationdomain.Policy, error) {
	var policy refundcancellationdomain.Policy
	if err := json.Unmarshal([]byte(value), &policy); err != nil {
		return refundcancellationdomain.Policy{}, errors.New("stored policy is invalid JSON")
	}
	return refundcancellationdomain.Normalize(policy)
}

func normalizePolicyLocale(locale string) string {
	locale = strings.TrimSpace(strings.ToLower(strings.ReplaceAll(locale, "-", "_")))
	if locale == "" {
		return "en"
	}
	if locale == "zh" || locale == "zh_cn" || locale == "zh_hans" {
		return "zh_cn"
	}
	if index := strings.Index(locale, "_"); index > 0 {
		return locale[:index]
	}
	return locale
}

func policyLocaleFallbacks(locale string) []string {
	locales := make([]string, 0, 2)
	seen := make(map[string]struct{}, 2)
	for _, candidate := range []string{locale, "en"} {
		if candidate == "" {
			continue
		}
		if _, exists := seen[candidate]; exists {
			continue
		}
		seen[candidate] = struct{}{}
		locales = append(locales, candidate)
	}
	return locales
}
