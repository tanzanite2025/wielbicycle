package service

import (
	productdomain "commerce-platform/internal/domain/product"
)

func buildOrderItemConfigurationSnapshotFromSKU(
	productRecord *productdomain.Product,
	variant *productdomain.ProductVariant,
	currencyCode string,
	unitPriceMinor int64,
) ProductConfigurationSnapshot {
	requiresProduction := productdomain.NormalizeFulfillmentMode(productRecord.FulfillmentMode) == productdomain.FulfillmentModeMadeToOrder
	cancellationPolicy := ProductCustomOptionCancellationStandard
	if requiresProduction {
		cancellationPolicy = ProductCustomOptionCancellationBeforeProduction
	}

	return ProductConfigurationSnapshot{
		HubSpecification:              productRecord.HubSpecification,
		HubVariantSpecification:       variant.HubVariantSpecification,
		ManufacturerProductIdentifier: variant.ManufacturerProductIdentifier,
		StandardProductIdentifier:     variant.StandardProductIdentifier,
		AxleInterfaceStandards:        variant.AxleInterfaceStandards,
		CarbonRimSpecification:        productRecord.CarbonRimSpecification,
		CarbonRimVariantSpecification: variant.CarbonRimSpecification,
		SchemaVersion:                 ProductConfigurationSchemaVersion,
		ProductID:                     productRecord.ID,
		VariantID:                     variant.ID,
		ProductName:                   productRecord.Name,
		VariantName:                   variant.Title,
		Currency:                      currencyCode,
		Selections:                    []ProductConfigurationGroupSnapshot{},
		RequiresProduction:            requiresProduction,
		CancellationPolicy:            cancellationPolicy,
		ReturnPolicy:                  ProductCustomOptionReturnStandard,
		PriceBreakdown: ProductConfigurationPriceBreakdown{
			BaseUnitPriceMinor:    unitPriceMinor,
			FinalUnitPriceMinor:   unitPriceMinor,
			OptionsUnitPriceMinor: 0,
		},
	}
}
