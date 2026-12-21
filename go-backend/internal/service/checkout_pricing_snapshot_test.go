package service

import (
	"testing"

	"commerce-platform/internal/domain/coupon"
	"commerce-platform/internal/domain/currency"
	"commerce-platform/internal/domain/money"
	"commerce-platform/internal/domain/pricing"

	"github.com/stretchr/testify/require"
)

func TestBuildCheckoutPricingSnapshotAllocatesDiscountsByEligibleLine(t *testing.T) {
	variantA := uint(11)
	variantB := uint(22)
	input := checkoutPricingInput{
		Items: []checkoutPricingLineInput{
			{ProductID: 1, VariantID: variantA, Quantity: 2, UnitPrice: money.MustNew(1000, "USD"), Subtotal: money.MustNew(2000, "USD")},
			{ProductID: 2, VariantID: variantB, Quantity: 1, UnitPrice: money.MustNew(1000, "USD"), Subtotal: money.MustNew(1000, "USD")},
		},
		Currency:            "USD",
		Subtotal:            money.MustNew(3000, "USD"),
		MemberDiscount:      money.MustNew(300, "USD"),
		MerchandiseNetTotal: money.MustNew(2700, "USD"),
	}
	snapshot, err := buildCheckoutMemberDiscountPricingSnapshot(input)
	require.NoError(t, err)
	snapshot, _, err = applyCouponToMemberDiscountedCheckoutLines(snapshot, input.Items, &coupon.Coupon{
		Code: "ONLY-ONE", Type: "fixed", ValueMinor: 400, Currency: "USD", ApplicableProducts: "[1]", ExcludedProducts: "[2]",
	}, currency.OrderFXSnapshot{})
	require.NoError(t, err)
	require.Equal(t, int64(3000), snapshot.BaseTotal().AmountMinor())
	require.Equal(t, int64(700), snapshot.DiscountTotal().AmountMinor())
	require.Equal(t, int64(2300), snapshot.NetTotal().AmountMinor())
	require.Equal(t, []int64{600, 100}, checkoutLineDiscountMinor(snapshot))
	require.Equal(t,
		[]pricing.DiscountKind{pricing.DiscountKindMember, pricing.DiscountKindCoupon},
		checkoutAllocationKinds(snapshot.Lines()[0].DiscountAllocations()),
	)
	require.Equal(t,
		[]pricing.DiscountKind{pricing.DiscountKindMember},
		checkoutAllocationKinds(snapshot.Lines()[1].DiscountAllocations()),
	)
}

func TestBuildCheckoutPricingSnapshotRejectsLegacyLineRoundingDrift(t *testing.T) {
	_, err := buildCheckoutMemberDiscountPricingSnapshot(checkoutPricingInput{
		Items: []checkoutPricingLineInput{
			{ProductID: 1, Quantity: 3, UnitPrice: money.MustNew(333, "USD"), Subtotal: money.MustNew(1000, "USD")},
		},
		Currency:            "USD",
		Subtotal:            money.MustNew(1000, "USD"),
		MemberDiscount:      money.MustNew(0, "USD"),
		MerchandiseNetTotal: money.MustNew(1000, "USD"),
	})
	require.ErrorIs(t, err, ErrCheckoutPricingSnapshotInvalid)
	require.ErrorContains(t, err, "exact subtotal is 999 minor units")
}

func TestBuildCheckoutPricingSnapshotAcceptsExactFractionalUnitSubtotal(t *testing.T) {
	snapshot, err := buildCheckoutMemberDiscountPricingSnapshot(checkoutPricingInput{
		Items: []checkoutPricingLineInput{
			{ProductID: 1, Quantity: 3, UnitPrice: money.MustNew(333, "USD"), Subtotal: money.MustNew(999, "USD")},
		},
		Currency:            "USD",
		Subtotal:            money.MustNew(999, "USD"),
		MemberDiscount:      money.MustNew(0, "USD"),
		MerchandiseNetTotal: money.MustNew(999, "USD"),
	})
	require.NoError(t, err)
	require.Equal(t, int64(999), snapshot.BaseTotal().AmountMinor())
	require.Equal(t, int64(999), snapshot.Lines()[0].BaseSubtotal().AmountMinor())
}

func TestBuildCheckoutPricingSnapshotUsesCurrencyMinorUnits(t *testing.T) {
	snapshot, err := buildCheckoutMemberDiscountPricingSnapshot(checkoutPricingInput{
		Items: []checkoutPricingLineInput{
			{ProductID: 1, Quantity: 2, UnitPrice: money.MustNew(101, "JPY"), Subtotal: money.MustNew(202, "JPY")},
		},
		Currency:            "JPY",
		Subtotal:            money.MustNew(202, "JPY"),
		MemberDiscount:      money.MustNew(1, "JPY"),
		MerchandiseNetTotal: money.MustNew(201, "JPY"),
	})
	require.NoError(t, err)
	require.Equal(t, int64(201), snapshot.NetTotal().AmountMinor())
}

func TestBuildCheckoutPricingSnapshotRejectsMixedMoneyCurrency(t *testing.T) {
	_, err := buildCheckoutMemberDiscountPricingSnapshot(checkoutPricingInput{
		Items: []checkoutPricingLineInput{
			{
				ProductID: 1,
				Quantity:  1,
				UnitPrice: money.MustNew(1000, "EUR"),
				Subtotal:  money.MustNew(1000, "EUR"),
			},
		},
		Currency:            "USD",
		Subtotal:            money.MustNew(1000, "USD"),
		MemberDiscount:      money.MustNew(0, "USD"),
		MerchandiseNetTotal: money.MustNew(1000, "USD"),
	})
	require.ErrorIs(t, err, ErrCheckoutPricingSnapshotInvalid)
}

func TestCouponEligibleNetSubtotalMatchesCategoryIDOrSlugAndPreservesMinorUnits(t *testing.T) {
	categoryID := uint(7)
	items := []checkoutPricingLineInput{
		{ProductID: 1, Quantity: 3, ProductCategoryID: &categoryID, UnitPrice: money.MustNew(333, "USD"), Subtotal: money.MustNew(999, "USD")},
		{ProductID: 2, Quantity: 1, ProductCategorySlug: "rings", UnitPrice: money.MustNew(500, "USD"), Subtotal: money.MustNew(500, "USD")},
		{ProductID: 3, Quantity: 1, ProductCategorySlug: "bikes", UnitPrice: money.MustNew(101, "USD"), Subtotal: money.MustNew(101, "USD")},
	}
	snapshot, err := buildCheckoutMemberDiscountPricingSnapshot(checkoutPricingInput{
		Items: items, Currency: "USD", Subtotal: money.MustNew(1600, "USD"),
		MemberDiscount: money.MustNew(0, "USD"), MerchandiseNetTotal: money.MustNew(1600, "USD"),
	})
	require.NoError(t, err)
	keys, err := checkoutCouponEligibleLineKeys(items, &coupon.Coupon{ApplicableCategories: `[7,"rings"]`})
	require.NoError(t, err)
	qualified, err := snapshot.EligibleNetSubtotal(keys)
	require.NoError(t, err)
	require.EqualValues(t, 1499, qualified.AmountMinor())
}

func checkoutLineDiscountMinor(snapshot pricing.Snapshot) []int64 {
	lines := snapshot.Lines()
	result := make([]int64, len(lines))
	for i, line := range lines {
		result[i] = line.DiscountTotal().AmountMinor()
	}
	return result
}

func checkoutAllocationKinds(allocations []pricing.DiscountAllocation) []pricing.DiscountKind {
	result := make([]pricing.DiscountKind, len(allocations))
	for i, allocation := range allocations {
		result[i] = allocation.Kind()
	}
	return result
}
