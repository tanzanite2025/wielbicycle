package admin

import (
	"commerce-platform/internal/api/middleware"
	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

func registerEditableStorefrontPolicyRoutes(authenticated *gin.RouterGroup, policyPath string, policyService *service.EditableStorefrontPolicyService, translationProvider translation.BatchTextTranslationProvider, mediaHandler *MediaHandler) {
	policyHandler := &RefundCancellationPolicyHandler{
		policyService:          policyService,
		translationProvider:    translationProvider,
		requireExpectedVersion: true,
	}
	policyRoutes := authenticated.Group(policyPath, middleware.RequirePermission(auth.PermContentView))
	policyRoutes.GET("", policyHandler.Get)
	policyRoutes.GET("/publication-status", policyHandler.GetPublicationStatus)
	policyRoutes.POST("/translation-preview", middleware.RequirePermission(auth.PermContentEdit), policyHandler.PreviewTranslation)
	policyRoutes.PUT("", middleware.RequirePermission(auth.PermContentEdit), policyHandler.Update)
	policyRoutes.POST("/assets", middleware.RequirePermission(auth.PermContentEdit), middleware.RateLimitByUserPerMinute(3, 2), mediaHandler.UploadRefundCancellationPolicyImage)
}
