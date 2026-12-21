package checkout

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/domain/shipping"
	"commerce-platform/internal/domain/taxrate"
	"commerce-platform/internal/pkg/email"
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

	t.Run("product preview lists matching destinations without adding the item", func(t *testing.T) {
		router.GET("/checkout/shipping-destinations", func(c *gin.Context) { c.Set("user_id", uint(42)); handler.ListCartShippingDestinations(c) })
		recorder := httptest.NewRecorder()
		path := fmt.Sprintf("/checkout/shipping-destinations?preview_product_id=%d", record.ID)
		router.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Contains(t, recorder.Body.String(), `"country":"US"`)
		require.NotContains(t, recorder.Body.String(), "postal")
	})
	t.Run("city suggestions return only names", func(t *testing.T) {
		router.GET("/checkout/city-suggestions", handler.ListCheckoutCitySuggestions)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/checkout/city-suggestions?country=JP&state=13&q=Adachi", nil))
		require.Equal(t, http.StatusOK, recorder.Code)
		var result struct{ Data []string }
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &result))
		require.Equal(t, []string{"Adachi Ku"}, result.Data)
	})
	t.Run("repeating a destination request delivers one support email with the current cart", func(t *testing.T) {
		require.NoError(t, db.AutoMigrate(&outbox.Event{}, &setting.Setting{}))
		userID := uint(42)
		cart := product.Cart{UserID: &userID}
		require.NoError(t, db.Create(&cart).Error)
		item := product.CartItem{CartID: cart.ID, ProductID: record.ID, VariantID: &variant.ID, Quantity: 2, Currency: "USD", PriceMinor: variant.PriceMinor}
		require.NoError(t, db.Create(&item).Error)
		queue := repository.NewOutboxRepository(db)
		submit := handler.SubmitShippingDestinationRequest(queue)
		router.POST("/checkout/shipping-destination-requests", func(c *gin.Context) { c.Set("user_id", uint(42)); submit(c) })
		for range 2 {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/checkout/shipping-destination-requests", strings.NewReader(`{"country":"CA","city":"Toronto","reply_email":"buyer@example.test","request_id":"40c3331d-2f9f-45ea-9f4d-716e87523506"}`))
			request.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(recorder, request)
			require.Equal(t, http.StatusAccepted, recorder.Code, recorder.Body.String())
		}
		require.NoError(t, db.Model(&outbox.Event{}).Count(&count).Error)
		require.EqualValues(t, 1, count)

		site := service.NewSettingService(repository.NewSettingRepository(db), nil, 0)
		require.NoError(t, site.BatchSet([]setting.Setting{{Key: "contact_email", Value: "support@example.test", Type: "string", Locale: "en", Group: "site", IsPublic: true}}))
		port, mailbox := startCheckoutDestinationRequestTestMailbox(t)
		sender, err := email.NewEmailService(&email.SMTPConfig{Host: "127.0.0.1", Port: port, From: "shop@example.test", EncryptionType: "none", Timeout: 5 * time.Second})
		require.NoError(t, err)
		worker := service.NewOutboxService(queue)
		worker.RegisterHandler(service.CheckoutShippingDestinationEmailRequested, service.NewCheckoutShippingDestinationEmailDeliveryHandler(site, sender))
		dispatched, err := worker.ProcessPending(t.Context(), time.Now().Add(time.Second), 10)
		require.NoError(t, err)
		require.Equal(t, 1, dispatched.Processed)
		var message receivedCheckoutSupportEmail
		select {
		case message = <-mailbox:
		case <-time.After(5 * time.Second):
			t.Fatal("the local SMTP mailbox did not receive the support request")
		}
		require.Equal(t, "<support@example.test>", message.recipient)
		for _, expected := range []string{"Subject: Shipping destination coverage request", "Country: CA", "City: Toronto", "Reply to: buyer@example.test", "Spokes (SPOKES) × 2", "40c3331d-2f9f-45ea-9f4d-716e87523506"} {
			require.Contains(t, message.message, expected)
		}
	})
}
