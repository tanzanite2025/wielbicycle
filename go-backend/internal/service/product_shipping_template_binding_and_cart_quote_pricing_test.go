package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	productdomain "commerce-platform/internal/domain/product"
	shippingdomain "commerce-platform/internal/domain/shipping"
	"commerce-platform/internal/repository"
)

func createIndependentCustomerShippingTemplateForTest(t *testing.T, db *gorm.DB, name string, fee int64, countries string) shippingdomain.ShippingTemplate {
	t.Helper()
	carrier := seedQuoteCarrier(t, db, name+" carrier", name)
	route := shippingdomain.CarrierService{CarrierID: carrier.ID, ServiceCode: name, ServiceName: name, Countries: countries, Currency: "CNY", BillingMode: "volumetric_weight", FirstWeightGrams: 9999, AdditionalWeightGrams: 9999, MinChargeWeightGrams: 99999, VolumetricDivisor: 1, FuelSurchargePercentDecimal: "95", RemoteSurchargeMinor: 99999, Enabled: true}
	require.NoError(t, db.Create(&route).Error)
	repo := repository.NewShippingRepository(db)
	template := shippingdomain.ShippingTemplate{Name: name, Type: "quantity", Currency: "USD", Enabled: true, CountryCodes: countries, CustomerBillingMode: "actual_weight", DefaultFeeMinor: fee}
	require.NoError(t, repo.CreateTemplateWithRules(&template, nil))
	return template
}

func TestCustomerShippingPriceNeverReadsCarrierInternalCosts(t *testing.T) {
	db, shippingService := newTestShippingQuoteService(t)
	template := createIndependentCustomerShippingTemplateForTest(t, db, "independent", 1200, `["US"]`)
	item, variant := seedQuoteProduct(t, db, 50, 800, template.ID)
	input := ShippingQuoteInput{Country: "US", Currency: "USD", Items: []ShippingQuoteItemInput{{ProductID: item.ID, VariantID: &variant.ID, Quantity: 1}}}
	first, err := shippingService.QuoteCart(input)
	require.NoError(t, err)
	assert.Equal(t, int64(1200), first.ShippingFeeMinor)
	assert.Equal(t, "actual_weight", first.SelectedPlan.Legs[0].BillingMode)
	require.NoError(t, db.Model(&shippingdomain.CarrierService{}).Where("service_code = ?", "independent").Updates(map[string]interface{}{"remote_surcharge_minor": 555555, "fuel_surcharge_percent_decimal": "99", "min_charge_weight_grams": 55555}).Error)
	second, err := shippingService.QuoteCart(input)
	require.NoError(t, err)
	assert.Equal(t, first.ShippingFeeMinor, second.ShippingFeeMinor)
	assert.Equal(t, first.SelectedPlan.Legs[0].BillableWeightGrams, second.SelectedPlan.Legs[0].BillableWeightGrams)
}

func TestAllVariantsUseTheirProductsSingleBillingTemplate(t *testing.T) {
	db, shippingService := newTestShippingQuoteService(t)
	template := createIndependentCustomerShippingTemplateForTest(t, db, "standard", 1000, `["US"]`)
	item, firstVariant := seedQuoteProduct(t, db, 50, 800, template.ID)
	secondVariant := productdomain.ProductVariant{ProductID: item.ID, SKU: "SECOND-SKU", Currency: "USD", PriceMinor: 500, Weight: 100, Stock: 10, IsActive: true}
	require.NoError(t, db.Create(&secondVariant).Error)
	input := ShippingQuoteInput{Country: "US", Currency: "USD", Items: []ShippingQuoteItemInput{
		{ProductID: item.ID, VariantID: &firstVariant.ID, Quantity: 2},
		{ProductID: item.ID, VariantID: &secondVariant.ID, Quantity: 1},
	}}
	quote, err := shippingService.QuoteCart(input)
	require.NoError(t, err)
	require.Len(t, quote.Plans, 1)
	leg := requireSelectedQuoteLeg(t, quote)
	assert.Equal(t, []int{0, 1}, leg.ItemIndexes)
	assert.Equal(t, 1700, leg.ActualWeightGrams)
	assert.Equal(t, template.ID, leg.TemplateID)
	assert.Equal(t, int64(1000), quote.ShippingFeeMinor)
	require.NoError(t, db.Model(&item).Update("shipping_template_id", nil).Error)
	_, err = shippingService.QuoteCart(input)
	require.ErrorContains(t, err, "shipping template is missing for product ID")
}

func TestMixedCartUsesEachProductsTemplateExactlyOnce(t *testing.T) {
	db, shippingService := newTestShippingQuoteService(t)
	firstTemplate := createIndependentCustomerShippingTemplateForTest(t, db, "first", 1000, `["US"]`)
	secondTemplate := createIndependentCustomerShippingTemplateForTest(t, db, "second", 2200, `["US"]`)
	first, firstVariant := seedQuoteProduct(t, db, 50, 800, firstTemplate.ID)
	second, secondVariant := seedQuoteProduct(t, db, 10, 200, secondTemplate.ID)
	input := ShippingQuoteInput{Country: "US", Currency: "USD", Items: []ShippingQuoteItemInput{
		{ProductID: first.ID, VariantID: &firstVariant.ID, Quantity: 1},
		{ProductID: second.ID, VariantID: &secondVariant.ID, Quantity: 1},
	}}
	quote, err := shippingService.QuoteCart(input)
	require.NoError(t, err)
	require.Len(t, quote.Plans, 1)
	require.Len(t, quote.SelectedPlan.Legs, 2)
	assert.Equal(t, int64(3200), quote.ShippingFeeMinor)
	require.NoError(t, db.Model(&secondTemplate).Update("enabled", false).Error)
	_, err = shippingService.QuoteCart(input)
	require.ErrorIs(t, err, ErrShippingQuotePlanUnavailable)
}

func TestProductShippingTemplateDeterminesAvailableCountries(t *testing.T) {
	db, shippingService := newTestShippingQuoteService(t)
	allowed := createIndependentCustomerShippingTemplateForTest(t, db, "allowed", 1000, `["US"]`)
	item, variant := seedQuoteProduct(t, db, 50, 800, allowed.ID)
	input := ShippingQuoteInput{Country: "US", Currency: "USD", Items: []ShippingQuoteItemInput{{ProductID: item.ID, VariantID: &variant.ID, Quantity: 1}}}
	quote, err := shippingService.QuoteCart(input)
	require.NoError(t, err)
	require.Len(t, quote.Plans, 1)
	assert.Equal(t, int64(1000), quote.ShippingFeeMinor)
	input.Country = "DE"
	_, err = shippingService.QuoteCart(input)
	assert.ErrorIs(t, err, ErrCountryNotSupported)
}

func TestProductShippingTemplateReportsPricingConfigurationFailures(t *testing.T) {
	for _, failure := range []string{"exchange_rate", "currency", "weight_scale", "billing_mode"} {
		t.Run(failure, func(t *testing.T) {
			db, shippingService := newTestShippingQuoteService(t)
			broken := createIndependentCustomerShippingTemplateForTest(t, db, "broken", 2200, `["US"]`)
			switch failure {
			case "exchange_rate":
				require.NoError(t, db.Exec("UPDATE shipping_templates SET currency = 'EUR' WHERE id = ?", broken.ID).Error)
			case "currency":
				require.NoError(t, db.Exec("UPDATE shipping_templates SET currency = 'INVALID' WHERE id = ?", broken.ID).Error)
			case "weight_scale":
				require.NoError(t, db.Model(&shippingdomain.ShippingTemplate{}).Where("id = ?", broken.ID).Update("type", "weight").Error)
				require.NoError(t, db.Create(&shippingdomain.ShippingRule{TemplateID: broken.ID, Region: "US", Currency: "USD", FeeMinor: 2200, AdditionalMinor: 500}).Error)
			case "billing_mode":
				require.NoError(t, db.Exec("UPDATE shipping_templates SET customer_billing_mode = 'INVALID' WHERE id = ?", broken.ID).Error)
			}
			item, variant := seedQuoteProduct(t, db, 50, 800, broken.ID)
			quote, err := shippingService.QuoteCart(ShippingQuoteInput{Country: "US", Currency: "USD", Items: []ShippingQuoteItemInput{{ProductID: item.ID, VariantID: &variant.ID, Quantity: 1}}})
			require.Error(t, err)
			assert.Nil(t, quote)
			if failure == "exchange_rate" {
				assert.ErrorIs(t, err, ErrShippingRateUnavailable)
			}
		})
	}
}

func TestInvalidProductShippingTemplateUpdatePreservesExistingSelection(t *testing.T) {
	db, _ := newTestShippingQuoteService(t)
	first := createIndependentCustomerShippingTemplateForTest(t, db, "existing", 1000, `["US"]`)
	item, _ := seedQuoteProduct(t, db, 50, 800, first.ID)
	invalidID := uint(999999)
	item.ShippingTemplateID = &invalidID
	item.ShippingTemplateBindingChanged = true
	repo := repository.NewProductRepository(db)
	require.ErrorIs(t, repo.Update(&item), productdomain.ErrInvalidShippingTemplateID)
	current, err := repo.FindByID(item.ID)
	require.NoError(t, err)
	require.Equal(t, &first.ID, current.ShippingTemplateID)
}

func TestDeletingCustomerShippingTemplateRequiresRemovingProductBindings(t *testing.T) {
	db, shippingService := newTestShippingQuoteService(t)
	template := createIndependentCustomerShippingTemplateForTest(t, db, "referenced", 1000, `["US"]`)
	item, _ := seedQuoteProduct(t, db, 50, 800, template.ID)
	require.ErrorContains(t, shippingService.DeleteTemplate(template.ID), "referenced by products")
	require.NoError(t, db.Model(&item).Update("shipping_template_id", nil).Error)
	require.NoError(t, shippingService.DeleteTemplate(template.ID))
}

func TestRemovingVariantsPreservesProductShippingTemplateUntilProductDeletion(t *testing.T) {
	db, shippingService := newTestShippingQuoteService(t)
	template := createIndependentCustomerShippingTemplateForTest(t, db, "shared", 1000, `["US"]`)
	item, _ := seedQuoteProduct(t, db, 50, 800, template.ID)
	repo := repository.NewProductRepository(db)
	require.NoError(t, repo.UpdateWithSpecValuesAndVariants(&item, nil, false, nil, true))
	require.ErrorContains(t, shippingService.DeleteTemplate(template.ID), "referenced by products")
	require.NoError(t, repo.Delete(item.ID))
	require.NoError(t, shippingService.DeleteTemplate(template.ID))
}

func TestRebindingProductRequiresNewCheckoutQuote(t *testing.T) {
	db, shippingService := newTestShippingQuoteService(t)
	first := createIndependentCustomerShippingTemplateForTest(t, db, "first", 1000, `["US"]`)
	second := createIndependentCustomerShippingTemplateForTest(t, db, "second", 2200, `["US"]`)
	item, variant := seedQuoteProduct(t, db, 50, 800, first.ID)
	input := ShippingQuoteInput{Country: "US", Currency: "USD", Items: []ShippingQuoteItemInput{{ProductID: item.ID, VariantID: &variant.ID, Quantity: 1}}}
	firstQuote, err := shippingService.QuoteCart(input)
	require.NoError(t, err)
	require.NoError(t, db.Model(&item).Update("shipping_template_id", second.ID).Error)
	secondQuote, err := shippingService.QuoteCart(input)
	require.NoError(t, err)
	assert.Equal(t, int64(2200), secondQuote.ShippingFeeMinor)
	input.ShippingQuoteID = firstQuote.ID
	input.SelectedQuotePlanID = firstQuote.SelectedPlan.ID
	_, err = shippingService.QuoteCart(input)
	require.Error(t, err)
}

func TestAdminProductCreateNewSKUUpdateAndTranslationCopyPreserveShippingSelections(t *testing.T) {
	db, productService := newTestProductService(t)
	require.NoError(t, db.AutoMigrate(&shippingdomain.ShippingTemplate{}))

	first := shippingdomain.ShippingTemplate{Name: "product selection", Type: "quantity", Currency: "USD", Enabled: true}
	second := shippingdomain.ShippingTemplate{Name: "Replacement product template", Type: "quantity", Currency: "USD", Enabled: true}
	require.NoError(t, db.Create(&first).Error)
	require.NoError(t, db.Create(&second).Error)
	created, err := productService.CreateAdminProduct(ProductCreateInput{
		MerchantProductIdentifier:     "TEST-MERCHANT-PRODUCT",
		ManufacturerProductIdentifier: "TEST-MANUFACTURER-PRODUCT",

		Name: "shipping selections", Slug: "shipping-selections", Status: "active", Locale: "en",

		ShippingTemplateID: &first.ID,
		Variants:           []ProductVariantInput{{SKU: "SHIPPING-SELECTIONS-DEFAULT", PriceMinor: 5000, Stock: 10, IsDefault: true, IsActive: boolPtr(true)}},
	})
	require.NoError(t, err)
	require.Len(t, created.Variants, 1)
	updated, err := productService.UpdateAdminProduct(created.ID, ProductUpdateInput{
		UpdateVariants: true, UpdateShippingTemplateID: true, ShippingTemplateID: &second.ID,
		Variants: []ProductVariantInput{
			{ID: &created.Variants[0].ID, SKU: created.Variants[0].SKU, PriceMinor: 5000, Stock: 10, IsDefault: true, IsActive: boolPtr(true)},
			{SKU: "SHIPPING-SELECTIONS-NEW", PriceMinor: 6000, Stock: 10, IsActive: boolPtr(true)},
		},
	})
	require.NoError(t, err)
	require.Len(t, updated.Variants, 2)
	require.Equal(t, &second.ID, updated.ShippingTemplateID)
	translated, _, err := productService.CopyAdminProductTranslation(created.ID, "fr")
	require.NoError(t, err)
	require.Equal(t, &second.ID, translated.ShippingTemplateID)
}

func TestSavingWeightRulesRequiresCustomerWeightStepsAtEveryWriteEntry(t *testing.T) {
	db, shippingService := newTestShippingQuoteService(t)
	template := createIndependentCustomerShippingTemplateForTest(t, db, "rule-validation", 1000, `["US"]`)
	template.Type = "weight"
	require.NoError(t, shippingService.UpdateTemplate(&template))
	rule := shippingdomain.ShippingRule{Region: "US", Currency: "USD", FeeMinor: 1000, AdditionalMinor: 100}
	require.ErrorIs(t, shippingService.CreateTemplateRule(template.ID, &rule), ErrShippingRateConfigurationInvalid)
	rule.AdditionalMinor = 0
	require.NoError(t, shippingService.CreateTemplateRule(template.ID, &rule))
	rule.AdditionalMinor = 100
	require.ErrorIs(t, shippingService.UpdateTemplateRule(template.ID, &rule), ErrShippingRateConfigurationInvalid)
	template.Rules = []shippingdomain.ShippingRule{rule}
	require.ErrorIs(t, shippingService.UpdateTemplate(&template), ErrShippingRateConfigurationInvalid)
	template.CustomerFirstWeightGrams = 500
	template.CustomerAdditionalWeightGrams = 100
	require.NoError(t, shippingService.UpdateTemplate(&template))
	require.NoError(t, shippingService.CreateTemplateRule(template.ID, &shippingdomain.ShippingRule{Region: "CA", Currency: "USD", FeeMinor: 1000, AdditionalMinor: 100}))
}
