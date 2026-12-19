package service

import (
	"fmt"

	"commerce-platform/internal/domain/shipping"
)

// projectCarrierServicesFromPublishedCollections refreshes 4PX routes from
// the production service collection. Unpublished or disabled routes are
// omitted so public reads and new quotes fail closed. Generic carrier routes
// retain their stored configuration.
func (s *ShippingService) projectCarrierServicesFromPublishedCollections(
	services []shipping.CarrierService,
) ([]shipping.CarrierService, map[uint]struct{}, error) {
	projectedServices := make([]shipping.CarrierService, 0, len(services))
	aggregatesWithPublishedCollectionRoutes := make(map[uint]struct{})
	needsFpxCollection := false

	for i := range services {
		provider := publishedCarrierServiceProvider(services[i])
		if provider == "4PX" {
			if services[i].RouteGroupID != nil {
				aggregatesWithPublishedCollectionRoutes[*services[i].RouteGroupID] = struct{}{}
			}
			needsFpxCollection = true
		}
	}

	fpxChannelsByID := make(map[uint]shipping.FpxChannel)
	if needsFpxCollection {
		channels, err := s.shippingRepo.FindAllFpxChannelsForEnvironment(shipping.FpxChannelEnvironmentProduction, true)
		if err != nil {
			return nil, nil, fmt.Errorf("load enabled 4PX service collection: %w", err)
		}
		for _, channel := range channels {
			fpxChannelsByID[channel.ID] = channel
		}
	}

	for i := range services {
		carrierService := services[i]
		provider := publishedCarrierServiceProvider(carrierService)
		if provider == "4PX" {
			if carrierService.FpxChannelID == nil {
				continue
			}
			channel, ok := fpxChannelsByID[*carrierService.FpxChannelID]
			if !ok {
				continue
			}
			carrierService.ProviderCode = "4PX"
			carrierService.FpxChannelID = &channel.ID
			carrierService.ServiceCode = channel.ServiceCode
			carrierService.ServiceName = channel.DisplayName
			carrierService.Countries = shipping.NormalizeShippingServiceCollectionCountryCodes(channel.Countries)
			projectedServices = append(projectedServices, carrierService)
			continue
		}

		if carrierService.FpxChannelID != nil {
			if carrierService.RouteGroupID != nil {
				aggregatesWithPublishedCollectionRoutes[*carrierService.RouteGroupID] = struct{}{}
			}
			continue
		}
		projectedServices = append(projectedServices, carrierService)
	}

	return projectedServices, aggregatesWithPublishedCollectionRoutes, nil
}

func publishedCarrierServiceProvider(carrierService shipping.CarrierService) string {
	if carrierService.Carrier == nil {
		return normalizePublishedCarrierProviderCode(carrierService.ProviderCode)
	}
	return normalizePublishedCarrierProviderCode(carrierService.Carrier.Code)
}
