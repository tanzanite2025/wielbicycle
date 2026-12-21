package checkout

import (
	"net/http"
	"strconv"
	"strings"

	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/checkoutaddress"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListCartShippingDestinations(c *gin.Context) {
	userID := c.GetUint("user_id")
	if userID == 0 {
		apierror.RespondUnauthorized(c)
		return
	}
	var previewID uint64
	if value := c.Query("preview_product_id"); value != "" {
		parsed, err := strconv.ParseUint(value, 10, 32)
		if err != nil || parsed == 0 {
			apierror.RespondBadRequest(c, "invalid product")
			return
		}
		previewID = parsed
	}
	sessionID, _ := c.Cookie("session_id")
	summary, err := h.cartService.GetCartSummary(&userID, sessionID)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	coverage, err := h.checkoutService.ListCartCheckoutDestinationCoverage(c.Request.Context(), summary.Items, uint(previewID))
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	response.Success(c, coverage)
}

func (h *Handler) ListCheckoutCitySuggestions(c *gin.Context) {
	cities, err := checkoutaddress.CheckoutCitySuggestions(strings.ToUpper(c.Query("country")), strings.ToUpper(c.Query("state")), c.Query("q"))
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	response.Success(c, cities)
}

func (h *Handler) SubmitShippingDestinationRequest(repo *repository.OutboxRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetUint("user_id")
		if userID == 0 {
			apierror.RespondUnauthorized(c)
			return
		}
		var input service.CheckoutShippingDestinationRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			apierror.RespondValidationError(c, err.Error())
			return
		}
		sessionID, _ := c.Cookie("session_id")
		summary, err := h.cartService.GetCartSummary(&userID, sessionID)
		if err != nil {
			apierror.RespondInternalError(c, err)
			return
		}
		if err := service.QueueCheckoutShippingDestinationRequest(c.Request.Context(), repo, userID, input, summary.Items); err != nil {
			apierror.RespondInternalError(c, err)
			return
		}
		c.JSON(http.StatusAccepted, gin.H{"request_id": input.RequestID})
	}
}
