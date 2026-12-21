package service

import (
	"context"
	"testing"

	domainmoney "commerce-platform/internal/domain/money"
	"commerce-platform/internal/domain/order"
	productdomain "commerce-platform/internal/domain/product"
	"commerce-platform/internal/pkg/attribution"
	"commerce-platform/internal/repository"

	"github.com/stretchr/testify/require"
)

func TestDestinationTaxRulesMatchCheckoutAddressesAfterAdminCreatesAndUpdatesThem(t *testing.T) {
	database := newTaxRateServiceTestDatabase(t)
	repo := repository.NewTaxRateRepository(database)
	taxes := NewTaxRateService(repo)
	for _, rule := range []TaxRateRuleInput{
		{Country: "US", State: "CA", RateDecimal: "7.25"},
		{Country: "US", State: "CA", PostalCode: "90210", RateDecimal: "9.5"},
		{Country: "US", State: "CA", PostalCode: "90210-1000", RateDecimal: "8"},
		{Country: "CA", State: "ON", PostalCode: "K1A 0B1", RateDecimal: "5"},
		{Country: "JP", State: "13", City: "Adachi Ku", PostalCode: "120-0001", RateDecimal: "8"},
		{Country: "SE", PostalCode: "74950", RateDecimal: "6"},
		{Country: "CZ", PostalCode: "100 00", RateDecimal: "3"},
		{Country: "GR", PostalCode: "104 31", RateDecimal: "6"},
		{Country: "BR", PostalCode: "01310100", RateDecimal: "5"},
		{Country: "GB", State: "ENG", PostalCode: "LU1", RateDecimal: "8"},
		{Country: "GB", State: "ENG", PostalCode: "LU1 1AA", RateDecimal: "6"},
		{Country: "GB", State: "ENG", City: "Luton", PostalCode: "LU1 1AA", RateDecimal: "5"},
		{Country: "NL", State: "ZE", PostalCode: "4431", RateDecimal: "9"},
		{Country: "NL", State: "ZE", PostalCode: "4431 ab", RateDecimal: "0"},
		{Country: "ES", State: "CT", RateDecimal: "11"},
		{Country: "ES", State: "B", RateDecimal: "10"},
		{Country: "JP", State: "13", RateDecimal: "4"},
		{Country: "JP", State: "28", RateDecimal: "3"},
		{Country: "FR", City: "Paris", RateDecimal: "12"},
	} {
		rule.Name = rule.Country + " tax"
		rule.Enabled = true
		_, err := taxes.CreateTaxRateRule(rule)
		require.NoError(t, err)
	}
	for _, example := range []struct{ country, state, city, postalCode, rate string }{
		{"US", "CA", "Beverly Hills", "90210", "9.5"},
		{"US", "CA", "Beverly Hills", "90210-1000", "8"},
		{"US", "CA", "Beverly Hills", "90210-1001", "9.5"},
		{"CA", "ON", "Ottawa", "k1a0b1", "5"},
		{"CA", "ON", "Ottawa", "K1A 0B2", ""},
		{"JP", "13", "Tokyo", "1200001", "8"},
		{"SE", "C", "Town", "749 50", "6"},
		{"CZ", "", "Prague", "10000", "3"},
		{"GR", "", "Athens", "10431", "6"},
		{"BR", "SP", "São Paulo", "01310-100", "5"},
		{"US", "CA", "Beverly Hills", "90211", "7.25"},
		{"GB", "LUT", "Luton", "lu11aa", "5"},
		{"GB", "LUT", "Other", "LU1 1AA", "6"},
		{"GB", "LUT", "Luton", "LU1 1BB", "8"},
		{"GB", "LUT", "Luton", "LU10 1BB", ""},
		{"GB", "GLG", "Glasgow", "LU1 1BB", ""},
		{"NL", "ZE", "Borsele", "4431AB", "0"},
		{"NL", "ZE", "Borsele", "4431 CD", "9"},
		{"NL", "ZE", "Borsele", "4432 CD", ""},
		{"ES", "B", "Barcelona", "08001", "10"},
		{"ES", "GI", "Girona", "17001", "11"},
		{"JP", "13", "Tokyo", "100-0001", "4"},
		{"JP", "28", "Kobe", "650-0001", "3"},
		{"FR", "IDF", "PARIS", "75001", "12"},
		{"FR", "ARA", "Lyon", "69001", ""},
	} {
		t.Run(example.country+"/"+example.state+"/"+example.city+"/"+example.postalCode, func(t *testing.T) {
			rate, _, err := taxes.CalculateTaxMoneyInTransactionForLocation(repo.WithTx(database), domainmoney.MustNew(10000, "USD"), example.country, example.state, example.city, example.postalCode)
			if example.rate == "" {
				require.ErrorIs(t, err, ErrTaxRateUnavailable)
				return
			}
			require.NoError(t, err)
			require.Equal(t, example.rate, rate)
		})
	}

	cityRule := TaxRateRuleInput{Name: "Local", Country: "US", State: "CA", City: "Oakland", Enabled: true, RateDecimal: "6"}
	created, err := taxes.CreateTaxRateRule(cityRule)
	require.NoError(t, err)
	cityRule.City = "Berkeley"
	_, err = taxes.UpdateTaxRateRule(created.ID, cityRule)
	require.NoError(t, err)
	for city, expected := range map[string]string{"Berkeley": "6", "Oakland": "7.25"} {
		rate, _, err := taxes.CalculateTaxMoneyForLocation(domainmoney.MustNew(10000, "USD"), "US", "CA", city)
		require.NoError(t, err)
		require.Equal(t, expected, rate)
	}
}

func TestCheckoutPersistsTheMatchedPostalTaxInTheOrderAndItsPaymentAmount(t *testing.T) {
	database, orders := newTestOrderService(t)
	product := seedProduct(t, database, 100, 5)
	taxes := NewTaxRateService(repository.NewTaxRateRepository(database))
	for _, rule := range []TaxRateRuleInput{
		{Name: "California", Country: "US", State: "CA", RateDecimal: "7.25", Enabled: true},
		{Name: "Beverly Hills ZIP", Country: "US", State: "CA", PostalCode: "90210", RateDecimal: "9.5", Enabled: true},
	} {
		_, err := taxes.CreateTaxRateRule(rule)
		require.NoError(t, err)
	}
	address := testAddress()
	address.City = "Beverly Hills"
	address.PostalCode = "90210"
	items := []productdomain.CartItem{{ProductID: product.ID, Quantity: 1}}
	quote, err := orders.checkout.Quote(CheckoutQuoteInput{UserID: 42, Items: items, ShippingAddress: address})
	require.NoError(t, err)
	require.Equal(t, int64(950), quote.TaxMinor)
	saved, err := orders.CreateOrderWithAttributionAndOptions(context.Background(), 42, items, address, address, "card", "standard", "", attribution.Context{}, OrderCreationOptions{
		ShippingQuoteID: quote.ShippingQuote.ID, SelectedQuotePlanID: quote.ShippingQuote.SelectedPlan.ID, ExpectedTotalMinor: &quote.TotalMinor,
	})
	require.NoError(t, err)
	var stored order.Order
	require.NoError(t, database.First(&stored, saved.ID).Error)
	require.Equal(t, quote.TaxMinor, stored.TaxAmountMinor)
	require.Equal(t, quote.TotalMinor, stored.TotalAmountMinor)
	require.Equal(t, quote.PaymentAmountMinor, stored.PaymentAmountMinor)
}
