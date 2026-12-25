package content

import (
	"net/http"

	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ConfigureWarrantyCoveragePolicyService(policyService *service.EditableStorefrontPolicyService) {
	h.warrantyCoveragePolicyService = policyService
}

func (h *Handler) GetWarrantyCoveragePolicy(c *gin.Context) {
	c.Header("Cache-Control", "no-store, max-age=0")
	result, err := h.warrantyCoveragePolicyService.GetPublic(c.DefaultQuery("locale", "en"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load warranty coverage policy"})
		return
	}
	c.JSON(http.StatusOK, h.publicStorefrontPolicy(result))
}
