package admin

import (
	"errors"
	"net/http"
	"strings"

	refundcancellationdomain "commerce-platform/internal/domain/refundcancellation"
	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type RefundCancellationPolicyHandler struct {
	policyService          *service.EditableStorefrontPolicyService
	translationProvider    translation.BatchTextTranslationProvider
	requireExpectedVersion bool
}

func NewRefundCancellationPolicyHandler(policyService *service.RefundCancellationPolicyService) *RefundCancellationPolicyHandler {
	if policyService == nil {
		return &RefundCancellationPolicyHandler{}
	}
	return &RefundCancellationPolicyHandler{policyService: policyService.EditableStorefrontPolicyService}
}

func (h *RefundCancellationPolicyHandler) PreviewTranslation(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var request service.RefundCancellationPolicyTranslationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		apierror.RespondBadRequest(c, "Invalid policy translation request")
		return
	}
	result, err := h.policyService.PreviewStorefrontPolicyTranslation(c.Request.Context(), h.translationProvider, request)
	if err != nil {
		var providerError translation.TranslationProviderError
		switch {
		case errors.Is(err, service.ErrInvalidRefundPolicyTranslation):
			apierror.RespondBadRequest(c, err.Error())
		case errors.Is(err, service.ErrRefundPolicyTranslationUnavailable), errors.Is(err, service.ErrHomeSEOTranslationProviderUnavailable):
			apierror.RespondError(c, http.StatusServiceUnavailable, "translation_unavailable", "Translation provider is unavailable")
		case errors.Is(err, translation.ErrMalformedVolcengineAccessKeyID), errors.Is(err, translation.ErrMalformedVolcengineSecretAccessKey):
			apierror.RespondError(c, http.StatusBadGateway, "translation_credentials_invalid", "Check the Volcengine translation credentials")
		case errors.As(err, &providerError):
			apierror.RespondError(c, http.StatusBadGateway, string(providerError.Kind), providerError.Message)
		default:
			apierror.RespondError(c, http.StatusBadGateway, "translation_failed", "Could not generate a complete policy translation")
		}
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *RefundCancellationPolicyHandler) Get(c *gin.Context) {
	if h == nil || h.policyService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "refund and cancellation policy service unavailable"})
		return
	}
	result, err := h.policyService.GetAdmin(c.DefaultQuery("locale", "en"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *RefundCancellationPolicyHandler) GetPublicationStatus(c *gin.Context) {
	locales, err := h.policyService.ListPublishedPolicyTargetLocales(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load refund and cancellation policy publication status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"published_locales": locales})
}

func (h *RefundCancellationPolicyHandler) Update(c *gin.Context) {
	if h == nil || h.policyService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "refund and cancellation policy service unavailable"})
		return
	}

	var request struct {
		Locale          string                          `json:"locale"`
		Policy          refundcancellationdomain.Policy `json:"policy"`
		ExpectedVersion *string                         `json:"expected_version"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var expectedVersion []string
	if request.ExpectedVersion != nil {
		expectedVersion = append(expectedVersion, *request.ExpectedVersion)
	} else if h.requireExpectedVersion {
		apierror.RespondBadRequest(c, "The policy version is required to save")
		return
	}
	result, err := h.policyService.Update(strings.TrimSpace(request.Locale), request.Policy, expectedVersion...)
	if errors.Is(err, repository.ErrSettingVersionChanged) {
		apierror.RespondConflict(c, "The target policy changed after it was loaded")
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}
