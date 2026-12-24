package admin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	seoapi "commerce-platform/internal/api/admin/seo"
	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newHomeSEOTranslationPreviewTestProvider(t *testing.T, handler http.HandlerFunc) *translation.AzureTranslatorTextHTTPClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	provider, err := translation.NewAzureTranslatorTextHTTPClient(translation.AzureTranslatorTextHTTPClientConfiguration{
		APIBaseURL: server.URL,
		APIKey:     "local-test-key",
		HTTPClient: server.Client(),
	})
	require.NoError(t, err)
	return provider
}

func requestHomeSEOTranslationPreviewForRole(t *testing.T, provider translation.BatchTextTranslationProvider, role string, body map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	router := gin.New()
	adminGroup := router.Group("/api/admin", func(c *gin.Context) { c.Set("user_role", role) })
	// The production route must be able to preview unsaved inputs without a settings service.
	handler := seoapi.NewHomeHandler(nil, service.NewHomeSEOTranslationPreviewService(provider))
	registerBusinessRoutes(adminGroup, nil, nil, handler, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	payload, err := json.Marshal(body)
	require.NoError(t, err)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/admin/seo/home/translation-preview", bytes.NewReader(payload))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestHomeSEOTranslationPreviewMatchesUnsavedFieldsToAllNineteenLocalesInOneRequest(t *testing.T) {
	expectedLocales := slices.DeleteFunc(locales.EnabledLocaleCodes(), func(locale string) bool { return locale == "zh_cn" })
	require.Len(t, expectedLocales, 19)
	const title = "编辑框里的新标题"
	const description = "还未保存的首页描述"
	longEnglishTitle := strings.Repeat("界", 161)

	for _, testCase := range []struct {
		name          string
		sourceFields  map[string]string
		expectedTexts []string
	}{
		{"both fields", map[string]string{"meta_title": title, "meta_description": description}, []string{title, description}},
		{"description only", map[string]string{"meta_description": description}, []string{description}},
		{"title only", map[string]string{"meta_title": title}, []string{title}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var providerCalls atomic.Int32
			provider := newHomeSEOTranslationPreviewTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
				providerCalls.Add(1)
				assert.Equal(t, "zh-Hans", r.URL.Query().Get("from"))
				targets := r.URL.Query()["to"]
				assert.ElementsMatch(t, expectedLocales, targets)
				var inputs []struct{ Text string }
				if err := json.NewDecoder(r.Body).Decode(&inputs); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				var texts []string
				var results []map[string][]map[string]string
				for _, input := range inputs {
					texts = append(texts, input.Text)
					slices.Reverse(targets) // Vary the order across fields, as well as across locales.
					var translations []map[string]string
					for _, locale := range targets {
						text := locale + " " + input.Text
						if locale == "en" && input.Text == title {
							text = longEnglishTitle
						}
						translations = append(translations, map[string]string{"to": locale, "text": text})
					}
					results = append(results, map[string][]map[string]string{"translations": translations})
				}
				assert.Equal(t, testCase.expectedTexts, texts)
				assert.NoError(t, json.NewEncoder(w).Encode(results))
			})
			body := map[string]string{"source_locale": "zh_cn"}
			for field, value := range testCase.sourceFields {
				body[field] = value
			}
			response := requestHomeSEOTranslationPreviewForRole(t, provider, "admin", body)
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			require.EqualValues(t, 1, providerCalls.Load())
			var preview struct{ Data []map[string]string }
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &preview))
			require.Len(t, preview.Data, len(expectedLocales))
			for index, locale := range expectedLocales {
				expected := map[string]string{"locale": locale}
				for field, source := range testCase.sourceFields {
					expected[field] = locale + " " + source
				}
				row := preview.Data[index]
				if locale == "en" && expected["meta_title"] != "" {
					expected["meta_title"] = longEnglishTitle
					require.Contains(t, row["validation_error"], "meta_title")
					expected["validation_error"] = row["validation_error"]
				}
				require.Equal(t, expected, row)
			}
		})
	}
}

func TestHomeSEOTranslationPreviewRejectsInvalidSourceOrInsufficientPermissionBeforeCallingProvider(t *testing.T) {
	var providerCalls atomic.Int32
	provider := newHomeSEOTranslationPreviewTestProvider(t, func(w http.ResponseWriter, _ *http.Request) {
		providerCalls.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	})
	for _, testCase := range []struct {
		name, role, locale, title, description string
		status                                 int
	}{
		{"empty fields", "admin", "zh_cn", " ", "", 400},
		{"missing locale", "admin", "", "标题", "", 400},
		{"wrong source locale", "admin", "en", "title", "", 400},
		{"overlong Chinese title", "admin", "zh_cn", strings.Repeat("标", 161), "", 400},
		{"overlong Chinese description", "admin", "zh_cn", "", strings.Repeat("描", 321), 400},
		{"viewer", "viewer", "zh_cn", "标题", "", 403},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			response := requestHomeSEOTranslationPreviewForRole(t, provider, testCase.role, map[string]string{
				"source_locale": testCase.locale, "meta_title": testCase.title, "meta_description": testCase.description,
			})
			require.Equal(t, testCase.status, response.Code, response.Body.String())
			require.Zero(t, providerCalls.Load())
		})
	}
}

func TestHomeSEOTranslationPreviewReturnsServiceUnavailableWithoutProvider(t *testing.T) {
	response := requestHomeSEOTranslationPreviewForRole(t, nil, "admin", map[string]string{"source_locale": "zh_cn", "meta_title": "中文"})
	require.Equal(t, http.StatusServiceUnavailable, response.Code)
}

func TestHomeSEOTranslationPreviewRejectsIncompleteDuplicateOrBlankProviderResults(t *testing.T) {
	for _, defect := range []string{"missing target", "duplicate target", "blank text"} {
		t.Run(defect, func(t *testing.T) {
			provider := newHomeSEOTranslationPreviewTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
				var translations []map[string]string
				for _, target := range r.URL.Query()["to"] {
					translations = append(translations, map[string]string{"to": target, "text": "preview text"})
				}
				switch defect {
				case "missing target":
					translations = translations[1:]
				case "duplicate target":
					translations[1] = translations[0]
				case "blank text":
					translations[0]["text"] = " "
				}
				assert.NoError(t, json.NewEncoder(w).Encode([]map[string][]map[string]string{{"translations": translations}}))
			})
			response := requestHomeSEOTranslationPreviewForRole(t, provider, "admin", map[string]string{"source_locale": "zh_cn", "meta_title": "标题"})
			require.Equal(t, http.StatusBadGateway, response.Code)
			var result map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &result))
			require.NotContains(t, result, "data")
		})
	}
}
