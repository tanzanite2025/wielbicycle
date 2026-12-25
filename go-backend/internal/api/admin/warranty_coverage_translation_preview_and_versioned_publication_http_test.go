package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	publiccontent "commerce-platform/internal/api/v1/content"
	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type warrantyCoverageTranslationHTTPTestProvider struct {
	requests []translation.BatchTextTranslationRequest
}

func (provider *warrantyCoverageTranslationHTTPTestProvider) TranslateTextsToLocales(_ context.Context, request translation.BatchTextTranslationRequest) (map[string][]string, error) {
	provider.requests = append(provider.requests, request)
	return map[string][]string{"fr": {"Conditions de garantie"}}, nil
}

func TestWarrantyCoverageTranslationHTTPOnlyPublishesAfterVersionedSave(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&setting.Setting{}))
	policyService := service.NewWarrantyCoveragePolicyService(repository.NewSettingRepository(db))
	provider := &warrantyCoverageTranslationHTTPTestProvider{}
	router := gin.New()
	adminGroup := router.Group("/api/admin", func(c *gin.Context) { c.Set("user_role", c.GetHeader("Test-Role")) })
	const policyPath = "/content/warranty-coverage-policy"
	registerEditableStorefrontPolicyRoutes(adminGroup, policyPath, policyService, provider, &MediaHandler{})
	publicHandler := publiccontent.NewHandler(nil, nil)
	publicHandler.ConfigureWarrantyCoveragePolicyService(policyService)
	router.GET("/api/v1"+policyPath, publicHandler.GetWarrantyCoveragePolicy)

	sendRequest := func(method, path, role, body string, status int, result any) {
		t.Helper()
		request := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Test-Role", role)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		require.Equal(t, status, response.Code, response.Body.String())
		if strings.HasPrefix(path, "/api/v1/") {
			require.Contains(t, response.Header().Get("Cache-Control"), "no-store")
		}
		if result != nil {
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), result))
		}
	}
	const previewPath = "/api/admin" + policyPath + "/translation-preview"
	const previewRequest = `{"source_locale":"zh_cn","target_locale":"fr","policy":{"sections":[{"id":"policy-body","body":"<h2>保修条件</h2>"}]}}`
	sendRequest(http.MethodPost, previewPath, "viewer", previewRequest, http.StatusForbidden, nil)
	require.Empty(t, provider.requests)
	var preview service.RefundCancellationPolicyTranslationPreview
	sendRequest(http.MethodPost, previewPath, "admin", previewRequest, http.StatusOK, &preview)
	require.Len(t, provider.requests, 1)
	require.Equal(t, []string{"fr"}, provider.requests[0].TargetLocales)
	require.Equal(t, []string{"保修条件"}, provider.requests[0].Texts)
	require.NotNil(t, preview.Target.Version)
	require.Empty(t, *preview.Target.Version)

	var public service.RefundCancellationPolicyResult
	sendRequest(http.MethodGet, "/api/v1"+policyPath+"?locale=fr", "", "", http.StatusOK, &public)
	require.True(t, public.Fallback)
	require.Empty(t, public.Policy.Sections)
	updateRequest, err := json.Marshal(map[string]any{"locale": "fr", "policy": preview.Policy, "expected_version": *preview.Target.Version})
	require.NoError(t, err)
	sendRequest(http.MethodPut, "/api/admin"+policyPath, "admin", string(updateRequest), http.StatusOK, nil)
	sendRequest(http.MethodPut, "/api/admin"+policyPath, "admin", string(updateRequest), http.StatusConflict, nil)
	sendRequest(http.MethodGet, "/api/v1"+policyPath+"?locale=fr", "", "", http.StatusOK, &public)
	require.False(t, public.Fallback)
	require.Equal(t, "<h2>Conditions de garantie</h2>", public.Policy.Sections[0].Body)
	require.Nil(t, public.Version)
	var progress struct {
		Published []string `json:"published_locales"`
	}
	sendRequest(http.MethodGet, "/api/admin"+policyPath+"/publication-status", "admin", "", http.StatusOK, &progress)
	require.Equal(t, []string{"fr"}, progress.Published)
}
