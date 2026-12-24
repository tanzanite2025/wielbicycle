package seo

import (
	"errors"
	"net/http"

	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

func (h *HomeHandler) PreviewHomeSEOTranslations(c *gin.Context) {
	var request service.HomeSEOTranslationPreviewRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid SEO translation preview request"})
		return
	}
	rows, err := h.translationPreview.PreviewHomeSEOTranslations(c.Request.Context(), request)
	var providerError translation.TranslationProviderError
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"data": rows})
	case errors.Is(err, service.ErrInvalidSEOSettings):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrHomeSEOTranslationProviderUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "SEO 翻译服务尚未配置"})
	case errors.Is(err, translation.ErrMalformedVolcengineAccessKeyID), errors.Is(err, translation.ErrMalformedVolcengineSecretAccessKey):
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error(), "error_kind": translation.TranslationProviderErrorKindAuthentication})
	case errors.As(err, &providerError):
		message := "翻译服务未能生成完整译文，请稍后重试"
		switch providerError.Kind {
		case translation.TranslationProviderErrorKindAuthentication:
			message = "翻译服务未通过身份验证，请核对同一组 Access Key ID 和 Secret Access Key 及其机器翻译权限"
			if providerError.ProviderErrorCode == "InvalidAuthorization" {
				message = "火山引擎无法解析请求的签名格式，请核对服务中心的 Access Key ID 是否完整且只包含密钥 ID"
			}
		case translation.TranslationProviderErrorKindRateLimited:
			message = "翻译请求达到服务商频率限制，请稍后重试"
		case translation.TranslationProviderErrorKindInvalidInput:
			message = "翻译服务拒绝了文本或目标语言"
		case translation.TranslationProviderErrorKindTimeout:
			message = "翻译服务响应超时，请重试"
		case translation.TranslationProviderErrorKindNetwork:
			message = "后台无法连接翻译服务，请检查服务器网络"
		}
		if providerError.ProviderErrorCode != "" {
			message += "（服务商错误码 " + providerError.ProviderErrorCode + "）"
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": message, "error_kind": providerError.Kind})
	default:
		c.JSON(http.StatusBadGateway, gin.H{"error": "翻译服务未返回完整预览，请重试"})
	}
}
