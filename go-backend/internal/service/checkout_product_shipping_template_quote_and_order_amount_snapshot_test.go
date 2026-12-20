package service

import (
	"encoding/json"
	"testing"
	"time"

	"commerce-platform/internal/domain/order"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/domain/shipping"
	attributionpkg "commerce-platform/internal/pkg/attribution"
	"commerce-platform/internal/repository"

	"github.com/stretchr/testify/require"
)

func TestCheckoutMixedCartChargesEachTemplateOnceAndPersistsTheLockedOrderAmounts(t *testing.T) {
	db, orders := newTestOrderService(t)
	wheels := seedProductWithSKU(t, db, 100, 10, "WHEEL-A")
	spokes := seedProductWithSKU(t, db, 10, 10, "SPOKES")
	otherWheel := product.ProductVariant{ProductID: wheels.ID, SKU: "WHEEL-B", PriceMinor: 6000, Currency: "USD", Weight: 300, Stock: 10, IsActive: true}
	require.NoError(t, db.Create(&otherWheel).Error)
	require.NoError(t, db.Model(&wheels.Variants[0]).Update("weight_grams", 800).Error)
	// 800 g + 2 x 300 g -> 1,500 billable grams: 501 + 2 x 201 minor units.
	wheelTemplate := shipping.ShippingTemplate{Name: "Wheel shipping", Type: "weight", Currency: "USD", CountryCodes: `["US"]`, Enabled: true,
		CustomerFirstWeightGrams: 500, CustomerAdditionalWeightGrams: 500,
		Rules: []shipping.ShippingRule{{Region: "US", Currency: "USD", MaxValue: 2, FeeMinor: 501, AdditionalMinor: 201}}}
	accessoryTemplate := shipping.ShippingTemplate{Name: "Small parcel", Type: "quantity", Currency: "USD", CountryCodes: `["US"]`, Enabled: true, DefaultFeeMinor: 250}
	require.NoError(t, db.Create(&wheelTemplate).Error)
	require.NoError(t, db.Create(&accessoryTemplate).Error)
	require.NoError(t, db.Model(&wheels).Update("shipping_template_id", wheelTemplate.ID).Error)
	require.NoError(t, db.Model(&spokes).Update("shipping_template_id", accessoryTemplate.ID).Error)
	cartItems := []product.CartItem{
		{ProductID: wheels.ID, VariantID: &wheels.Variants[0].ID, Quantity: 1},
		{ProductID: spokes.ID, VariantID: &spokes.Variants[0].ID, Quantity: 1},
		{ProductID: wheels.ID, VariantID: &otherWheel.ID, Quantity: 2},
	}
	input := CheckoutQuoteInput{UserID: 42, Items: cartItems, ShippingAddress: testAddress()}
	publicRequest := ShippingQuoteInput{Country: "US", PostalCode: testAddress().PostalCode, Currency: "USD"}
	for _, item := range cartItems {
		publicRequest.Items = append(publicRequest.Items, ShippingQuoteItemInput{ProductID: item.ProductID, VariantID: item.VariantID, Quantity: item.Quantity,
			ShippingTemplateID: 99999, WeightGrams: 1, UnitPriceMinor: 1})
	}
	publicQuote, err := orders.shipping.QuoteCart(publicRequest)
	require.NoError(t, err)
	require.EqualValues(t, 1153, publicQuote.ShippingFeeMinor)
	lockedInput := input
	lockedInput.ShippingQuoteID = publicQuote.ID
	lockedInput.SelectedQuotePlanID = publicQuote.SelectedPlan.ID
	preview, err := orders.checkout.Quote(lockedInput)
	require.NoError(t, err)
	require.Equal(t, publicQuote.ID, preview.ShippingQuote.ID)
	require.Len(t, preview.ShippingQuote.Plans, 1)
	plan := preview.ShippingQuote.SelectedPlan
	require.Len(t, plan.Legs, 2)
	require.Equal(t, []int{0, 2}, plan.Legs[0].ItemIndexes)
	require.Equal(t, wheelTemplate.ID, plan.Legs[0].TemplateID)
	require.Equal(t, 1400, plan.Legs[0].ActualWeightGrams)
	require.Equal(t, 1500, plan.Legs[0].BillableWeightGrams)
	require.EqualValues(t, 903, plan.Legs[0].ShippingFeeMinor)
	require.Equal(t, []int{1}, plan.Legs[1].ItemIndexes)
	require.EqualValues(t, 250, plan.Legs[1].ShippingFeeMinor)
	lines := preview.ShippingQuote.Items
	require.EqualValues(t, 903, lines[0].ShippingFeeMinor+lines[2].ShippingFeeMinor)
	require.EqualValues(t, 250, lines[1].ShippingFeeMinor)
	require.EqualValues(t, 1153, preview.ShippingFeeMinor)
	const expectedTotal int64 = 24153 // merchandise 23000 + shipping 1153
	require.Equal(t, expectedTotal, preview.TotalMinor)

	require.NoError(t, db.Model(&accessoryTemplate).Update("default_fee_minor", 500).Error)
	fresh, err := orders.checkout.Quote(input)
	require.NoError(t, err)
	require.EqualValues(t, 1403, fresh.ShippingFeeMinor)

	// The order request may enumerate the same cart in a different order than preview.
	cartItems[0], cartItems[1] = cartItems[1], cartItems[0]
	restored, err := orders.checkout.Quote(CheckoutQuoteInput{UserID: 42, Items: cartItems, ShippingAddress: testAddress(),
		ShippingQuoteID: preview.ShippingQuote.ID, SelectedQuotePlanID: plan.ID})
	require.NoError(t, err)
	require.Equal(t, spokes.ID, restored.ShippingQuote.Items[0].ProductID)
	require.EqualValues(t, 250, restored.ShippingQuote.Items[0].ShippingFeeMinor)
	require.Equal(t, []int{1, 2}, restored.ShippingQuote.SelectedPlan.Legs[0].ItemIndexes)
	require.Equal(t, []int{0}, restored.ShippingQuote.SelectedPlan.Legs[1].ItemIndexes)
	expected := expectedTotal
	created, err := orders.CreateOrderWithAttributionAndOptions(t.Context(), 42, cartItems, testAddress(), testAddress(), "card", "standard", "", attributionpkg.Context{},
		OrderCreationOptions{ShippingQuoteID: preview.ShippingQuote.ID, SelectedQuotePlanID: plan.ID, ExpectedTotalMinor: &expected})
	require.NoError(t, err)
	require.NoError(t, db.Model(&spokes).Update("shipping_template_id", nil).Error)
	var saved order.Order
	require.NoError(t, db.First(&saved, created.ID).Error)
	require.Equal(t, expectedTotal, saved.TotalAmountMinor)
	require.Equal(t, expectedTotal, saved.PaymentAmountMinor)
	require.EqualValues(t, 1153, saved.ShippingFeeMinor)
	require.Equal(t, preview.ShippingQuote.ID, saved.ShippingQuoteID)
	require.Equal(t, plan.ID, saved.ShippingQuotePlanID)
	expectedSnapshot, err := json.Marshal(restored.ShippingQuote.SelectedPlan)
	require.NoError(t, err)
	require.JSONEq(t, string(expectedSnapshot), string(saved.ShippingPlanSnapshotData))
}

func TestProductPageWalletPreviewMatchesLockedCartOrderWithoutAddingTheProductBeforeConfirmation(t *testing.T) {
	db, orders := newTestOrderService(t)
	userID := uint(42)
	carts := NewCartService(repository.NewCartRepository(db), repository.NewProductRepository(db))
	item := seedProductWithSKU(t, db, 20, 3, "WALLET-PREVIEW")
	template := shipping.ShippingTemplate{Name: "Flat parcel", Type: "quantity", Currency: "USD", CountryCodes: `["US"]`, Enabled: true, DefaultFeeMinor: 599}
	require.NoError(t, db.Create(&template).Error)
	require.NoError(t, db.Model(&item).Update("shipping_template_id", template.ID).Error)
	addition := SyncCartItemReq{ProductID: item.ID, VariantID: &item.Variants[0].ID, Quantity: 1}
	emptyPreview, err := carts.PreviewCartItemsAfterProductAddition(nil, addition)
	require.NoError(t, err)
	require.Len(t, emptyPreview, 1)
	var count int64
	require.NoError(t, db.Model(&product.CartItem{}).Count(&count).Error)
	require.Zero(t, count)

	cart, err := carts.GetOrCreateCart(&userID, "")
	require.NoError(t, err)
	require.NoError(t, carts.AddToCart(cart.ID, item.ID, addition.VariantID, 1))
	summary, err := carts.GetCartSummary(&userID, "")
	require.NoError(t, err)
	preview, err := carts.PreviewCartItemsAfterProductAddition(summary.Items, addition)
	require.NoError(t, err)
	require.Len(t, preview, 1)
	require.Equal(t, 2, preview[0].Quantity)
	require.Equal(t, 1, summary.Items[0].Quantity)
	var savedLine product.CartItem
	require.NoError(t, db.First(&savedLine, summary.Items[0].ID).Error)
	require.Equal(t, 1, savedLine.Quantity)
	overStock := addition
	overStock.Quantity = 3
	_, err = carts.PreviewCartItemsAfterProductAddition(summary.Items, overStock)
	require.ErrorContains(t, err, "insufficient stock")

	quote, err := orders.checkout.Quote(CheckoutQuoteInput{UserID: userID, ShippingAddress: testAddress(),
		Items: preview})
	require.NoError(t, err)
	require.EqualValues(t, 599, quote.ShippingFeeMinor)
	require.EqualValues(t, 4599, quote.TotalMinor)
	require.NoError(t, carts.AddToCart(cart.ID, item.ID, addition.VariantID, 1))
	savedOrder, err := orders.CreateOrderWithAttributionAndOptions(t.Context(), userID, nil, testAddress(), testAddress(), "card", "standard", "", attributionpkg.Context{},
		OrderCreationOptions{CheckoutCartID: cart.ID, ShippingQuoteID: quote.ShippingQuote.ID, SelectedQuotePlanID: quote.ShippingQuote.SelectedPlan.ID, ExpectedTotalMinor: &quote.TotalMinor})
	require.NoError(t, err)
	require.EqualValues(t, 599, savedOrder.ShippingFeeMinor)
	require.EqualValues(t, 4599, savedOrder.PaymentAmountMinor)
}

func TestCheckoutRejectsUnusableProductShippingTemplateBeforeCreatingOrderOrDeductingStock(t *testing.T) {
	for _, scenario := range []string{"unconfigured", "disabled", "destination_removed", "rebound", "quantity_changed", "postal_code_changed", "weight_changed", "expired", "invalid_plan"} {
		t.Run(scenario, func(t *testing.T) {
			db, orders := newTestOrderService(t)
			first := seedProductWithSKU(t, db, 100, 5, "VALID-PRODUCT")
			second := seedProductWithSKU(t, db, 50, 5, "CHANGED-PRODUCT")
			template := shipping.ShippingTemplate{Name: "Second template", Type: "quantity", Currency: "USD", CountryCodes: `["US"]`, Enabled: true, DefaultFeeMinor: 200}
			require.NoError(t, db.Create(&template).Error)
			require.NoError(t, db.Model(&second).Update("shipping_template_id", template.ID).Error)
			items := []product.CartItem{{ProductID: first.ID, Quantity: 1}, {ProductID: second.ID, Quantity: 1}}
			input := CheckoutQuoteInput{Items: items, ShippingAddress: testAddress(), UserID: 42}
			preview, err := orders.checkout.Quote(input)
			require.NoError(t, err)
			input.ShippingQuoteID = preview.ShippingQuote.ID
			input.SelectedQuotePlanID = preview.ShippingQuote.SelectedPlan.ID
			var expectedError error
			switch scenario {
			case "unconfigured":
				expectedError = ErrShippingQuotePlanUnavailable
				require.NoError(t, db.Model(&second).Update("shipping_template_id", nil).Error)
			case "disabled":
				require.NoError(t, db.Model(&template).Update("enabled", false).Error)
				expectedError = ErrShippingQuoteStale
			case "destination_removed":
				require.NoError(t, db.Model(&template).Update("country_codes", `["CA"]`).Error)
				expectedError = ErrCountryNotSupported
			case "rebound":
				require.NoError(t, db.Model(&second).Update("shipping_template_id", first.ShippingTemplateID).Error)
				expectedError = ErrShippingQuoteStale
			case "quantity_changed":
				items[1].Quantity++
				expectedError = ErrShippingQuoteStale
			case "postal_code_changed":
				input.ShippingAddress.PostalCode = "94103"
				expectedError = ErrShippingQuoteStale
			case "weight_changed":
				require.NoError(t, db.Model(&second.Variants[0]).Update("weight_grams", 1234).Error)
				expectedError = ErrShippingQuoteStale
			case "expired":
				require.NoError(t, db.Model(&shipping.QuoteSnapshot{}).Where("id = ?", input.ShippingQuoteID).Update("expires_at", time.Now().Add(-time.Minute)).Error)
				expectedError = ErrShippingQuoteExpired
			case "invalid_plan":
				input.SelectedQuotePlanID = "unknown"
				expectedError = ErrShippingQuotePlanUnavailable
			}
			_, previewErr := orders.checkout.Quote(input)
			rejected, orderErr := orders.CreateOrderWithAttributionAndOptions(t.Context(), 42, items, input.ShippingAddress, input.ShippingAddress, "card", "standard", "", attributionpkg.Context{},
				OrderCreationOptions{ShippingQuoteID: input.ShippingQuoteID, SelectedQuotePlanID: input.SelectedQuotePlanID})
			require.Nil(t, rejected)
			for _, err := range []error{previewErr, orderErr} {
				require.ErrorIs(t, err, expectedError)
			}
			var count int64
			require.NoError(t, db.Model(&order.Order{}).Count(&count).Error)
			require.Zero(t, count)
			for _, id := range []uint{first.Variants[0].ID, second.Variants[0].ID} {
				var remaining int
				require.NoError(t, db.Model(&product.ProductVariant{}).Where("id = ?", id).Select("stock").Scan(&remaining).Error)
				require.Equal(t, 5, remaining)
			}
		})
	}
}

func TestCheckoutMatchesWeightTierAtMinimumBillableWeight(t *testing.T) {
	db, orders := newTestOrderService(t)
	item := seedProduct(t, db, 50, 5)
	template := shipping.ShippingTemplate{Name: "Minimum billable weight", Type: "weight", Currency: "USD", CountryCodes: `["US"]`, Enabled: true, CustomerMinChargeWeightGrams: 2000,
		Rules: []shipping.ShippingRule{{Region: "US", Currency: "USD", MinValue: 2, MaxValue: 3, FeeMinor: 1234}}}
	require.NoError(t, db.Create(&template).Error)
	require.NoError(t, db.Model(&item).Update("shipping_template_id", template.ID).Error)
	require.NoError(t, db.Model(&item.Variants[0]).Update("weight_grams", 900).Error)
	quote, err := orders.checkout.Quote(CheckoutQuoteInput{UserID: 42, Items: []product.CartItem{{ProductID: item.ID, Quantity: 1}}, ShippingAddress: testAddress()})
	require.NoError(t, err)
	leg := requireSelectedQuoteLeg(t, quote.ShippingQuote)
	require.Equal(t, 900, leg.ActualWeightGrams)
	require.Equal(t, 2000, leg.BillableWeightGrams)
	require.EqualValues(t, 1234, quote.ShippingFeeMinor)
}

func TestCheckoutReordersDuplicateCartLinesWithoutChargingASharedTemplateTwiceOrLosingRoundingCents(t *testing.T) {
	db, orders := newTestOrderService(t)
	first := seedProductWithSKU(t, db, 20, 10, "FIRST")
	second := seedProductWithSKU(t, db, 10, 10, "SECOND")
	template := shipping.ShippingTemplate{Name: "Shared parcel", Type: "quantity", Currency: "USD",
		CountryCodes: `["US"]`, Enabled: true, DefaultFeeMinor: 100}
	require.NoError(t, db.Create(&template).Error)
	require.NoError(t, db.Model(&product.Product{}).Where("id IN ?", []uint{first.ID, second.ID}).Update("shipping_template_id", template.ID).Error)

	firstLine := product.CartItem{ProductID: first.ID, VariantID: &first.Variants[0].ID, Quantity: 1}
	secondLine := product.CartItem{ProductID: second.ID, VariantID: &second.Variants[0].ID, Quantity: 1}
	input := CheckoutQuoteInput{UserID: 42, Items: []product.CartItem{firstLine, secondLine, firstLine}, ShippingAddress: testAddress()}
	preview, err := orders.checkout.Quote(input)
	require.NoError(t, err)
	leg := requireSelectedQuoteLeg(t, preview.ShippingQuote)
	require.Equal(t, []int{0, 1, 2}, leg.ItemIndexes)
	require.EqualValues(t, 100, preview.ShippingFeeMinor)
	require.Len(t, preview.ShippingQuote.Items, 3)
	require.EqualValues(t, 34, preview.ShippingQuote.Items[0].ShippingFeeMinor)

	input.ShippingQuoteID = preview.ShippingQuote.ID
	input.SelectedQuotePlanID = preview.ShippingQuote.SelectedPlan.ID
	input.Items = []product.CartItem{secondLine, firstLine, firstLine}
	restored, err := orders.checkout.Quote(input)
	require.NoError(t, err)
	require.Equal(t, []int{1, 0, 2}, requireSelectedQuoteLeg(t, restored.ShippingQuote).ItemIndexes)
	require.Len(t, restored.ShippingQuote.Items, 3)
	for index, want := range []int64{33, 34, 33} {
		require.Equal(t, input.Items[index].ProductID, restored.ShippingQuote.Items[index].ProductID)
		require.Equal(t, want, restored.ShippingQuote.Items[index].ShippingFeeMinor)
	}
	require.EqualValues(t, 100, restored.ShippingFeeMinor)
}
