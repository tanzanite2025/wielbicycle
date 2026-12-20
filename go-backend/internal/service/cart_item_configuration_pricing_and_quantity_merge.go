package service

import (
	"errors"
	"fmt"
	"math"

	"commerce-platform/internal/domain/currency"
	"commerce-platform/internal/domain/product"
)

type resolvedCartAddition struct {
	item           product.CartItem
	availableStock int
	requiresStock  bool
	configuration  ProductConfigurationResult
}

func (s *CartService) resolvePurchasableCartItemWithConfiguration(productID uint, variantID *uint, quantity int, selected []SelectedOption) (*resolvedCartAddition, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than 0")
	}

	productRecord, variant, err := s.productRepo.FindPurchasableVariant(productID, variantID)
	if err != nil || variant == nil {
		return nil, errors.New("product not found")
	}

	price, availableStock, resolvedVariantID, err := purchasablePriceStock(variant)
	if err != nil {
		return nil, err
	}
	configuration, err := ResolveProductConfiguration(productRecord, variant, selected)
	if err != nil {
		return nil, err
	}
	if err := s.validateConfigurationInventory(configuration, quantity); err != nil {
		return nil, err
	}
	price, err = price.Add(configuration.Delta)
	if err != nil {
		return nil, fmt.Errorf("calculate configured price: %w", err)
	}
	requiresStock := productRequiresStock(productRecord)
	if requiresStock && availableStock < quantity {
		return nil, errors.New("insufficient stock")
	}
	item := product.CartItem{ProductID: productID, VariantID: resolvedVariantID, Quantity: quantity,
		ConfigurationData: configuration.Data, ConfigurationHash: configuration.Hash}
	if err := item.SetPriceMoney(price); err != nil {
		return nil, err
	}
	return &resolvedCartAddition{item: item, availableStock: availableStock, requiresStock: requiresStock, configuration: configuration}, nil
}

// The resolver already validated the added units. Validate the combined quantity
// before updating either a persisted cart item or its in-memory checkout preview.
func (s *CartService) mergeCartAdditionIntoMatchingItem(existing *product.CartItem, addition *resolvedCartAddition) error {
	if existing.Quantity > math.MaxInt-addition.item.Quantity {
		return errors.New("insufficient stock")
	}
	quantity := existing.Quantity + addition.item.Quantity
	if addition.requiresStock && quantity > addition.availableStock {
		return errors.New("insufficient stock")
	}
	if err := s.validateConfigurationInventory(addition.configuration, quantity); err != nil {
		return err
	}
	existing.Quantity = quantity
	existing.PriceMinor = addition.item.PriceMinor
	existing.Currency = addition.item.Currency
	existing.ConfigurationData = addition.item.ConfigurationData
	existing.ConfigurationHash = addition.item.ConfigurationHash
	return nil
}

// PreviewCartItemsAfterProductAddition mirrors the cart that product-page checkout
// will submit after confirmation. Opening or cancelling the wallet never adds a line.
func (s *CartService) PreviewCartItemsAfterProductAddition(items []product.CartItem, addition SyncCartItemReq) ([]product.CartItem, error) {
	resolved, err := s.resolvePurchasableCartItemWithConfiguration(
		addition.ProductID, addition.VariantID, addition.Quantity, addition.SelectedOptions)
	if err != nil {
		return nil, err
	}
	preview := append([]product.CartItem(nil), items...)
	line := resolved.item
	matchingIndex := -1
	for index, existing := range preview {
		if currency.NormalizeCode(existing.Currency) != line.Currency {
			return nil, ErrCartMultipleCurrencies
		}
		hash := existing.ConfigurationHash
		if hash == "" {
			hash = product.DefaultConfigurationHash
		}
		if existing.ProductID == line.ProductID && existing.VariantID != nil && line.VariantID != nil &&
			*existing.VariantID == *line.VariantID && hash == line.ConfigurationHash {
			matchingIndex = index
		}
	}
	if matchingIndex < 0 {
		return append(preview, line), nil
	}
	if err := s.mergeCartAdditionIntoMatchingItem(&preview[matchingIndex], resolved); err != nil {
		return nil, err
	}
	return preview, nil
}
