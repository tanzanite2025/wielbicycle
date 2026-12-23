package admin

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type FAQHandler struct {
	faqService *service.FAQService
}

func NewFAQHandler(faqService *service.FAQService) *FAQHandler {
	return &FAQHandler{faqService: faqService}
}

// SyncRoutes refreshes FAQ pages directly from the current storefront manifest.
func (h *FAQHandler) SyncRoutes(c *gin.Context) {
	ctx := context.Background()
	if c != nil && c.Request != nil {
		ctx = c.Request.Context()
	}
	summary, err := h.faqService.SyncStorefrontRoutes(ctx)
	if errors.Is(err, service.ErrFrontendMaintainedFAQDirectoryMismatch) {
		c.JSON(http.StatusConflict, gin.H{"code": "faq_directory_mismatch", "error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": summary})
}

func isFAQValidationError(err error) bool {
	message := err.Error()
	return errors.Is(err, service.ErrUnsupportedLocale) ||
		errors.Is(err, service.ErrFAQPageRouteNotCurrent) ||
		errors.Is(err, service.ErrFAQMediaReferenceInvalid) ||
		errors.Is(err, service.ErrFAQLocaleImmutable) ||
		strings.Contains(message, "required") ||
		strings.Contains(message, "does not exist") ||
		strings.Contains(message, "must be created") ||
		strings.Contains(message, "hidden") ||
		strings.Contains(message, "answer image")
}
