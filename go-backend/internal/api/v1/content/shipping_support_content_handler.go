package content

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetShippingSupportContent(c *gin.Context) {
	if h.shippingSupportContentService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "shipping support content service unavailable"})
		return
	}
	result, err := h.shippingSupportContentService.Get(c.DefaultQuery("locale", "en"), true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}
