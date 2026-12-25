package admin

import (
	"errors"
	"net/http"
	"strings"

	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type ShippingSupportContentHandler struct {
	contentService      *service.ShippingSupportContentService
	translationProvider translation.BatchTextTranslationProvider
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

func (h *ShippingSupportContentHandler) UpdateTab(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var request struct {
		Locale          string  `json:"locale"`
		HTML            *string `json:"html"`
		ExpectedVersion *string `json:"expected_version"`
	}
	if c.ShouldBindJSON(&request) != nil || request.HTML == nil || request.ExpectedVersion == nil {
		apierror.RespondBadRequest(c, "Invalid shipping support tab update")
		return
	}
	result, err := h.contentService.UpdateShippingSupportTab(request.Locale, service.ShippingSupportContentTab(c.Param("tab")), *request.HTML, *request.ExpectedVersion)
	if errors.Is(err, repository.ErrSettingVersionChanged) {
		apierror.RespondConflict(c, "The selected shipping support tab changed after it was loaded")
		return
	}
	if err != nil {
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ShippingSupportContentHandler) PreviewTabTranslation(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var request service.ShippingSupportTabTranslationRequest
	if c.ShouldBindJSON(&request) != nil {
		apierror.RespondBadRequest(c, "Invalid shipping support tab translation request")
		return
	}
	result, err := h.contentService.PreviewShippingSupportTabTranslation(c.Request.Context(), h.translationProvider, request)
	if err != nil {
		var providerError translation.TranslationProviderError
		switch {
		case errors.Is(err, service.ErrInvalidShippingSupportTabTranslation):
			apierror.RespondBadRequest(c, err.Error())
		case errors.Is(err, service.ErrHomeSEOTranslationProviderUnavailable):
			apierror.RespondError(c, http.StatusServiceUnavailable, "translation_unavailable", "Translation provider is unavailable")
		case errors.Is(err, translation.ErrMalformedVolcengineAccessKeyID), errors.Is(err, translation.ErrMalformedVolcengineSecretAccessKey):
			apierror.RespondError(c, http.StatusBadGateway, "translation_credentials_invalid", "Check the Volcengine translation credentials")
		case errors.As(err, &providerError):
			apierror.RespondError(c, http.StatusBadGateway, string(providerError.Kind), providerError.Message)
		default:
			apierror.RespondError(c, http.StatusBadGateway, "translation_failed", "Could not generate a complete shipping support tab translation")
		}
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
