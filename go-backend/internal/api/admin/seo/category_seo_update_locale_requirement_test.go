package seo

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCategorySEOUpdateRejectsMissingLocaleBeforeAccessingStorage(t *testing.T) {
	router := gin.New()
	router.PUT("/categories/:id", NewCategoriesHandler(nil).Update)
	for _, body := range []string{`{"meta_description":"example"}`, `{"locale":"  ","meta_description":"example"}`} {
		response := httptest.NewRecorder()
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/categories/7", strings.NewReader(body))
		router.ServeHTTP(response, request)
		require.Equal(t, http.StatusBadRequest, response.Code)
		require.Contains(t, response.Body.String(), "必须指定语言")
	}
}
