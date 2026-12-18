package admin

import (
	"commerce-platform/internal/api/middleware"
	"commerce-platform/internal/domain/auth"

	"github.com/gin-gonic/gin"
)

func registerDownloadDocumentRoutes(authenticated *gin.RouterGroup, handler *DownloadDocumentHandler) {
	group := authenticated.Group("/content/downloads")
	group.Use(middleware.RequirePermission(auth.PermContentView))
	{
		group.GET("", handler.List)
		group.GET("/:id", handler.Get)
		group.POST("", middleware.RequirePermission(auth.PermContentCreate), handler.Create)
		group.PUT("/:id", middleware.RequirePermission(auth.PermContentEdit), handler.Update)
		group.PATCH("/:id/status", middleware.RequirePermission(auth.PermContentEdit), handler.UpdateStatus)
		group.DELETE("/:id", middleware.RequirePermission(auth.PermContentDelete), handler.Delete)
	}
}
