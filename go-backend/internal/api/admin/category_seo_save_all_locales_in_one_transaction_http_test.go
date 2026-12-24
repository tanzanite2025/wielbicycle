package admin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	seoapi "commerce-platform/internal/api/admin/seo"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/domain/seo"
	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"
)

func TestCategorySEOAllTwentyLocalesCommitTogetherAndCanRetryAfterALateWriteFails(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = pool.Close() })
	require.NoError(t, db.AutoMigrate(&product.ProductCategory{}, &product.ProductCategoryTranslation{}))
	require.NoError(t, db.Exec("CREATE TABLE products (id INTEGER PRIMARY KEY, product_category_id INTEGER, deleted_at DATETIME)").Error)
	category := product.ProductCategory{Name: "Spoke Nipples", Slug: "spoke-nipples", MetaTitle: "original", SEOIntro: "<p>Original</p>"}
	other := product.ProductCategory{Name: "Spokes", Slug: "spokes", MetaTitle: "unrelated"}
	require.NoError(t, db.Create(&category).Error)
	require.NoError(t, db.Create(&other).Error)
	require.NoError(t, db.Create(&product.ProductCategoryTranslation{ProductCategoryID: category.ID, Locale: "zh_cn", Name: "辐条帽", SEOIntro: "<p>原有导语</p>"}).Error)
	categories := service.NewProductCategoryService(repository.NewProductCategoryRepository(db))
	englishSearchResults, err := categories.ListSEO(true, "en", "辐条帽")
	require.NoError(t, err)
	require.Len(t, englishSearchResults, 1)
	require.Equal(t, category.ID, englishSearchResults[0].ID)
	handler := seoapi.NewCategoriesHandler(service.NewSEOResourceService(nil, nil, categories))
	router := gin.New()
	role := "admin"
	group := router.Group("/api/admin", func(c *gin.Context) { c.Set("user_role", role) })
	registerBusinessRoutes(group, nil, nil, nil, nil, nil, handler, nil, nil, nil, nil, nil, nil, nil)
	submit := func(changes []seo.CategoryResourceUpdateRequest) *httptest.ResponseRecorder {
		body, err := json.Marshal(gin.H{"changes": changes})
		require.NoError(t, err)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodPut, fmt.Sprintf("/api/admin/seo/categories/%d/locales", category.ID), bytes.NewReader(body)))
		return response
	}
	var changes []seo.CategoryResourceUpdateRequest
	for _, locale := range locales.EnabledLocaleCodes() {
		title, description := locale+" title", locale+" description"
		changes = append(changes, seo.CategoryResourceUpdateRequest{Locale: locale, MetaTitle: &title, MetaDescription: &description})
	}
	require.Len(t, changes, 20)
	require.NoError(t, db.Exec("CREATE TRIGGER fail_translation_insert BEFORE INSERT ON product_category_translations WHEN NEW.locale = '"+changes[len(changes)-1].Locale+"' BEGIN SELECT RAISE(ABORT, 'test write failure'); END").Error)
	response := submit(changes)
	require.Equal(t, http.StatusInternalServerError, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), "test write failure")
	english, err := categories.GetSEO(category.ID, "en")
	require.NoError(t, err)
	require.Equal(t, "original", english.MetaTitle)
	var count int64
	require.NoError(t, db.Model(&product.ProductCategoryTranslation{}).Where("product_category_id = ?", category.ID).Count(&count).Error)
	require.EqualValues(t, 1, count)
	require.NoError(t, db.Exec("DROP TRIGGER fail_translation_insert").Error)
	role = "viewer"
	require.Equal(t, http.StatusForbidden, submit(changes).Code)
	role = "admin"
	require.Equal(t, http.StatusBadRequest, submit([]seo.CategoryResourceUpdateRequest{changes[0], changes[0]}).Code)
	response = submit(changes)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	var receipt struct {
		Data struct {
			ID      uint
			Locales []string
		}
	}
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &receipt))
	require.Equal(t, category.ID, receipt.Data.ID)
	require.ElementsMatch(t, locales.EnabledLocaleCodes(), receipt.Data.Locales)
	for _, change := range changes {
		saved, err := categories.GetSEO(category.ID, change.Locale)
		require.NoError(t, err)
		require.Equal(t, *change.MetaTitle, saved.MetaTitle)
		require.Equal(t, *change.MetaDescription, saved.MetaDescription)
		if change.Locale == "zh_cn" {
			require.Equal(t, "辐条帽", saved.Name)
			require.Equal(t, "<p>原有导语</p>", saved.Intro)
		}
		if change.Locale == "en" {
			require.Equal(t, "<p>Original</p>", saved.Intro)
		}
	}
	untouched, err := categories.GetSEO(other.ID, "en")
	require.NoError(t, err)
	require.Equal(t, "unrelated", untouched.MetaTitle)
}
