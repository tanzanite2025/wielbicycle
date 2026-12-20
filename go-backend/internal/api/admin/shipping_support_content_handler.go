package admin

import (
	"net/http"
	"strings"

	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type ShippingSupportContentHandler struct {
	contentService *service.ShippingSupportContentService
}

func NewShippingSupportContentHandler(contentService *service.ShippingSupportContentService) *ShippingSupportContentHandler {
	return &ShippingSupportContentHandler{contentService: contentService}
}

func (h *ShippingSupportContentHandler) Get(c *gin.Context) {
	if h == nil || h.contentService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "shipping support content service unavailable"})
		return
	}
	result, err := h.contentService.Get(c.DefaultQuery("locale", "en"), false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ShippingSupportContentHandler) Update(c *gin.Context) {
	if h == nil || h.contentService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "shipping support content service unavailable"})
		return
	}
	var request struct {
		Locale  string                         `json:"locale"`
		Content service.ShippingSupportContent `json:"content"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.contentService.Update(strings.TrimSpace(request.Locale), request.Content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}
