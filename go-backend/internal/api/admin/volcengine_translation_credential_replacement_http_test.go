package admin

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	seoapi "commerce-platform/internal/api/admin/seo"
	translationdomain "commerce-platform/internal/domain/translation"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type recordingVolcengineCredentialTransport struct {
	mu                   sync.Mutex
	authorizationHeaders []string
}

func (r *recordingVolcengineCredentialTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.authorizationHeaders = append(r.authorizationHeaders, req.Header.Get("Authorization"))
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"TranslationList":[{"Translation":"wheelset"}]}`))}, nil
}

func TestVolcengineTranslationCredentialsCanBeReplacedWithoutRestartingThePreviewService(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&translationdomain.EncryptedProviderSecret{}))
	repo := repository.NewEncryptedTranslationProviderSecretRepository(db)
	credentials := service.NewVolcengineTranslationCredentialService(repo, "local-master-for-test", nil)
	activePreview := service.NewHomeSEOTranslationPreviewService(credentials)
	router := gin.New()
	group := router.Group("/api/admin", func(c *gin.Context) { c.Set("user_role", c.GetHeader("Test-Role")) })
	center := &ServiceCenterHandler{translationCredentials: credentials}
	registerBusinessRoutes(group, nil, nil, seoapi.NewHomeHandler(nil, activePreview), nil, nil, nil, nil, nil, nil, nil, nil, center, nil)
	transport := &recordingVolcengineCredentialTransport{}
	originalTransport := http.DefaultTransport
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = originalTransport })
	const credentialURL = "/api/admin/services/volcengine-translation/credentials"
	const previewURL = "/api/admin/seo/home/translation-preview"
	sendRequest := func(method, path, role, body string, expectedStatus int) string {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Test-Role", role)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, expectedStatus, rec.Code, rec.Body.String())
		for _, secret := range []string{"test-id-A", "test-id-B", "test-secret-A", "test-secret-B"} {
			require.NotContains(t, rec.Body.String(), secret)
		}
		return rec.Body.String()
	}
	sendRequest("POST", previewURL, "admin", `{"source_locale":"zh_cn","meta_title":"轮组"}`, 503)
	require.Contains(t, sendRequest("GET", credentialURL, "admin", "", 200), "unconfigured")
	sendRequest("PUT", credentialURL, "viewer", `{"access_key_id":"test-id-A","secret_access_key":"test-secret-A"}`, 403)
	for _, version := range []string{"A", "B"} {
		body, err := json.Marshal(map[string]string{"access_key_id": "test-id-" + version, "secret_access_key": "test-secret-" + version})
		require.NoError(t, err)
		sendRequest("PUT", credentialURL, "admin", string(body), 200)
		sendRequest("PUT", credentialURL, "admin", `{"access_key_id":"incomplete"}`, 400)
		require.Contains(t, sendRequest("PUT", credentialURL, "admin", `{"access_key_id":"example-id==","secret_access_key":"example-secret=="}`, 400), "第一栏含有等号")
		require.Contains(t, sendRequest("GET", credentialURL, "admin", "", 200), `"source":"admin"`)
		var records []translationdomain.EncryptedProviderSecret
		require.NoError(t, db.Find(&records).Error)
		require.Len(t, records, 1)
		require.NotContains(t, records[0].EncryptedValue, "test-id-")
		require.NotContains(t, records[0].EncryptedValue, "test-secret-")
		sendRequest("POST", previewURL, "admin", `{"source_locale":"zh_cn","meta_title":"轮组"}`, 200)
		require.Len(t, transport.authorizationHeaders, 19)
		for _, header := range transport.authorizationHeaders {
			require.Contains(t, header, "Credential=test-id-"+version+"/")
		}
		transport.authorizationHeaders = nil
	}
	_, err = service.NewVolcengineTranslationCredentialService(repo, "", nil).ReplaceVolcengineCredentials(t.Context(), service.VolcengineTranslationCredentials{AccessKeyID: "new-id", SecretAccessKey: "new-secret"})
	require.ErrorIs(t, err, service.ErrTranslationCredentialMasterKeyMissing)
}
