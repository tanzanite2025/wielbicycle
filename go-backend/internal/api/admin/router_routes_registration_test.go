package admin

import (
	"fmt"
	"testing"

	"commerce-platform/internal/api/middleware"

	"github.com/gin-gonic/gin"
)

func TestAdminRouteRegistrationHasNoDuplicateRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	admin := router.Group("/api/admin")
	admin.Use(middleware.CSRFProtection(nil))

	assertNoPanic(t, func() {
		registerPublicAdminRoutes(admin, nil, nil, nil, nil)

		authenticated := admin.Group("")
		authenticated.Use(middleware.AuthMiddleware(nil), middleware.RequireBackofficeAccess())

		storefrontGroup := authenticated.Group("/storefront")
		{
			marketGroup := storefrontGroup.Group("/markets")
			marketGroup.GET("", noopHandler)
			marketGroup.GET("/options", noopHandler)
			marketGroup.GET("/:id", noopHandler)
			marketGroup.POST("", noopHandler)
			marketGroup.PUT("/:id", noopHandler)
			marketGroup.DELETE("/:id", noopHandler)
		}

		registerAuthenticatedCoreRoutes(authenticated, nil, nil, nil, nil)
		registerProductRoutes(authenticated, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		registerIntegrationRoutes(authenticated, nil, nil)
		registerMediaAndPreflightRoutes(authenticated, nil, nil, nil, nil, nil)
		registerCommerceRoutes(authenticated, nil, nil, nil, nil, nil, nil, nil, nil)
		registerContentRoutes(authenticated, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		registerEditableStorefrontPolicyRoutes(authenticated, "/content/warranty-coverage-policy", nil, nil, nil)
		registerEditableStorefrontPolicyRoutes(authenticated, "/content/accidental-damage-crash-replacement-policy", nil, nil, nil)
		registerBusinessRoutes(authenticated, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		registerSystemRoutes(authenticated, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		registerOperationsRoutes(authenticated, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	})

	seen := make(map[string]struct{}, len(router.Routes()))
	for _, route := range router.Routes() {
		key := route.Method + " " + route.Path
		if _, exists := seen[key]; exists {
			t.Fatalf("duplicate route registered: %s", key)
		}
		seen[key] = struct{}{}
	}
	for _, requiredRoute := range []string{
		"GET /api/admin/services/github/repository-bindings/:binding_id/local-diff",
		"POST /api/admin/services/github/repository-bindings/:binding_id/local-push",
		"GET /api/admin/shipping/tax-rates/rules",
		"POST /api/admin/shipping/tax-rates/rules",
		"PUT /api/admin/shipping/tax-rates/rules/:id",
		"DELETE /api/admin/shipping/tax-rates/rules/:id",
		"GET /api/admin/content/warranty-coverage-policy",
		"PUT /api/admin/content/warranty-coverage-policy",
		"GET /api/admin/content/accidental-damage-crash-replacement-policy",
		"PUT /api/admin/content/accidental-damage-crash-replacement-policy",
		"POST /api/admin/content/accidental-damage-crash-replacement-policy/translation-preview",
		"POST /api/admin/content/accidental-damage-crash-replacement-policy/assets",
	} {
		if _, exists := seen[requiredRoute]; !exists {
			t.Errorf("required admin route is not registered: %s", requiredRoute)
		}
	}
	for _, removedWorkflowRoute := range []string{
		"GET /api/admin/ops/deployments/preflight-overview",
		"GET /api/admin/ops/deployments/preflight",
		"GET /api/admin/ops/workflows",
		"POST /api/admin/ops/workflows",
		"POST /api/admin/ops/workflows/:id/execute",
		"POST /api/admin/ops/workflows/:id/rollback",
		"GET /api/admin/ops/projects/:id/preflight",
	} {
		if _, exists := seen[removedWorkflowRoute]; exists {
			t.Errorf("removed deployment workflow route remains registered: %s", removedWorkflowRoute)
		}
	}
}

func noopHandler(c *gin.Context) {}

func assertNoPanic(t *testing.T, fn func()) {
	t.Helper()

	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("route registration panicked: %s", fmt.Sprint(recovered))
		}
	}()

	fn()
}
