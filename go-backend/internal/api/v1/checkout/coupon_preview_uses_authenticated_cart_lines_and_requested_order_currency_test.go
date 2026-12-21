package checkout

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"commerce-platform/internal/domain/coupon"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestCouponPreviewRequiresOrderCurrencyAndUsesCurrentAccountCart(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&product.Product{}, &product.ProductVariant{}, &product.ProductMedia{}, &product.Cart{}, &product.CartItem{}, &coupon.Coupon{}, &coupon.CouponUsage{}))
	templateID, userID := uint(1), uint(42)
	item := product.Product{Name: "Jersey", Slug: "jersey", SKU: "JERSEY", Status: "active", Currency: "USD", ShippingTemplateID: &templateID}
	require.NoError(t, db.Create(&item).Error)
	variant := product.ProductVariant{ProductID: item.ID, SKU: item.SKU, Currency: "USD", PriceMinor: 1010, Weight: 100, Stock: 5, IsActive: true, IsDefault: true}
	require.NoError(t, db.Create(&variant).Error)
	cart := product.Cart{UserID: &userID}
	require.NoError(t, db.Create(&cart).Error)
	require.NoError(t, db.Create(&product.CartItem{CartID: cart.ID, ProductID: item.ID, VariantID: &variant.ID, Quantity: 1, Currency: "USD", PriceMinor: 1010}).Error)
	rule := coupon.Coupon{Code: "JERSEY", Type: "fixed", Currency: "USD", ValueMinor: 2000, ApplicableProducts: fmt.Sprintf("[%d]", item.ID), Enabled: true, UsageLimit: 1, StartDate: time.Now().Add(-time.Hour), EndDate: time.Now().Add(time.Hour)}
	require.NoError(t, db.Create(&rule).Error)
	products := repository.NewProductRepository(db)
	handler := NewHandler(service.NewCheckoutService(products, repository.NewCouponRepository(db), nil, nil), service.NewCartService(repository.NewCartRepository(db), products))
	router := gin.New()
	router.POST("/marketing/coupons/validate", func(c *gin.Context) { c.Set("user_id", userID); handler.ValidateCouponForCurrentCart(c) })
	validateCouponPreview := func(body string) *httptest.ResponseRecorder {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/marketing/coupons/validate", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		return recorder
	}
	require.Equal(t, http.StatusBadRequest, validateCouponPreview(`{"code":"JERSEY","amount_minor":99999}`).Code)
	response := validateCouponPreview(`{"code":"JERSEY","currency":"USD","amount_minor":99999}`)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	var preview service.CartCouponPreview
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &preview))
	require.EqualValues(t, 1010, preview.DiscountMinor)
	require.Equal(t, "USD", preview.Currency)
	require.Equal(t, rule.ID, preview.Coupon.ID)
	require.Equal(t, http.StatusBadRequest, validateCouponPreview(`{"code":"JERSEY","currency":"EUR"}`).Code) // No exchange rate configured.
	require.NoError(t, db.Model(&rule).UpdateColumn("applicable_products", "[999]").Error)
	require.Equal(t, http.StatusBadRequest, validateCouponPreview(`{"code":"JERSEY","currency":"USD","items":[{"product_id":999}]}`).Code)
	var receipts int64
	require.NoError(t, db.Model(&coupon.CouponUsage{}).Count(&receipts).Error)
	require.Zero(t, receipts)
}
