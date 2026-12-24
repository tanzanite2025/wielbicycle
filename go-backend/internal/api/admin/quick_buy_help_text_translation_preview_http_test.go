package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/pkg/translation"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type quickBuyHelpTextPreviewTestProvider func(translation.BatchTextTranslationRequest) (map[string][]string, error)

func (provide quickBuyHelpTextPreviewTestProvider) TranslateTextsToLocales(_ context.Context, request translation.BatchTextTranslationRequest) (map[string][]string, error) {
	return provide(request)
}

func TestQuickBuyHelpTextTranslationPreviewValidatesTheSourcePermissionsAndAllTargetLanguages(t *testing.T) {
	longDraft := strings.Repeat("未保存的配置说明。\n", 45)
	expectedLocales := slices.DeleteFunc(locales.EnabledLocaleCodes(), func(locale string) bool { return locale == "zh_cn" })
	require.Len(t, expectedLocales, 19)
	for _, tc := range []struct {
		name, role, sourceLocale, sourceText, defect string
		wantStatus, wantProviderCalls                int
	}{
		{"long unsaved Chinese draft", "editor", "zh_cn", longDraft, "", 200, 1},
		{"read only", "viewer", "zh_cn", longDraft, "", 403, 0},
		{"blank source", "editor", "zh_cn", "  ", "", 400, 0},
		{"wrong source locale", "editor", "en", "English", "", 400, 0},
		{"unconfigured provider", "editor", "zh_cn", longDraft, "unconfigured", 503, 0},
		{"missing language", "editor", "zh_cn", longDraft, "missing", 502, 1},
		{"empty translation", "editor", "zh_cn", longDraft, "blank", 502, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			handler := NewQuickBuyHandler(nil) // Preview has no access to flow storage.
			if tc.defect != "unconfigured" {
				handler.helpTextTranslationProvider = quickBuyHelpTextPreviewTestProvider(func(request translation.BatchTextTranslationRequest) (map[string][]string, error) {
					calls++
					require.Equal(t, "zh_cn", request.SourceLocale)
					require.Equal(t, []string{strings.TrimSpace(longDraft)}, request.Texts)
					require.Equal(t, translation.TranslationProviderContentTypePlainText, request.ContentType)
					require.ElementsMatch(t, expectedLocales, request.TargetLocales)
					results := make(map[string][]string, len(expectedLocales))
					for _, locale := range expectedLocales {
						results[locale] = []string{locale + " preview"}
					}
					switch tc.defect {
					case "missing":
						delete(results, "fr")
					case "blank":
						results["en"] = []string{" "}
					}
					return results, nil
				})
			}
			router := gin.New()
			group := router.Group("/api/admin", func(c *gin.Context) { c.Set("user_role", tc.role) })
			registerProductRoutes(group, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, handler, nil)
			body, err := json.Marshal(gin.H{"source_locale": tc.sourceLocale, "help_text": tc.sourceText})
			require.NoError(t, err)
			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/admin/quick-buy/help-text/translation-preview", bytes.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			require.Equal(t, tc.wantStatus, response.Code, response.Body.String())
			require.Equal(t, tc.wantProviderCalls, calls)
			var result struct{ Data []map[string]string }
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &result))
			if response.Code != http.StatusOK {
				require.Empty(t, result.Data)
				return
			}
			require.Len(t, result.Data, len(expectedLocales))
			for index, locale := range expectedLocales {
				require.Equal(t, map[string]string{"locale": locale, "help_text": locale + " preview"}, result.Data[index])
			}
		})
	}
}
