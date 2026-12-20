package checkout

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/domain/shipping"
	"commerce-platform/internal/domain/taxrate"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"
)

func TestCheckoutHTTPQuotesProductAdditionUsingCatalogAmountsAndLeavesTheCartEmpty(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&product.Product{}, &product.ProductVariant{}, &product.ProductMedia{}, &product.Cart{}, &product.CartItem{},
		&shipping.ShippingTemplate{}, &shipping.ShippingRule{}, &shipping.PackagingRule{}, &shipping.PackagingRuleApply{}, &shipping.QuoteSnapshot{}, &taxrate.TaxRate{}))
	template := shipping.ShippingTemplate{Name: "Small parcel", Type: "quantity", Currency: "USD", Enabled: true, CountryCodes: `["US"]`, DefaultFeeMinor: 599}
	require.NoError(t, db.Create(&template).Error)
	record := product.Product{Name: "Spokes", Slug: "spokes", SKU: "SPOKES", Currency: "USD", Status: "active", ShippingTemplateID: &template.ID}
	require.NoError(t, db.Create(&record).Error)
	variant := product.ProductVariant{ProductID: record.ID, SKU: "SPOKES", IsActive: true, IsDefault: true, Currency: "USD", PriceMinor: 1000, Weight: 100, Stock: 4}
	require.NoError(t, db.Create(&variant).Error)
	require.NoError(t, db.Create(&taxrate.TaxRate{Name: "US", Country: "US", RateDecimal: "0", Enabled: true}).Error)
	products := repository.NewProductRepository(db)
	carts := service.NewCartService(repository.NewCartRepository(db), products)
	handler := NewHandler(service.NewCheckoutService(products, nil, service.NewTaxRateService(repository.NewTaxRateRepository(db)), nil,
		service.NewShippingService(repository.NewShippingRepository(db), products)), carts)
	router := gin.New()
	router.POST("/checkout/quote", func(c *gin.Context) { c.Set("user_id", uint(42)); handler.Quote(c) })
	postQuote := func(body string) *httptest.ResponseRecorder {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/checkout/quote", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}
	request := fmt.Sprintf(`{"shipping_address":{"country":"US"},"preview_product_addition":{"product_id":%d,"quantity":2,"price_minor":1,"shipping_template_id":9999}}`, record.ID)
	response := postQuote(request)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	var envelope struct {
		Data service.CheckoutQuote `json:"data"`
	}
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &envelope))
	require.EqualValues(t, 599, envelope.Data.ShippingFeeMinor)
	require.EqualValues(t, 2599, envelope.Data.TotalMinor)
	require.NotEmpty(t, envelope.Data.ShippingQuote.ID)
	response = postQuote(strings.Replace(request, `"country":"US"`, `"country":"CA"`, 1))
	require.Equal(t, http.StatusUnprocessableEntity, response.Code)
	require.Contains(t, response.Body.String(), "country_not_supported")
	response = postQuote(`{"shipping_address":{"country":"US"}}`)
	require.Equal(t, http.StatusBadRequest, response.Code)
	require.Contains(t, response.Body.String(), "Cart is empty")
	var count int64
	require.NoError(t, db.Model(&product.CartItem{}).Count(&count).Error)
	require.Zero(t, count)
}
