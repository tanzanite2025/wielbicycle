package content

import (
	"net/http"

	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ConfigureAccidentalDamageCrashReplacementPolicyService(policyService *service.EditableStorefrontPolicyService) {
	h.crashReplacementPolicyService = policyService
}

func (h *Handler) GetAccidentalDamageCrashReplacementPolicy(c *gin.Context) {
	c.Header("Cache-Control", "no-store, max-age=0")
	result, err := h.crashReplacementPolicyService.GetPublic(c.DefaultQuery("locale", "en"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load accidental damage and crash replacement policy"})
		return
	}
	c.JSON(http.StatusOK, h.publicStorefrontPolicy(result))
}
