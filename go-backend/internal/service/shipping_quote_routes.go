package service

import (
	"commerce-platform/internal/domain/currency"
	domainmoney "commerce-platform/internal/domain/money"
	"commerce-platform/internal/domain/shipping"
	"fmt"
	"math/big"
	"sort"
	"strings"
)

func (s *ShippingService) quoteShipmentPlans(
	country string,
	postalCode string,
	quoteCurrency string,
	displayCurrency string,
	resolvedItems []resolvedShippingItem,
	groups map[uint]*shippingQuoteGroup,
) ([]ShippingQuotePlan, error) {
	if len(groups) == 0 {
		return nil, nil
	}

	templateIDs := make([]uint, 0, len(groups))
	for templateID := range groups {
		templateIDs = append(templateIDs, templateID)
	}
	sort.Slice(templateIDs, func(i, j int) bool { return templateIDs[i] < templateIDs[j] })

	plan := ShippingQuotePlan{Currency: quoteCurrency}
	for _, templateID := range templateIDs {
		group := groups[templateID]
		if !group.Template.IsSystemFreeShippingTemplate() {
			leg, ok, err := s.buildCustomerShippingTemplateQuoteLeg(
				group.Template,
				group,
				shippingQuoteGroupItems(group, resolvedItems),
				country,
				postalCode,
				quoteCurrency,
				displayCurrency,
				group.Amount,
			)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, ErrShippingQuotePlanUnavailable
			}
			plan.Legs = append(plan.Legs, leg)
		} else {
			fee, free, displayPrices, err := s.calculateTemplateShippingFeeForQuoteMoney(group.Template, country, group.TotalWeightGrams, group.Quantity, group.Amount, group.Amount, quoteCurrency)
			if err != nil {
				return nil, err
			}
			feeDecimal, err := fee.FormatMajor()
			if err != nil {
				return nil, err
			}
			plan.Legs = append(plan.Legs, ShippingQuoteLeg{
				GroupKey:            shippingQuoteGroupKey(templateID),
				ItemIndexes:         append([]int(nil), group.ItemIndexes...),
				AllocationBasis:     group.Template.Type,
				TemplateID:          templateID,
				TemplateName:        group.Template.Name,
				Currency:            quoteCurrency,
				BillingMode:         "template",
				ActualWeightGrams:   group.TotalWeightGrams,
				ChargeWeightGrams:   group.TotalWeightGrams,
				BillableWeightGrams: group.TotalWeightGrams,
				BaseFeeDecimal:      feeDecimal,
				ShippingFeeDecimal:  feeDecimal,
				BaseFeeMinor:        fee.AmountMinor(),
				ShippingFeeMinor:    fee.AmountMinor(),
				DisplayPrices:       displayPrices,
				DisplayPrice:        displayPriceForCurrency(displayCurrency, displayPrices),
				FreeShipping:        free,
			})
		}
	}
	finalized, err := finalizeShippingQuotePlan(plan, displayCurrency)
	if err != nil {
		return nil, err
	}
	return []ShippingQuotePlan{finalized}, nil
}

func (s *ShippingService) buildCustomerShippingTemplateQuoteLeg(
	billingTemplate *shipping.ShippingTemplate,
	group *shippingQuoteGroup,
	resolvedItems []resolvedShippingItem,
	country string,
	postalCode string,
	quoteCurrencyInput string,
	displayCurrency string,
	groupAmount domainmoney.Money,
) (ShippingQuoteLeg, bool, error) {
	if group == nil || billingTemplate == nil || !billingTemplate.Enabled {
		return ShippingQuoteLeg{}, false, nil
	}
	if billingTemplate.IsSystemFreeShippingTemplate() {
		return ShippingQuoteLeg{}, false, nil
	}
	if !billingTemplate.AllowsShippingCountry(country) {
		return ShippingQuoteLeg{}, false, fmt.Errorf("%w: shipping template %q does not include country %s", ErrCountryNotSupported, billingTemplate.Name, country)
	}

	quoteCurrency := strings.ToUpper(strings.TrimSpace(quoteCurrencyInput))
	templateCurrency := currency.NormalizeCode(billingTemplate.Currency)
	if !currency.IsCatalogCode(templateCurrency) {
		return ShippingQuoteLeg{}, false, fmt.Errorf("%w: customer shipping template ID %d has invalid source currency %s", ErrShippingRateConfigurationInvalid, billingTemplate.ID, templateCurrency)
	}

	actualWeightGrams := group.TotalWeightGrams
	volumetricWeightGrams, dimensionalChargeWeightGrams, hasCompleteVolumetricWeight := customerTemplateVolumetricWeightGrams(billingTemplate, resolvedItems)
	chargeWeightGrams := actualWeightGrams
	switch billingTemplate.CustomerBillingMode {
	case "actual_weight":
	case "volumetric_weight":
		if !hasCompleteVolumetricWeight {
			return ShippingQuoteLeg{}, false, nil
		}
		chargeWeightGrams = volumetricWeightGrams
	case "greater_of_actual_and_volumetric":
		chargeWeightGrams = maxInt(actualWeightGrams, dimensionalChargeWeightGrams)
	default:
		return ShippingQuoteLeg{}, false, fmt.Errorf("%w: customer shipping template ID %d has invalid billing mode %q", ErrShippingRateConfigurationInvalid, billingTemplate.ID, billingTemplate.CustomerBillingMode)
	}

	billableWeightGrams := customerTemplateBillableWeightGrams(chargeWeightGrams, billingTemplate)
	baseFee, freeShipping, baseDisplayPrices, err := s.calculateTemplateShippingFeeForQuoteMoney(
		billingTemplate,
		country,
		billableWeightGrams,
		group.Quantity,
		groupAmount,
		groupAmount,
		quoteCurrency,
		shippingWeightBilling{
			firstWeightGrams:      billingTemplate.CustomerFirstWeightGrams,
			additionalWeightGrams: billingTemplate.CustomerAdditionalWeightGrams,
		},
	)
	if err != nil {
		return ShippingQuoteLeg{}, false, err
	}

	remoteSurcharge, err := customerTemplateRemoteSurchargeMoney(billingTemplate, country, postalCode)
	if err != nil {
		return ShippingQuoteLeg{}, false, err
	}
	if freeShipping {
		remoteSurcharge, err = domainmoney.New(0, quoteCurrency)
		if err != nil {
			return ShippingQuoteLeg{}, false, err
		}
	} else if templateCurrency != quoteCurrency {
		remoteSurcharge, err = s.convertShippingMoney(remoteSurcharge, quoteCurrency)
		if err != nil {
			return ShippingQuoteLeg{}, false, err
		}
	}
	shippingFeeMoney, feeErr := domainmoney.New(0, quoteCurrency)
	if feeErr != nil {
		return ShippingQuoteLeg{}, false, feeErr
	}
	fuelMoney, fuelErr := domainmoney.New(0, quoteCurrency)
	if fuelErr != nil {
		return ShippingQuoteLeg{}, false, fuelErr
	}
	if !freeShipping {
		fuelRate, rateErr := billingTemplate.CustomerFuelSurchargeRate()
		if rateErr != nil {
			return ShippingQuoteLeg{}, false, rateErr
		}
		fuelMoney, fuelErr = calculateShippingPercentageMoney(baseFee, fuelRate)
		if fuelErr != nil {
			return ShippingQuoteLeg{}, false, fuelErr
		}
		shippingFeeMoney, feeErr = baseFee.Add(fuelMoney)
		if feeErr == nil {
			shippingFeeMoney, feeErr = shippingFeeMoney.Add(remoteSurcharge)
		}
		if feeErr != nil {
			return ShippingQuoteLeg{}, false, feeErr
		}
	}
	displayPrices := deriveCarrierServiceDisplayPrices(baseDisplayPrices, baseFee, fuelMoney, remoteSurcharge, freeShipping)
	baseFeeDecimal, _ := baseFee.FormatMajor()
	fuelSurchargeDecimal, _ := fuelMoney.FormatMajor()
	remoteSurchargeDecimal, _ := remoteSurcharge.FormatMajor()
	shippingFeeDecimal, _ := shippingFeeMoney.FormatMajor()

	return ShippingQuoteLeg{
		GroupKey:               shippingQuoteGroupKey(group.Template.ID),
		ItemIndexes:            append([]int(nil), group.ItemIndexes...),
		AllocationBasis:        group.Template.Type,
		TemplateID:             billingTemplate.ID,
		TemplateName:           billingTemplate.Name,
		Currency:               quoteCurrency,
		BillingMode:            billingTemplate.CustomerBillingMode,
		ActualWeightGrams:      actualWeightGrams,
		VolumetricWeightGrams:  volumetricWeightGrams,
		ChargeWeightGrams:      chargeWeightGrams,
		BillableWeightGrams:    billableWeightGrams,
		BaseFeeDecimal:         baseFeeDecimal,
		FuelSurchargeDecimal:   fuelSurchargeDecimal,
		RemoteSurchargeDecimal: remoteSurchargeDecimal,
		ShippingFeeDecimal:     shippingFeeDecimal,
		BaseFeeMinor:           baseFee.AmountMinor(),
		FuelSurchargeMinor:     fuelMoney.AmountMinor(),
		RemoteSurchargeMinor:   remoteSurcharge.AmountMinor(),
		ShippingFeeMinor:       shippingFeeMoney.AmountMinor(),
		DisplayPrice:           displayPriceForCurrency(displayCurrency, displayPrices),
		DisplayPrices:          displayPrices,
		FreeShipping:           freeShipping,
		EtaMinDays:             billingTemplate.CustomerEtaMinDays,
		EtaMaxDays:             billingTemplate.CustomerEtaMaxDays,
	}, true, nil
}

func calculateShippingPercentageMoney(baseAmount domainmoney.Money, percentageRate *big.Rat) (domainmoney.Money, error) {
	if percentageRate == nil || percentageRate.Sign() < 0 || percentageRate.Cmp(big.NewRat(100, 1)) > 0 {
		return domainmoney.Money{}, fmt.Errorf("invalid shipping surcharge percentage")
	}
	rate := new(big.Rat).Set(percentageRate)
	rate.Quo(rate, big.NewRat(100, 1))
	return baseAmount.MultiplyRat(rate)
}
func shippingQuoteGroupItems(group *shippingQuoteGroup, resolvedItems []resolvedShippingItem) []resolvedShippingItem {
	if group == nil {
		return nil
	}
	items := make([]resolvedShippingItem, 0, len(group.ItemIndexes))
	for _, sourceIndex := range group.ItemIndexes {
		for _, item := range resolvedItems {
			if item.SourceItemIndex == sourceIndex && item.Template != nil && group.Template != nil && item.Template.ID == group.Template.ID {
				items = append(items, item)
				break
			}
		}
	}
	return items
}
