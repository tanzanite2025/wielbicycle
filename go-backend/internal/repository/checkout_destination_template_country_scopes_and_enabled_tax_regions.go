package repository

import (
	"context"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/domain/shipping"
	"commerce-platform/internal/domain/taxrate"
)

// Each product must have an enabled template. A missing row therefore disqualifies the whole cart.
func (r *ShippingRepository) FindCheckoutProductTemplateCountryScopes(ctx context.Context, productIDs []uint) ([]shipping.ShippingTemplate, error) {
	var templates []shipping.ShippingTemplate
	err := r.db.WithContext(ctx).Model(&product.Product{}).
		Select("t.template_kind, t.type, t.country_codes, t.free_shipping_countries").
		Joins("JOIN shipping_templates t ON t.id = products.shipping_template_id AND t.enabled = ? AND t.deleted_at IS NULL", true).
		Where("products.id IN ?", productIDs).Scan(&templates).Error
	return templates, err
}

type CheckoutTaxRegion struct {
	Country string
	State   string
}

func (r *TaxRateRepository) ListEnabledCheckoutTaxRegions(ctx context.Context) ([]CheckoutTaxRegion, error) {
	var regions []CheckoutTaxRegion
	err := r.db.WithContext(ctx).Model(&taxrate.TaxRate{}).Distinct("country", "state").Where("enabled = ?", true).Order("country, state").Scan(&regions).Error
	return regions, err
}
