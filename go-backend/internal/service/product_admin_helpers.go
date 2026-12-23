package service

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"commerce-platform/internal/domain/currency"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"

	"gorm.io/gorm"
)

var productSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:[_-][a-z0-9]+)*$`)

var reservedProductSlugs = map[string]struct{}{
	"attributes":              {},
	"categories":              {},
	"chat":                    {},
	"specification-templates": {},
}

func mapProductRepositoryMutationError(err error) error {
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "uq_bicycle_tire_brand_article_no") {
		return fmt.Errorf("%w: Article No. already belongs to another tire product under this brand", ErrProductSpecInvalid)
	}
	switch {
	case errors.Is(err, repository.ErrProductMediaReferenceInvalid):
		return fmt.Errorf("%w: %v", ErrProductMediaInvalid, err)
	case errors.Is(err, repository.ErrProductVariantOptionValueReferenceInvalid):
		return fmt.Errorf("%w: %v", ErrProductVariantInvalid, err)
	case errors.Is(err, repository.ErrProductOptionValueRelationInvalid):
		return fmt.Errorf("%w: %v", ErrProductOptionRelationInvalid, err)
	default:
		return err
	}
}

func normalizeAdminProductSlug(value string) (string, error) {
	slug := strings.ToLower(strings.TrimSpace(value))
	if slug == "" {
		return "", fmt.Errorf("%w: slug is required", ErrProductSlugInvalid)
	}
	if _, reserved := reservedProductSlugs[slug]; reserved {
		return "", fmt.Errorf("%w: slug %q is reserved", ErrProductSlugInvalid, slug)
	}
	if strings.ContainsAny(slug, " /?#%") {
		return "", fmt.Errorf("%w: slug contains unsupported URL characters", ErrProductSlugInvalid)
	}
	if !productSlugPattern.MatchString(slug) {
		return "", fmt.Errorf("%w: slug must use lowercase letters, numbers, dashes, or underscores", ErrProductSlugInvalid)
	}
	return slug, nil
}

func normalizeAdminProductFulfillmentMode(value string) (string, error) {
	mode := product.NormalizeFulfillmentMode(value)
	if !product.IsValidFulfillmentMode(mode) {
		return "", fmt.Errorf("%w: fulfillment_mode must be stock or made_to_order", ErrProductFulfillmentModeInvalid)
	}
	return mode, nil
}

func sameProductInformationTemplateID(current, previous *uint) bool {
	return current != nil && previous != nil && *current == *previous
}

func (s *ProductService) normalizeAdminProductPriceCurrency(value string) (string, error) {
	primaryCurrency := s.primaryPricingCurrency()
	code := currency.NormalizeCode(value)
	if code == "" {
		code = primaryCurrency
	}
	if !currency.IsValidCode(code) || !currency.IsCatalogCode(code) {
		return "", fmt.Errorf("%w: unsupported product price currency", ErrProductVariantInvalid)
	}
	if code != primaryCurrency {
		return "", fmt.Errorf("%w: product price currency must match primary pricing currency %s", ErrProductVariantInvalid, primaryCurrency)
	}
	return code, nil
}

func normalizeStoredProductPriceCurrency(value string) string {
	code := currency.NormalizeCode(value)
	if !currency.IsValidCode(code) || !currency.IsCatalogCode(code) {
		return product.DefaultPriceCurrency
	}
	return code
}

type productCustomsInfo struct {
	HSCode             string
	CNCode             string
	CountryOfOrigin    string
	CustomsDescription string
}

func (s *ProductService) resolveProductCustomsInfo(profileID *uint, hsCode, cnCode, countryOfOrigin, customsDescription string) (productCustomsInfo, error) {
	if profileID == nil || *profileID == 0 {
		return normalizeProductCustomsInfo(hsCode, cnCode, countryOfOrigin, customsDescription)
	}
	if s.customsClassificationRepo == nil {
		return productCustomsInfo{}, fmt.Errorf("%w: customs classification repository is not configured", ErrProductCustomsProfileInvalid)
	}
	profile, err := s.customsClassificationRepo.FindByID(*profileID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return productCustomsInfo{}, ErrProductCustomsProfileNotFound
	}
	if err != nil {
		return productCustomsInfo{}, err
	}
	if profile.Status != product.CustomsClassificationStatusActive {
		return productCustomsInfo{}, fmt.Errorf("%w: profile is not active", ErrProductCustomsProfileInvalid)
	}
	return normalizeProductCustomsInfo(
		profile.HSCode,
		profile.CNCode,
		profile.CountryOfOrigin,
		profile.CustomsDescription,
	)
}

func normalizeProductCustomsInfo(hsCode, cnCode, countryOfOrigin, customsDescription string) (productCustomsInfo, error) {
	hsCode = strings.TrimSpace(hsCode)
	cnCode = strings.TrimSpace(cnCode)
	countryOfOrigin = strings.ToUpper(strings.TrimSpace(countryOfOrigin))
	customsDescription = strings.TrimSpace(customsDescription)

	if hsCode != "" && (len(hsCode) != 6 || !isDigitsOnly(hsCode)) {
		return productCustomsInfo{}, fmt.Errorf("%w: HS Code must contain exactly 6 digits", ErrProductCustomsInfoInvalid)
	}
	if cnCode != "" && (len(cnCode) != 8 || !isDigitsOnly(cnCode)) {
		return productCustomsInfo{}, fmt.Errorf("%w: CN Code must contain exactly 8 digits", ErrProductCustomsInfoInvalid)
	}
	if countryOfOrigin != "" && (len(countryOfOrigin) != 2 || !isUppercaseLettersOnly(countryOfOrigin)) {
		return productCustomsInfo{}, fmt.Errorf("%w: country of origin must be a 2-letter ISO code", ErrProductCustomsInfoInvalid)
	}
	if len(customsDescription) > 255 {
		return productCustomsInfo{}, fmt.Errorf("%w: customs description is too long", ErrProductCustomsInfoInvalid)
	}

	return productCustomsInfo{
		HSCode:             hsCode,
		CNCode:             cnCode,
		CountryOfOrigin:    countryOfOrigin,
		CustomsDescription: customsDescription,
	}, nil
}

func isDigitsOnly(value string) bool {
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return value != ""
}

func isUppercaseLettersOnly(value string) bool {
	for _, char := range value {
		if char < 'A' || char > 'Z' {
			return false
		}
	}
	return value != ""
}

func (s *ProductService) primaryPricingCurrency() string {
	if s == nil || s.currencyPolicy == nil {
		return product.DefaultPriceCurrency
	}
	value, err := s.currencyPolicy.PrimaryCurrency()
	if err != nil {
		return product.DefaultPriceCurrency
	}
	value = currency.NormalizeCode(value)
	if !currency.IsCatalogCode(value) {
		return product.DefaultPriceCurrency
	}
	return value
}
