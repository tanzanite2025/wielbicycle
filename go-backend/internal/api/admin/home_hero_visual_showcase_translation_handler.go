package admin

import (
	"errors"
	"net/http"

	"commerce-platform/internal/domain/homevisualtile"
	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

func (h *HomeVisualTileHandler) PreviewHomeHeroCardTranslations(c *gin.Context) {
	if c.Param("showcase_key") != service.HomeHeroVisualShowcaseTileSetKey {
		respondVisualShowcaseError(c, service.ErrHomeVisualTileCollectionUnsupported)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var request service.HomeHeroTranslationPreviewRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		apierror.RespondBadRequest(c, "Invalid homepage visual showcase translation request")
		return
	}
	rows, err := h.HomeVisualTileService.PreviewHomeHeroCardTranslations(c.Request.Context(), h.homeHeroTranslationProvider, request)
	if err != nil {
		var providerError translation.TranslationProviderError
		switch {
		case errors.Is(err, service.ErrInvalidHomeHeroTranslation):
			apierror.RespondBadRequest(c, err.Error())
		case errors.Is(err, service.ErrHomeHeroTranslationProviderUnavailable), errors.Is(err, service.ErrHomeSEOTranslationProviderUnavailable):
			apierror.RespondError(c, http.StatusServiceUnavailable, "translation_unavailable", "Translation provider is unavailable")
		case errors.Is(err, translation.ErrMalformedVolcengineAccessKeyID), errors.Is(err, translation.ErrMalformedVolcengineSecretAccessKey):
			apierror.RespondError(c, http.StatusBadGateway, "translation_credentials_invalid", "Check the Volcengine translation credentials")
		case errors.As(err, &providerError):
			apierror.RespondError(c, http.StatusBadGateway, string(providerError.Kind), providerError.Message)
		default:
			apierror.RespondError(c, http.StatusBadGateway, "translation_failed", "Could not generate the translation preview")
		}
		return
	}
	response.Success(c, rows)
}

func (h *HomeVisualTileHandler) SaveReviewedHomeHeroCardTranslations(c *gin.Context) {
	if c.Param("showcase_key") != service.HomeHeroVisualShowcaseTileSetKey {
		respondVisualShowcaseError(c, service.ErrHomeVisualTileCollectionUnsupported)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<20)
	var request struct {
		Changes []homevisualtile.VisualShowcaseCardTranslationChange `json:"changes"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		apierror.RespondBadRequest(c, "Invalid homepage visual showcase translations")
		return
	}
	if err := h.HomeVisualTileService.SaveReviewedHomeHeroCardTranslations(c.Request.Context(), request.Changes); err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidHomeHeroTranslation):
			apierror.RespondBadRequest(c, err.Error())
		case errors.Is(err, repository.ErrVisualShowcaseTranslationReviewStale):
			apierror.RespondError(c, http.StatusConflict, "translation_review_stale", "The source image or target card has changed since review")
		case errors.Is(err, repository.ErrVisualShowcaseTranslationSourceImageUnsaved):
			apierror.RespondError(c, http.StatusConflict, "translation_source_image_unsaved", "Save the source image before saving translations")
		default:
			respondVisualShowcaseError(c, err)
		}
		return
	}
	response.Success(c, gin.H{"saved_count": len(request.Changes)})
}
