package service

import domainmoney "commerce-platform/internal/domain/money"

func (s *ShippingService) quoteCartItemsGroupedByProductShippingTemplate(country, postalCode, quoteCurrency, displayCurrency string, resolvedItems []resolvedShippingItem) ([]ShippingQuotePlan, error) {
	groups := make(map[uint]*shippingQuoteGroup)
	for _, item := range resolvedItems {
		group := groups[item.Template.ID]
		if group == nil {
			amount, err := domainmoney.New(0, quoteCurrency)
			if err != nil {
				return nil, err
			}
			group = &shippingQuoteGroup{Template: item.Template, Amount: amount}
			groups[item.Template.ID] = group
		}
		amount, err := group.Amount.Add(item.Amount)
		if err != nil {
			return nil, err
		}
		group.Amount = amount
		group.Quantity += item.Quantity
		group.TotalWeightGrams += item.ChargeWeightGrams * item.Quantity
		group.ItemIndexes = append(group.ItemIndexes, item.SourceItemIndex)
	}
	return s.quoteShipmentPlans(country, postalCode, quoteCurrency, displayCurrency, resolvedItems, groups)
}
