package content

import (
	"commerce-platform/internal/api/v1/publicmedia"
	"commerce-platform/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetRefundCancellationPolicy(c *gin.Context) {
	c.Header("Cache-Control", "no-store, max-age=0")
	if h.refundCancellationPolicyService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "refund and cancellation policy service unavailable"})
		return
	}

	result, err := h.refundCancellationPolicyService.GetPublic(c.DefaultQuery("locale", "en"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, h.publicStorefrontPolicy(result))
}

func (h *Handler) publicStorefrontPolicy(result service.RefundCancellationPolicyResult) service.RefundCancellationPolicyResult {
	result.Policy.Intro = storefrontPolicyRichTextWithPublicMediaURLs(h.mediaService, result.Policy.Intro)
	for index := range result.Policy.Sections {
		section := &result.Policy.Sections[index]
		section.Body = storefrontPolicyRichTextWithPublicMediaURLs(h.mediaService, section.Body)
		if section.Image == nil {
			continue
		}
		image := *section.Image
		image.URL = publicmedia.URL(h.mediaService, image.URL)
		section.Image = &image
	}
	return result
}
