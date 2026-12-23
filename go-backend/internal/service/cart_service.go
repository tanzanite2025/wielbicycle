package service

import (
	"commerce-platform/internal/domain/currency"
	domainmoney "commerce-platform/internal/domain/money"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"
	"errors"
	"strings"
)

var (
	ErrCartNotFound           = errors.New("cart not found")
	ErrCartMultipleCurrencies = errors.New("cart contains multiple price currencies")
)

type CartService struct {
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
}

func NewCartService(cartRepo *repository.CartRepository, productRepo *repository.ProductRepository) *CartService {
	return &CartService{
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (s *CartService) FindCart(userID *uint, sessionID string) (*product.Cart, error) {
	sessionID = strings.TrimSpace(sessionID)
	if userID == nil && sessionID == "" {
		return nil, ErrCartNotFound
	}

	cart, err := s.findCartByIdentity(userID, sessionID)

	if repository.IsRecordNotFound(err) {
		return nil, ErrCartNotFound
	}
	if err != nil {
		return nil, err
	}
	return cart, nil
}

func (s *CartService) GetOrCreateCart(userID *uint, sessionID string) (*product.Cart, error) {
	sessionID = strings.TrimSpace(sessionID)
	if userID == nil && sessionID == "" {
		return nil, ErrCartNotFound
	}

	cart, err := s.findCartByIdentity(userID, sessionID)

	if repository.IsRecordNotFound(err) {
		cart = &product.Cart{
			UserID:    userID,
			SessionID: sessionID,
		}
		if createErr := s.cartRepo.Create(cart); createErr != nil {
			// The identity lookup and insert are intentionally separate. A
			// concurrent initializer may win between them; the unique index
			// turns that race into a safe read-after-conflict.
			if repository.IsDuplicatedKey(createErr) {
				cart, err = s.findCartByIdentity(userID, sessionID)
				if err == nil {
					return cart, nil
				}
				if !repository.IsRecordNotFound(err) {
					return nil, err
				}
			}
			return nil, createErr
		}
	} else if err != nil {
		return nil, err
	}

	return cart, nil
}

func (s *CartService) findCartByIdentity(userID *uint, sessionID string) (*product.Cart, error) {
	if userID != nil {
		return s.cartRepo.FindByUserID(*userID)
	}
	return s.cartRepo.FindBySessionID(sessionID)
}

func (s *CartService) ValidateAddToCart(productID uint, variantID *uint, quantity int) error {
	_, err := s.resolvePurchasableCartItem(productID, variantID, quantity)
	return err
}

func (s *CartService) HasPurchasableSyncItems(items []SyncCartItemReq) bool {
	for _, item := range items {
		if _, err := s.resolvePurchasableCartItem(item.ProductID, item.VariantID, item.Quantity); err == nil {
			return true
		}
	}
	return false
}

func (s *CartService) AddToCart(cartID, productID uint, variantID *uint, quantity int) error {
	addition, err := s.resolvePurchasableCartItem(productID, variantID, quantity)
	if err != nil {
		return err
	}
	if err := s.ensureCartCurrency(cartID, addition.item.Currency); err != nil {
		return err
	}
	existing, err := s.cartRepo.FindItem(cartID, productID, addition.item.VariantID)
	if repository.IsRecordNotFound(err) {
		addition.item.CartID = cartID
		return s.cartRepo.AddItem(&addition.item)
	}
	if err != nil {
		return err
	}
	if err := s.mergeCartAdditionIntoMatchingItem(existing, addition); err != nil {
		return err
	}
	return s.cartRepo.UpdateItem(existing)
}

func (s *CartService) UpdateCartItem(cartID, productID uint, variantID *uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}
	if variantID != nil && *variantID == 0 {
		variantID = nil
	}

	productRecord, variant, err := s.productRepo.FindPurchasableVariant(productID, variantID)
	if err != nil || variant == nil {
		return errors.New("product not found")
	}
	item, err := s.cartRepo.FindItem(cartID, productID, &variant.ID)
	if err != nil {
		return errors.New("item not found in cart")
	}

	priceMoney, availableStock, _, err := purchasablePriceStock(variant)
	if err != nil {
		return err
	}
	if productRequiresStock(productRecord) && availableStock < quantity {
		return errors.New("insufficient stock")
	}
	item.Quantity = quantity
	if err := item.SetPriceMoney(priceMoney); err != nil {
		return err
	}
	return s.cartRepo.UpdateItem(item)
}

func (s *CartService) RemoveFromCart(cartID, productID uint, variantID *uint) error {
	if variantID != nil && *variantID == 0 {
		variantID = nil
	}
	_, variant, resolveErr := s.productRepo.FindPurchasableVariant(productID, variantID)
	if resolveErr != nil || variant == nil {
		return nil
	}
	item, err := s.cartRepo.FindItem(cartID, productID, &variant.ID)
	if err != nil {
		return nil
	}
	return s.cartRepo.RemoveItem(item.ID)
}

type SyncCartItemReq struct {
	ProductID uint  `json:"product_id"`
	VariantID *uint `json:"variant_id"`
	Quantity  int   `json:"quantity"`
}

func (s *CartService) SyncCart(cartID uint, items []SyncCartItemReq) error {
	if len(items) == 0 {
		return nil
	}

	var cartItems []product.CartItem
	currencySet := make(map[string]struct{})
	for _, req := range items {
		addition, err := s.resolvePurchasableCartItem(req.ProductID, req.VariantID, req.Quantity)
		if err != nil {
			continue
		}
		addition.item.CartID = cartID
		currencySet[addition.item.Currency] = struct{}{}
		cartItems = append(cartItems, addition.item)
	}

	if len(currencySet) > 1 {
		return ErrCartMultipleCurrencies
	}
	if len(currencySet) == 1 {
		for itemCurrency := range currencySet {
			if err := s.ensureCartCurrency(cartID, itemCurrency); err != nil {
				return err
			}
		}
	}
	return s.cartRepo.BulkUpsertItems(cartItems)
}

func (s *CartService) GetCartSummary(userID *uint, sessionID string) (*product.CartSummary, error) {
	cart, err := s.FindCart(userID, sessionID)
	if errors.Is(err, ErrCartNotFound) {
		return emptyCartSummary(), nil
	}
	if err != nil {
		return nil, err
	}

	return s.cartRepo.GetSummary(cart.ID)
}

func emptyCartSummary() *product.CartSummary {
	return &product.CartSummary{
		ItemCount:  0,
		TotalMoney: domainmoney.MustNew(0, product.DefaultPriceCurrency),
		Items:      []product.CartItem{},
	}
}

func (s *CartService) ClearCart(cartID uint) error {
	return s.cartRepo.ClearCart(cartID)
}

// MergeGuestCartOnLogin transfers the cart identified by the browser session
// to the user's persistent cart. It is safe to call when no guest cart exists.
func (s *CartService) MergeGuestCartOnLogin(userID uint, sessionID string) error {
	if s == nil || s.cartRepo == nil {
		return nil
	}
	return s.cartRepo.MergeGuestCartOnLogin(userID, sessionID)
}

func (s *CartService) ensureCartCurrency(cartID uint, itemCurrency string) error {
	summary, err := s.cartRepo.GetSummary(cartID)
	if err != nil {
		return err
	}
	for _, item := range summary.Items {
		existingCurrency := currency.NormalizeCode(item.Currency)
		if existingCurrency != "" && existingCurrency != itemCurrency {
			return ErrCartMultipleCurrencies
		}
	}
	return nil
}

func productRequiresStock(item *product.Product) bool {
	return item == nil || product.NormalizeFulfillmentMode(item.FulfillmentMode) == product.FulfillmentModeStock
}

func purchasablePriceStock(variant *product.ProductVariant) (domainmoney.Money, int, *uint, error) {
	if variant == nil {
		return domainmoney.Money{}, 0, nil, errors.New("product variant is required")
	}
	variantID := variant.ID
	itemCurrency := currency.NormalizeCode(variant.Currency)
	if itemCurrency == "" {
		itemCurrency = product.DefaultPriceCurrency
	}
	if !currency.IsValidCode(itemCurrency) || !currency.IsCatalogCode(itemCurrency) {
		return domainmoney.Money{}, 0, nil, errors.New("product price currency is invalid")
	}
	price, err := variant.PriceMoney()
	if err != nil {
		return domainmoney.Money{}, 0, nil, err
	}
	if price.Currency().String() != itemCurrency {
		return domainmoney.Money{}, 0, nil, errors.New("product price currency mismatch")
	}
	return price, variant.Stock, &variantID, nil
}
