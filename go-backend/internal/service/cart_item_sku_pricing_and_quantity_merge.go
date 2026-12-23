package service

import (
	"errors"
	"math"

	"commerce-platform/internal/domain/currency"
	"commerce-platform/internal/domain/product"
)

type resolvedCartAddition struct {
	item           product.CartItem
	availableStock int
	requiresStock  bool
}

func (s *CartService) resolvePurchasableCartItem(productID uint, variantID *uint, quantity int) (*resolvedCartAddition, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than 0")
	}
	if variantID == nil || *variantID == 0 {
		return nil, errors.New("variant ID is required")
	}

	productRecord, variant, err := s.productRepo.FindPurchasableVariant(productID, variantID)
	if err != nil || variant == nil {
		return nil, errors.New("product not found")
	}

	price, availableStock, resolvedVariantID, err := purchasablePriceStock(variant)
	if err != nil {
		return nil, err
	}
	requiresStock := productRequiresStock(productRecord)
	if requiresStock && availableStock < quantity {
		return nil, errors.New("insufficient stock")
	}
	item := product.CartItem{ProductID: productID, VariantID: resolvedVariantID, Quantity: quantity}
	if err := item.SetPriceMoney(price); err != nil {
		return nil, err
	}
	return &resolvedCartAddition{item: item, availableStock: availableStock, requiresStock: requiresStock}, nil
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
	existing.Quantity = quantity
	existing.PriceMinor = addition.item.PriceMinor
	existing.Currency = addition.item.Currency
	return nil
}

// PreviewCartItemsAfterProductAddition mirrors the cart that product-page checkout
// will submit after confirmation. Opening or cancelling the wallet never adds a line.
func (s *CartService) PreviewCartItemsAfterProductAddition(items []product.CartItem, addition SyncCartItemReq) ([]product.CartItem, error) {
	resolved, err := s.resolvePurchasableCartItem(
		addition.ProductID, addition.VariantID, addition.Quantity)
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
		if existing.ProductID == line.ProductID && existing.VariantID != nil && line.VariantID != nil &&
			*existing.VariantID == *line.VariantID {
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
