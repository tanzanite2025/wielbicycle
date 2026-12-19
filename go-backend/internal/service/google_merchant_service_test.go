package service

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"commerce-platform/internal/domain/currency"
	"commerce-platform/internal/domain/merchant"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/pkg/config"
	"commerce-platform/internal/repository"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestGoogleMerchantUpdateOfferBlocksSyncedRemoteIdentityChange(t *testing.T) {
	_, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	seedGoogleMerchantOffer(t, googleMerchantService, productRecord.ID, variantRecord.ID, "synced")

	_, err := googleMerchantService.UpdateOffer(1, GoogleMerchantOfferInput{
		ProductID:             productRecord.ID,
		VariantID:             variantRecord.ID,
		OfferID:               "tz-wheel-updated",
		Brand:                 "Commerce Platform",
		Condition:             "new",
		GoogleProductCategory: "Sporting Goods",
		IdentifierExists:      boolPtrForGoogleMerchantTest(false),
		TargetCountry:         "US",
		ContentLanguage:       "en",
		CurrencyCode:          "USD",
		FeedLabel:             "US",
		PublicationStatus:     "ready",
	})
	if !errors.Is(err, ErrGoogleMerchantOfferInvalid) || !strings.Contains(err.Error(), "remove it from Google first") {
		t.Fatalf("UpdateOffer() error = %v, want remote identity guard", err)
	}
}

func TestGoogleMerchantUpdateOfferMarksSyncedPayloadChangeReady(t *testing.T) {
	_, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	seedGoogleMerchantOffer(t, googleMerchantService, productRecord.ID, variantRecord.ID, "synced")

	updated, err := googleMerchantService.UpdateOffer(1, GoogleMerchantOfferInput{
		ProductID:             productRecord.ID,
		VariantID:             variantRecord.ID,
		OfferID:               "tz-wheel",
		Title:                 "Updated Google Title",
		Brand:                 "Commerce Platform",
		Condition:             "new",
		GoogleProductCategory: "Sporting Goods",
		IdentifierExists:      boolPtrForGoogleMerchantTest(false),
		TargetCountry:         "US",
		ContentLanguage:       "en",
		CurrencyCode:          "USD",
		FeedLabel:             "US",
		PublicationStatus:     "ready",
	})
	if err != nil {
		t.Fatalf("UpdateOffer() error = %v", err)
	}
	if updated.SyncStatus != "ready" {
		t.Fatalf("SyncStatus = %q, want ready", updated.SyncStatus)
	}
	if updated.LastSyncAt == nil {
		t.Fatal("LastSyncAt was cleared, want preserved remote sync marker")
	}
	if !strings.Contains(updated.LastError, "local Google Merchant fields changed") {
		t.Fatalf("LastError = %q, want local change marker", updated.LastError)
	}
}

func TestGoogleMerchantUpdateOfferQueuesReadyOfferRevalidationOnPayloadChange(t *testing.T) {
	_, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	offer := seedGoogleMerchantOffer(t, googleMerchantService, productRecord.ID, variantRecord.ID, "")
	publisher := &recordingMerchantPublisher{}
	googleMerchantService.ConfigureMerchantEventPublisher(publisher)

	_, err := googleMerchantService.UpdateOffer(offer.ID, GoogleMerchantOfferInput{
		ProductID:             productRecord.ID,
		VariantID:             variantRecord.ID,
		OfferID:               "tz-wheel",
		Title:                 "Updated Google Title",
		Brand:                 "Commerce Platform",
		Condition:             "new",
		GoogleProductCategory: "Sporting Goods",
		IdentifierExists:      boolPtrForGoogleMerchantTest(false),
		TargetCountry:         "US",
		ContentLanguage:       "en",
		CurrencyCode:          "USD",
		FeedLabel:             "US",
		PublicationStatus:     "ready",
	})
	if err != nil {
		t.Fatalf("UpdateOffer() error = %v", err)
	}
	if publisher.revalidate != 1 || publisher.revalidateOfferID != offer.ID || publisher.revalidateReason != "merchant_fields_changed" {
		t.Fatalf("revalidate event = count %d offer %d reason %q, want one event for offer %d", publisher.revalidate, publisher.revalidateOfferID, publisher.revalidateReason, offer.ID)
	}
}

func TestGoogleMerchantUpdateOfferQueuesRemoteWithdrawalWhenPaused(t *testing.T) {
	_, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	offer := seedGoogleMerchantOffer(t, googleMerchantService, productRecord.ID, variantRecord.ID, "synced")
	publisher := &recordingMerchantPublisher{}
	googleMerchantService.ConfigureMerchantEventPublisher(publisher)

	updated, err := googleMerchantService.UpdateOffer(offer.ID, googleMerchantOfferInputForTest(productRecord.ID, variantRecord.ID, "paused"))
	if err != nil {
		t.Fatalf("UpdateOffer() error = %v", err)
	}
	if updated.SyncStatus != "withdraw_pending" {
		t.Fatalf("SyncStatus = %q, want withdraw_pending", updated.SyncStatus)
	}
	if updated.LastSyncAt == nil {
		t.Fatal("LastSyncAt was cleared, want preserved remote sync marker")
	}
	if !strings.Contains(updated.LastError, "publication status changed") {
		t.Fatalf("LastError = %q, want publication status marker", updated.LastError)
	}
	if publisher.revalidate != 1 || publisher.revalidateOfferID != offer.ID || publisher.revalidateReason != "merchant_fields_changed" {
		t.Fatalf("revalidate event = count %d offer %d reason %q, want one withdrawal event for offer %d", publisher.revalidate, publisher.revalidateOfferID, publisher.revalidateReason, offer.ID)
	}
}

func TestGoogleMerchantUpdateOfferSkipsRevalidationWhenPayloadUnchanged(t *testing.T) {
	_, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	offer := seedGoogleMerchantOffer(t, googleMerchantService, productRecord.ID, variantRecord.ID, "")
	publisher := &recordingMerchantPublisher{}
	googleMerchantService.ConfigureMerchantEventPublisher(publisher)

	_, err := googleMerchantService.UpdateOffer(offer.ID, googleMerchantOfferInputForTest(productRecord.ID, variantRecord.ID, "ready"))
	if err != nil {
		t.Fatalf("UpdateOffer() error = %v", err)
	}
	if publisher.revalidate != 0 {
		t.Fatalf("revalidate events = %d, want 0 for unchanged payload", publisher.revalidate)
	}
}

func TestGoogleMerchantUpdateOfferSkipsDraftRevalidation(t *testing.T) {
	_, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	identifierExists := false
	offer, err := googleMerchantService.CreateOffer(GoogleMerchantOfferInput{
		ProductID:             productRecord.ID,
		VariantID:             variantRecord.ID,
		OfferID:               "tz-wheel",
		Brand:                 "Commerce Platform",
		Condition:             "new",
		GoogleProductCategory: "Sporting Goods",
		IdentifierExists:      &identifierExists,
		TargetCountry:         "US",
		ContentLanguage:       "en",
		CurrencyCode:          "USD",
		FeedLabel:             "US",
		PublicationStatus:     "draft",
	})
	if err != nil {
		t.Fatalf("CreateOffer() error = %v", err)
	}
	publisher := &recordingMerchantPublisher{}
	googleMerchantService.ConfigureMerchantEventPublisher(publisher)

	_, err = googleMerchantService.UpdateOffer(offer.ID, GoogleMerchantOfferInput{
		ProductID:             productRecord.ID,
		VariantID:             variantRecord.ID,
		OfferID:               "tz-wheel",
		Title:                 "Draft Google Title",
		Brand:                 "Commerce Platform",
		Condition:             "new",
		GoogleProductCategory: "Sporting Goods",
		IdentifierExists:      boolPtrForGoogleMerchantTest(false),
		TargetCountry:         "US",
		ContentLanguage:       "en",
		CurrencyCode:          "USD",
		FeedLabel:             "US",
		PublicationStatus:     "draft",
	})
	if err != nil {
		t.Fatalf("UpdateOffer() error = %v", err)
	}
	if publisher.revalidate != 0 {
		t.Fatalf("revalidate events = %d, want 0 for draft payload change", publisher.revalidate)
	}
}

func TestGoogleMerchantDeleteOfferRequiresRemoteRemovalFirst(t *testing.T) {
	_, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	seedGoogleMerchantOffer(t, googleMerchantService, productRecord.ID, variantRecord.ID, "synced")

	err := googleMerchantService.DeleteOffer(1)
	if !errors.Is(err, ErrGoogleMerchantOfferInvalid) || !strings.Contains(err.Error(), "remove the offer from Google") {
		t.Fatalf("DeleteOffer() error = %v, want remote removal guard", err)
	}
}

func TestGoogleMerchantCreateReadyOfferRequiresCrossCurrencyOverride(t *testing.T) {
	_, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	input := googleMerchantOfferInputForTest(productRecord.ID, variantRecord.ID, "ready")
	input.TargetCountry = "JP"
	input.ContentLanguage = "ja"
	input.CurrencyCode = "JPY"
	input.FeedLabel = "JP"

	_, err := googleMerchantService.CreateOffer(input)
	if !errors.Is(err, ErrGoogleMerchantOfferInvalid) || !strings.Contains(err.Error(), "price_override in JPY") {
		t.Fatalf("CreateOffer() error = %v, want cross-currency price override requirement", err)
	}

	input.PublicationStatus = "draft"
	created, err := googleMerchantService.CreateOffer(input)
	if err != nil {
		t.Fatalf("CreateOffer() draft error = %v", err)
	}
	if created.PublicationStatus != "draft" {
		t.Fatalf("PublicationStatus = %q, want draft", created.PublicationStatus)
	}
}

func TestGoogleMerchantValidationLoadsProductMediaAndCrossCurrencySnapshot(t *testing.T) {
	db, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	if err := db.Create(&product.ProductMedia{
		ProductID: productRecord.ID,
		MediaType: "image",
		URL:       "https://cdn.example.com/carbon-wheelset.jpg",
		IsVisible: true,
	}).Error; err != nil {
		t.Fatalf("create product image: %v", err)
	}

	input := googleMerchantOfferInputForTest(productRecord.ID, variantRecord.ID, "draft")
	input.TargetCountry = "JP"
	input.ContentLanguage = "ja"
	input.CurrencyCode = "JPY"
	input.FeedLabel = "JP"
	offer, err := googleMerchantService.CreateOffer(input)
	if err != nil {
		t.Fatalf("CreateOffer() error = %v", err)
	}

	variantID := variantRecord.ID
	snapshot := product.ProductDisplayPriceSnapshot{
		ScopeKey:         "variant:" + strconv.FormatUint(uint64(variantID), 10),
		ProductID:        productRecord.ID,
		VariantID:        &variantID,
		SourceCurrency:   "USD",
		SourcePriceMinor: variantRecord.PriceMinor,
		DisplayPriceData: currency.DisplayPriceSnapshotsJSON([]currency.DisplayPriceSnapshot{{
			AmountDecimal: "230000",
			Currency:      "JPY",
			QuoteCurrency: "JPY",
			Rate:          153.33333333333334,
			Source:        "direct_rate",
			Converted:     true,
		}}, "USD"),
	}
	if err := db.Create(&snapshot).Error; err != nil {
		t.Fatalf("create display price snapshot: %v", err)
	}

	validatedOffer, err := googleMerchantService.ValidateOffer(offer.ID)
	if err != nil {
		t.Fatalf("ValidateOffer() error = %v", err)
	}
	if len(validatedOffer.Product.Media) != 1 || len(validatedOffer.Variant.DisplayPriceData) == 0 {
		t.Fatalf("offer source data was not hydrated: media=%d display_price_data=%s", len(validatedOffer.Product.Media), validatedOffer.Variant.DisplayPriceData)
	}
	productInput, err := googleMerchantService.buildGoogleMerchantProductInput(validatedOffer, "https://example.com")
	if err != nil {
		t.Fatalf("buildGoogleMerchantProductInput() error = %v", err)
	}
	if productInput.ProductAttributes.ImageLink != "https://cdn.example.com/carbon-wheelset.jpg" {
		t.Fatalf("ImageLink = %q, want the visible product image", productInput.ProductAttributes.ImageLink)
	}
	if productInput.ProductAttributes.Price.AmountMicros != "199180000000" || productInput.ProductAttributes.Price.CurrencyCode != "JPY" {
		t.Fatalf("unexpected snapshot price: %#v", productInput.ProductAttributes.Price)
	}
}

func TestGoogleMerchantValidationRejectsMissingVisibleProductImage(t *testing.T) {
	_, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	offer, err := googleMerchantService.CreateOffer(googleMerchantOfferInputForTest(productRecord.ID, variantRecord.ID, "draft"))
	if err != nil {
		t.Fatalf("CreateOffer() error = %v", err)
	}
	if _, err := googleMerchantService.ValidateOffer(offer.ID); err == nil || !strings.Contains(err.Error(), "visible image") {
		t.Fatalf("ValidateOffer() error = %v, want visible-image validation error", err)
	}
}

func TestGoogleMerchantValidationRejectsMissingCrossCurrencySnapshot(t *testing.T) {
	db, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	if err := db.Create(&product.ProductMedia{
		ProductID: productRecord.ID,
		MediaType: "image",
		URL:       "https://cdn.example.com/carbon-wheelset.jpg",
		IsVisible: true,
	}).Error; err != nil {
		t.Fatalf("create product image: %v", err)
	}
	input := googleMerchantOfferInputForTest(productRecord.ID, variantRecord.ID, "draft")
	input.TargetCountry = "JP"
	input.ContentLanguage = "ja"
	input.CurrencyCode = "JPY"
	input.FeedLabel = "JP"
	offer, err := googleMerchantService.CreateOffer(input)
	if err != nil {
		t.Fatalf("CreateOffer() error = %v", err)
	}
	if _, err := googleMerchantService.ValidateOffer(offer.ID); err == nil || !strings.Contains(err.Error(), "price_override in JPY or a converted display-price snapshot is required") {
		t.Fatalf("ValidateOffer() error = %v, want price override or snapshot requirement", err)
	}
}

func TestGoogleMerchantOfferDefaultsCatalogIdentifiersAndValidatesGS1CheckDigit(t *testing.T) {
	db, googleMerchantService, productRecord, variantRecord := newTestGoogleMerchantService(t)
	productManufacturerIdentifier := "PRODUCT-MPN"
	variantManufacturerIdentifier := "VARIANT-MPN"
	productStandardIdentifier := "4006381333931"
	variantStandardIdentifier := "036000291452"
	merchantProductIdentifier := "INTERNAL-MERCHANT-ID"
	if err := db.Model(&product.Product{}).Where("id = ?", productRecord.ID).Updates(map[string]interface{}{
		"manufacturer_product_identifier": productManufacturerIdentifier,
		"standard_product_identifier":     productStandardIdentifier,
		"merchant_product_identifier":     merchantProductIdentifier,
	}).Error; err != nil {
		t.Fatalf("update product identifiers: %v", err)
	}
	if err := db.Model(&product.ProductVariant{}).Where("id = ?", variantRecord.ID).Updates(map[string]interface{}{
		"manufacturer_product_identifier": variantManufacturerIdentifier,
		"standard_product_identifier":     variantStandardIdentifier,
	}).Error; err != nil {
		t.Fatalf("update SKU manufacturer identifier: %v", err)
	}

	input := googleMerchantOfferInputForTest(productRecord.ID, variantRecord.ID, "draft")
	input.IdentifierExists = boolPtrForGoogleMerchantTest(true)
	offer, err := googleMerchantService.buildOffer(input)
	if err != nil {
		t.Fatalf("buildOffer() error = %v", err)
	}
	if offer.GTIN != variantStandardIdentifier || offer.MPN != variantManufacturerIdentifier {
		t.Fatalf("catalog identifiers were not mapped: GTIN=%q MPN=%q", offer.GTIN, offer.MPN)
	}
	if err := db.Model(&product.ProductVariant{}).Where("id = ?", variantRecord.ID).Updates(map[string]interface{}{
		"manufacturer_product_identifier": "",
		"standard_product_identifier":     "",
	}).Error; err != nil {
		t.Fatalf("clear SKU identifiers: %v", err)
	}
	productIdentifierFallback, err := googleMerchantService.buildOffer(input)
	if err != nil {
		t.Fatalf("buildOffer() with product identifier fallbacks error = %v", err)
	}
	if productIdentifierFallback.GTIN != productStandardIdentifier || productIdentifierFallback.MPN != productManufacturerIdentifier {
		t.Fatalf("unexpected product-level identifier fallbacks: GTIN=%q MPN=%q", productIdentifierFallback.GTIN, productIdentifierFallback.MPN)
	}
	if err := db.Model(&product.Product{}).Where("id = ?", productRecord.ID).Update("standard_product_identifier", "not-a-gtin").Error; err != nil {
		t.Fatalf("set invalid product standard identifier: %v", err)
	}
	invalidCatalogGTINFallback, err := googleMerchantService.buildOffer(input)
	if err != nil {
		t.Fatalf("buildOffer() with invalid catalog GTIN fallback error = %v", err)
	}
	if invalidCatalogGTINFallback.GTIN != "" || invalidCatalogGTINFallback.MPN != productManufacturerIdentifier {
		t.Fatalf("unexpected fallback for invalid product GTIN: GTIN=%q MPN=%q", invalidCatalogGTINFallback.GTIN, invalidCatalogGTINFallback.MPN)
	}

	input.IdentifierExists = boolPtrForGoogleMerchantTest(false)
	withoutIdentifiers, err := googleMerchantService.buildOffer(input)
	if err != nil {
		t.Fatalf("buildOffer() without identifiers error = %v", err)
	}
	if withoutIdentifiers.GTIN != "" || withoutIdentifiers.MPN != "" {
		t.Fatalf("catalog identifiers must be suppressed when identifier_exists is false: %#v", withoutIdentifiers)
	}

	input.IdentifierExists = boolPtrForGoogleMerchantTest(true)
	input.GTIN = "4006381333932"
	if _, err := googleMerchantService.buildOffer(input); !errors.Is(err, ErrGoogleMerchantOfferInvalid) || !strings.Contains(err.Error(), "check digit") {
		t.Fatalf("buildOffer() error = %v, want GS1 check-digit validation", err)
	}
}

func newTestGoogleMerchantService(t *testing.T) (*gorm.DB, *GoogleMerchantService, product.Product, product.ProductVariant) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db handle: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	if err := db.AutoMigrate(
		&product.ProductSpecificationTemplate{},
		&product.SpecDefinition{},
		&product.Product{},
		&product.ProductMedia{},
		&product.ProductSpecValue{},
		&product.ProductVariant{},
		&product.ProductDisplayPriceSnapshot{},
		&product.ProductShippingTemplateBinding{},
		&merchant.GoogleMerchantConnection{},
		&merchant.GoogleMerchantOffer{},
	); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	productRecord := product.Product{
		SKU:         "TZ-WHEEL",
		Name:        "Carbon Wheelset",
		Slug:        "carbon-wheelset",
		Description: "Fast carbon wheelset.",
		PriceMinor:  129900,
		Stock:       5,
		Status:      "active",
		Locale:      "en",
	}
	if err := db.Create(&productRecord).Error; err != nil {
		t.Fatalf("create product: %v", err)
	}
	variantRecord := product.ProductVariant{
		ProductID:  productRecord.ID,
		SKU:        "TZ-WHEEL-700C",
		PriceMinor: 129900,
		Stock:      5,
		IsActive:   true,
	}
	if err := db.Create(&variantRecord).Error; err != nil {
		t.Fatalf("create variant: %v", err)
	}

	service := NewGoogleMerchantService(
		repository.NewGoogleMerchantRepository(db),
		repository.NewProductRepository(db),
		configlessGoogleMerchantForTest(),
		"https://example.com",
	)
	return db, service, productRecord, variantRecord
}

func seedGoogleMerchantOffer(t *testing.T, service *GoogleMerchantService, productID, variantID uint, syncStatus string) *merchant.GoogleMerchantOffer {
	t.Helper()

	offer, err := service.CreateOffer(googleMerchantOfferInputForTest(productID, variantID, "ready"))
	if err != nil {
		t.Fatalf("create offer: %v", err)
	}
	if syncStatus == "" {
		return offer
	}
	now := time.Now().UTC()
	offer.SyncStatus = syncStatus
	offer.LastSyncAt = &now
	offer.LastError = ""
	if err := service.offers.UpdateOffer(offer); err != nil {
		t.Fatalf("mark synced offer: %v", err)
	}
	return offer
}

func googleMerchantOfferInputForTest(productID, variantID uint, status string) GoogleMerchantOfferInput {
	identifierExists := false
	return GoogleMerchantOfferInput{
		ProductID:             productID,
		VariantID:             variantID,
		OfferID:               "tz-wheel",
		Brand:                 "Commerce Platform",
		Condition:             "new",
		GoogleProductCategory: "Sporting Goods",
		IdentifierExists:      &identifierExists,
		TargetCountry:         "US",
		ContentLanguage:       "en",
		CurrencyCode:          "USD",
		FeedLabel:             "US",
		PublicationStatus:     status,
	}
}

func boolPtrForGoogleMerchantTest(value bool) *bool {
	return &value
}

func configlessGoogleMerchantForTest() config.GoogleMerchantConfig {
	return config.GoogleMerchantConfig{}
}
