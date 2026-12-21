package checkout

import (
	"errors"
	"net/http"
	"strings"

	"commerce-platform/internal/domain/order"
	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	checkoutService *service.CheckoutService
	cartService     *service.CartService
}

func NewHandler(checkoutService *service.CheckoutService, cartService *service.CartService) *Handler {
	return &Handler{
		checkoutService: checkoutService,
		cartService:     cartService,
	}
}

type QuoteRequest struct {
	PreviewProductAddition *service.SyncCartItemReq `json:"preview_product_addition,omitempty"`
	ShippingAddress        AddressRequest           `json:"shipping_address"`
	DisplayCurrency        string                   `json:"display_currency"`
	PaymentMethod          string                   `json:"payment_method"`
	ShippingQuoteID        string                   `json:"shipping_quote_id"`
	SelectedQuotePlanID    string                   `json:"selected_quote_plan_id"`
	CouponCode             string                   `json:"coupon_code"`
}

type AddressRequest struct {
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Company    string `json:"company"`
	Address1   string `json:"address1"`
	Address2   string `json:"address2"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
}

func (h *Handler) ValidateCouponForCurrentCart(c *gin.Context) {
	userID := c.GetUint("user_id")
	if userID == 0 {
		apierror.RespondUnauthorized(c)
		return
	}
	var req struct {
		Code     string `json:"code" binding:"required"`
		Currency string `json:"currency" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.RespondValidationError(c, err.Error())
		return
	}
	sessionID, _ := c.Cookie("session_id")
	cart, err := h.cartService.GetCartSummary(&userID, sessionID)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	preview, err := h.checkoutService.PreviewCouponForCheckoutCart(service.CheckoutQuoteInput{
		UserID: userID, Items: cart.Items, CouponCode: req.Code, DisplayCurrency: req.Currency,
	})
	if err != nil {
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, preview)
}

func (h *Handler) Quote(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		apierror.RespondUnauthorized(c)
		return
	}
	userID := userIDValue.(uint)

	var req QuoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.RespondValidationError(c, err.Error())
		return
	}

	sessionID, _ := c.Cookie("session_id")
	summary, err := h.cartService.GetCartSummary(&userID, sessionID)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	cartItems := summary.Items
	if req.PreviewProductAddition != nil {
		cartItems, err = h.cartService.PreviewCartItemsAfterProductAddition(cartItems, *req.PreviewProductAddition)
		if err != nil {
			apierror.RespondBadRequest(c, err.Error())
			return
		}
	}
	if len(cartItems) == 0 {
		apierror.RespondBadRequest(c, "Cart is empty")
		return
	}

	quote, err := h.checkoutService.Quote(service.CheckoutQuoteInput{
		UserID:              userID,
		Items:               cartItems,
		ShippingAddress:     toOrderAddress(req.ShippingAddress),
		DisplayCurrency:     req.DisplayCurrency,
		PaymentMethod:       req.PaymentMethod,
		ShippingQuoteID:     req.ShippingQuoteID,
		SelectedQuotePlanID: req.SelectedQuotePlanID,
		CouponCode:          req.CouponCode,
	})
	if err != nil {
		if errors.Is(err, service.ErrProductConfigurationPriceChanged) {
			apierror.RespondError(c, http.StatusConflict, "product_configuration_price_changed", err.Error())
			return
		}
		if errors.Is(err, service.ErrProductConfigurationConflict) || errors.Is(err, service.ErrProductConfigurationRequired) {
			apierror.RespondError(c, http.StatusConflict, "product_configuration_conflict", err.Error())
			return
		}
		if errors.Is(err, service.ErrCountryNotSupported) {
			apierror.RespondError(c, http.StatusUnprocessableEntity, "country_not_supported", err.Error())
			return
		}
		if errors.Is(err, service.ErrShippingQuoteExpired) || errors.Is(err, service.ErrShippingQuoteStale) {
			apierror.RespondError(c, http.StatusConflict, "shipping_quote_stale", err.Error())
			return
		}
		if errors.Is(err, service.ErrShippingQuotePlanUnavailable) {
			apierror.RespondError(c, http.StatusUnprocessableEntity, "shipping_quote_plan_unavailable", err.Error())
			return
		}
		if errors.Is(err, service.ErrShippingRateConfigurationInvalid) {
			apierror.RespondInternalError(c, err)
			return
		}
		if strings.Contains(err.Error(), "exchange rate unavailable") {
			apierror.RespondError(c, http.StatusUnprocessableEntity, "exchange_rate_unavailable", err.Error())
			return
		}
		if errors.Is(err, service.ErrShippingRateUnavailable) {
			apierror.RespondError(c, http.StatusUnprocessableEntity, "shipping_rate_unavailable", err.Error())
			return
		}
		if errors.Is(err, service.ErrTaxRateUnavailable) {
			apierror.RespondError(c, http.StatusUnprocessableEntity, "tax_rate_unavailable", err.Error())
			return
		}
		apierror.RespondBadRequest(c, err.Error())
		return
	}

	response.Success(c, quote)
}

func toOrderAddress(req AddressRequest) order.Address {
	return order.Address{
		FirstName:  req.FirstName,
		LastName:   req.LastName,
		Company:    req.Company,
		Address1:   req.Address1,
		Address2:   req.Address2,
		City:       req.City,
		State:      req.State,
		PostalCode: req.PostalCode,
		Country:    req.Country,
		Phone:      req.Phone,
		Email:      req.Email,
	}
}
