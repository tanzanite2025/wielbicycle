package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"commerce-platform/internal/domain/faq"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"
)

func TestFAQStructureHTTPResponseSeparatesReadOnlyPagesAndCountsCurrentLocaleItems(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&faq.FAQPage{}, &faq.FAQ{}))
	for _, route := range []string{"/support/warranty", faq.FrontendAccidentalDamageFAQRoutePath} {
		require.NoError(t, db.Create(&faq.FAQPage{PageID: route, RoutePath: route, Locale: "en"}).Error)
	}
	for _, locale := range []string{"en", "en", "fr"} {
		require.NoError(t, db.Create(&faq.FAQ{PageID: "/support/warranty", Locale: locale, Question: "Question", Answer: "Answer"}).Error)
	}
	router := gin.New()
	router.GET("/structure", NewFAQHandler(service.NewFAQService(repository.NewFAQRepository(db))).ListStructure)
	for _, path := range []string{"/structure", "/structure?locale=en"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, "no-store", recorder.Header().Get("Cache-Control"))
		var body struct {
			Pages     []service.FAQPageAdminView      `json:"pages"`
			Directory []faq.FrontendMaintainedFAQPage `json:"frontend_maintained_pages"`
		}
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
		require.Equal(t, faq.FrontendMaintainedFAQPages(), body.Directory)
		if path == "/structure" {
			require.Empty(t, body.Pages)
		} else {
			require.Len(t, body.Pages, 1)
			require.Equal(t, "/support/warranty", body.Pages[0].RoutePath)
			require.EqualValues(t, 2, body.Pages[0].FAQCount)
		}
	}
}
