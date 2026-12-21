package service

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/domain/shipping"
	"commerce-platform/internal/domain/taxrate"
	"commerce-platform/internal/pkg/checkoutaddress"
	"commerce-platform/internal/repository"
)

func TestCheckoutDestinationsIntersectEveryProductTemplateWithEnabledTaxRegions(t *testing.T) {
	db, _ := newTestSettingService(t)
	require.NoError(t, db.AutoMigrate(&product.Product{}, &shipping.ShippingTemplate{}, &taxrate.TaxRate{}))
	bothCountries := shipping.ShippingTemplate{Name: "Both", Type: "quantity", CountryCodes: `["US","CA"]`, Enabled: true}
	canadaOnly := shipping.ShippingTemplate{Name: "Canada", Type: "quantity", CountryCodes: `["CA"]`, Enabled: true}
	require.NoError(t, db.Create(&bothCountries).Error)
	require.NoError(t, db.Create(&canadaOnly).Error)
	wheel := product.Product{Name: "Wheel", Slug: "wheel", SKU: "WHEEL", ShippingTemplateID: &bothCountries.ID}
	tire := product.Product{Name: "Tire", Slug: "tire", SKU: "TIRE", ShippingTemplateID: &canadaOnly.ID}
	require.NoError(t, db.Create(&wheel).Error)
	require.NoError(t, db.Create(&tire).Error)
	taxes := repository.NewTaxRateRepository(db)
	for _, rule := range []taxrate.TaxRate{
		{Name: "Country", Country: "US", RateDecimal: "0", Enabled: true},
		{Name: "Local", Country: "CA", State: "ON", PostalCode: "K1A 0B1", RateDecimal: "0", Enabled: true},
		{Name: "Disabled", Country: "CA", State: "BC", RateDecimal: "5", Enabled: false},
		{Name: "Outside both templates", Country: "JP", RateDecimal: "10", Enabled: true},
	} {
		require.NoError(t, taxes.CreateTaxRate(&rule))
	}
	checkout := NewCheckoutService(nil, nil, NewTaxRateService(taxes), nil, NewShippingService(repository.NewShippingRepository(db)))
	items := []product.CartItem{{ProductID: wheel.ID}, {ProductID: wheel.ID}}
	coverage, err := checkout.ListCartCheckoutDestinationCoverage(t.Context(), items, 0)
	require.NoError(t, err)
	require.Equal(t, []CheckoutDestinationCoverage{{"CA", false, []string{"ON"}}, {"US", true, []string{}}}, coverage)
	coverage, err = checkout.ListCartCheckoutDestinationCoverage(t.Context(), items, tire.ID)
	require.NoError(t, err)
	require.Equal(t, []CheckoutDestinationCoverage{{"CA", false, []string{"ON"}}}, coverage)
	require.NoError(t, db.Model(&canadaOnly).Update("enabled", false).Error)
	coverage, err = checkout.ListCartCheckoutDestinationCoverage(t.Context(), items, tire.ID)
	require.NoError(t, err)
	require.Empty(t, coverage)
}

func TestCheckoutTaxUsesUniquePostalLocalityAndKeepsPostalRulesPrivate(t *testing.T) {
	db, _ := newTestSettingService(t)
	require.NoError(t, db.AutoMigrate(&taxrate.TaxRate{}))
	taxes := repository.NewTaxRateRepository(db)
	rate := taxrate.TaxRate{Name: "Alameda ZIP 94536", Country: "US", State: "CA", City: "Alameda", PostalCode: "94536", RateDecimal: "9", Enabled: true}
	require.NoError(t, taxes.CreateTaxRate(&rate))
	require.NoError(t, taxes.CreateTaxRate(&taxrate.TaxRate{Name: "California", Country: "US", State: "CA", RateDecimal: "6", Enabled: true}))
	matched, err := taxes.FindTaxRateByLocationWithCity("US", "CA", "Fremont", "94536")
	require.NoError(t, err)
	require.Equal(t, rate.ID, matched.ID)
	service := NewTaxRateService(taxes)
	public, err := service.ListPublicTaxRates()
	require.NoError(t, err)
	require.Len(t, public, 1)
	require.Equal(t, "California", public[0].Name)
	_, err = service.GetPublicTaxRate(rate.ID)
	require.ErrorIs(t, err, taxrate.ErrTaxRateNotFound)
	names, err := checkoutaddress.CheckoutCitySuggestions("JP", "13", "Adachi")
	require.NoError(t, err)
	require.Contains(t, names, "Adachi Ku")
	names, err = checkoutaddress.CheckoutCitySuggestions("US", "CA", "Alameda")
	require.NoError(t, err)
	require.Empty(t, names)
}

func TestCheckoutDestinationRequestRetriesDeliveryToSiteContactAndDeduplicatesSubmission(t *testing.T) {
	db, settings := newTestSettingService(t)
	require.NoError(t, db.AutoMigrate(&outbox.Event{}))
	require.NoError(t, settings.BatchSet([]setting.Setting{{Key: "contact_email", Value: "support@example.test", Type: "string", Locale: "en", Group: "site", IsPublic: true}}))
	repo := repository.NewOutboxRepository(db)
	input := CheckoutShippingDestinationRequest{Country: "CA", City: "Toronto", ReplyEmail: "buyer@example.test", RequestID: "40c3331d-2f9f-45ea-9f4d-716e87523506"}
	for range 2 {
		require.NoError(t, QueueCheckoutShippingDestinationRequest(t.Context(), repo, 42, input, []product.CartItem{{ProductID: 17, Quantity: 2}}))
	}
	sender := &recordingGlobalPartnershipInquiryEmailSender{err: errors.New("temporary mail error")}
	worker := NewOutboxService(repo)
	worker.RegisterHandler(CheckoutShippingDestinationEmailRequested, NewCheckoutShippingDestinationEmailDeliveryHandler(settings, sender))
	first, err := worker.ProcessPending(t.Context(), time.Now().UTC().Add(time.Second), 10)
	require.NoError(t, err)
	require.Equal(t, 1, first.Failed)
	event, err := repo.FindEventByKey("checkout.destination:42:" + input.RequestID)
	require.NoError(t, err)
	sender.err = nil
	second, err := worker.ProcessPending(t.Context(), event.AvailableAt.Add(time.Second), 10)
	require.NoError(t, err)
	require.Equal(t, 1, second.Processed)
	require.Equal(t, []string{"support@example.test"}, sender.recipients)
	require.Contains(t, sender.body, input.ReplyEmail)
	require.Contains(t, sender.body, input.City)
	require.Contains(t, sender.body, "Product 17 × 2")
}
