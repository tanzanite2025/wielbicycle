package service

import (
	"context"
	"slices"
	"strings"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/domain/shipping"
	"commerce-platform/internal/domain/taxrate"
)

type CheckoutDestinationCoverage struct {
	Country         string   `json:"country"`
	AllSubdivisions bool     `json:"all_subdivisions"`
	Subdivisions    []string `json:"subdivisions"`
}

func (s *CheckoutService) ListCartCheckoutDestinationCoverage(ctx context.Context, items []product.CartItem, previewProductID uint) ([]CheckoutDestinationCoverage, error) {
	ids := make([]uint, 0, len(items)+1)
	for _, item := range items {
		ids = append(ids, item.ProductID)
	}
	if previewProductID != 0 {
		ids = append(ids, previewProductID)
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	coverage := []CheckoutDestinationCoverage{}
	if len(ids) == 0 {
		return coverage, nil
	}
	templates, err := s.shippingService.shippingRepo.FindCheckoutProductTemplateCountryScopes(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(templates) != len(ids) {
		return coverage, nil
	}
	regions, err := s.taxRateService.repository.ListEnabledCheckoutTaxRegions(ctx)
	if err != nil {
		return nil, err
	}
	byCountry := map[string]*CheckoutDestinationCoverage{}
	for _, region := range regions {
		country := strings.ToUpper(strings.TrimSpace(region.Country))
		if len(country) != 2 || slices.ContainsFunc(templates, func(template shipping.ShippingTemplate) bool { return !template.AllowsShippingCountry(country) }) {
			continue
		}
		entry := byCountry[country]
		if entry == nil {
			entry = &CheckoutDestinationCoverage{Country: country, Subdivisions: []string{}}
			byCountry[country] = entry
		}
		if region.State == "" {
			entry.AllSubdivisions = true
			continue
		}
		entry.Subdivisions = append(entry.Subdivisions, taxrate.CheckoutSubdivisionsCoveredByTaxRegion(country, region.State)...)
	}
	for _, entry := range byCountry {
		if entry.AllSubdivisions {
			entry.Subdivisions = []string{}
		} else {
			slices.Sort(entry.Subdivisions)
			entry.Subdivisions = slices.Compact(entry.Subdivisions)
		}
		coverage = append(coverage, *entry)
	}
	slices.SortFunc(coverage, func(a, b CheckoutDestinationCoverage) int { return strings.Compare(a.Country, b.Country) })
	return coverage, nil
}
