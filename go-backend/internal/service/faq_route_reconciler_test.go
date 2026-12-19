package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"commerce-platform/internal/domain/faq"
	seodomain "commerce-platform/internal/domain/seo"
	"commerce-platform/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestReconcileStorefrontRoutesRepairsPathsCreatesShellsAndPreservesContent(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:faq-route-reconciler?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&faq.FAQPage{}, &faq.FAQ{}))

	legacy := faq.FAQPage{
		PageID:    "products-spoke-calculator",
		RoutePath: "/spoke-calculator",
		Locale:    "en",
		Title:     "Custom calculator title",
		Subtitle:  "Keep this editorial text",
		Status:    "active",
	}
	stale := faq.FAQPage{
		PageID:    "support-product-feedback",
		RoutePath: "/support/product-feedback",
		Locale:    "en",
		Title:     "Feedback",
		Status:    "active",
	}
	missing := faq.FAQPage{
		PageID: "missing-route",
		Locale: "en",
		Title:  "Missing route",
		Status: "active",
	}
	require.NoError(t, db.Create(&legacy).Error)
	require.NoError(t, db.Create(&stale).Error)
	require.NoError(t, db.Create(&missing).Error)
	require.NoError(t, db.Create(&faq.FAQ{
		PageID:   legacy.PageID,
		Locale:   "en",
		Question: "Keep answer",
		Answer:   "<p>Existing content</p>",
		Status:   "published",
	}).Error)
	require.NoError(t, db.Create(&faq.FAQ{
		PageID:   stale.PageID,
		Locale:   stale.Locale,
		Question: "Remove with retired route",
		Answer:   "<p>Retired answer</p>",
		Status:   "published",
	}).Error)

	service := NewFAQService(repository.NewFAQRepository(db))
	summary, err := service.ReconcileStorefrontRoutes(context.Background(), seodomain.StorefrontRouteManifest{
		Version: "test-manifest",
		Routes: []seodomain.StorefrontRouteManifestRoute{
			{
				Key:         "resources-spoke-calculator",
				Path:        "/resources/spoke-calculator",
				Label:       "Spoke Calculator",
				Description: "Spoke length calculator",
			},
		},
	})
	require.NoError(t, err)
	require.Greater(t, summary.Created, 0)
	assert.Equal(t, 2, summary.DeletedPages)
	assert.Equal(t, 1, summary.DeletedFAQs)

	var repaired faq.FAQPage
	require.NoError(t, db.Where("page_id = ? AND locale = ?", legacy.PageID, "en").First(&repaired).Error)
	assert.Equal(t, "/resources/spoke-calculator", repaired.RoutePath)
	assert.Equal(t, "resources-spoke-calculator", repaired.RouteKey)
	assert.Equal(t, FAQRouteStatusCurrent, repaired.RouteStatus)
	assert.Equal(t, "Custom calculator title", repaired.Title)
	assert.Equal(t, "Keep this editorial text", repaired.Subtitle)

	var existingFAQ faq.FAQ
	require.NoError(t, db.Where("page_id = ?", legacy.PageID).First(&existingFAQ).Error)
	assert.Equal(t, "Keep answer", existingFAQ.Question)

	pageData, err := service.GetPublicPageDataByRoutePath("/resources/spoke-calculator", "en")
	require.NoError(t, err)
	require.Len(t, pageData.Items, 1)
	assert.Equal(t, "Keep answer", pageData.Items[0].Question)

	var removedStalePage faq.FAQPage
	assert.ErrorIs(t, db.Unscoped().Where("page_id = ? AND locale = ?", stale.PageID, "en").First(&removedStalePage).Error, gorm.ErrRecordNotFound)
	_, err = service.GetPublicPageDataByRoutePath(stale.RoutePath, "en")
	assert.Error(t, err)

	var removedStaleFAQ faq.FAQ
	assert.ErrorIs(t, db.Unscoped().Where("page_id = ? AND locale = ?", stale.PageID, "en").First(&removedStaleFAQ).Error, gorm.ErrRecordNotFound)

	var removedMissingPage faq.FAQPage
	assert.ErrorIs(t, db.Unscoped().Where("page_id = ? AND locale = ?", missing.PageID, "en").First(&removedMissingPage).Error, gorm.ErrRecordNotFound)

	secondSummary, err := service.ReconcileStorefrontRoutes(context.Background(), seodomain.StorefrontRouteManifest{
		Version: "test-manifest",
		Routes: []seodomain.StorefrontRouteManifestRoute{
			{Key: "resources-spoke-calculator", Path: "/resources/spoke-calculator", Label: "Spoke Calculator"},
		},
	})
	require.NoError(t, err)
	assert.Zero(t, secondSummary.Created)
	assert.Zero(t, secondSummary.Updated)
	assert.Zero(t, secondSummary.DeletedPages)
	assert.Zero(t, secondSummary.DeletedFAQs)

	var missingPageAfterSecondSync faq.FAQPage
	assert.ErrorIs(t, db.Unscoped().Where("page_id = ? AND locale = ?", missing.PageID, "en").First(&missingPageAfterSecondSync).Error, gorm.ErrRecordNotFound)
}

func TestFAQCreateAndPageEditRejectRoutesOutsideCurrentManifest(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:faq-stale-route-write-guard?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&faq.FAQPage{}, &faq.FAQ{}))

	stalePage := faq.FAQPage{
		PageID:      "retired-page",
		RoutePath:   "/retired",
		Locale:      "en",
		Title:       "Retired page",
		Status:      "active",
		RouteStatus: FAQRouteStatusStale,
	}
	require.NoError(t, db.Create(&stalePage).Error)

	service := NewFAQService(repository.NewFAQRepository(db))
	err = service.Create(&faq.FAQ{
		PageID:   stalePage.PageID,
		Locale:   stalePage.Locale,
		Question: "Question",
		Answer:   "Answer",
		Status:   "published",
	})
	assert.ErrorIs(t, err, ErrFAQPageRouteNotCurrent)

	_, err = service.UpsertAdminPage(stalePage.PageID, FAQPageAdminInput{
		Locale: stalePage.Locale,
		Title:  "Updated title",
		Status: "active",
	})
	assert.ErrorIs(t, err, ErrFAQPageRouteNotCurrent)
}

func TestFAQRouteSyncLoadsManifestDirectlyAndDeletesRemovedFAQPages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != storefrontRouteManifestPath {
			t.Errorf("manifest request path = %q", request.URL.Path)
		}
		if request.URL.Query().Get("route_manifest_sync") == "" {
			t.Error("FAQ manifest request did not include a cache-busting marker")
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"version":"faq-only-sync","routes":[{"key":"support-help","path":"/support/help","label":"Support Help"}]}`))
	}))
	defer server.Close()

	db, err := gorm.Open(sqlite.Open("file:faq-direct-manifest-sync?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&faq.FAQPage{}, &faq.FAQ{}))
	retiredPage := faq.FAQPage{
		PageID:      "retired-page",
		RoutePath:   "/retired",
		Locale:      "en",
		Title:       "Retired page",
		Status:      "active",
		RouteStatus: FAQRouteStatusCurrent,
	}
	require.NoError(t, db.Create(&retiredPage).Error)
	require.NoError(t, db.Create(&faq.FAQ{
		PageID:   retiredPage.PageID,
		Locale:   retiredPage.Locale,
		Question: "Remove with route",
		Answer:   "Retired answer",
		Status:   "published",
	}).Error)

	faqService := NewFAQService(repository.NewFAQRepository(db))
	faqService.ConfigureStorefrontRouteManifestSource(NewStorefrontRouteManifestSource(server.URL))

	summary, err := faqService.SyncStorefrontRoutes(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "faq-only-sync", summary.ManifestVersion)
	assert.Equal(t, 1, summary.DeletedPages)
	assert.Equal(t, 1, summary.DeletedFAQs)

	var currentPage faq.FAQPage
	require.NoError(t, db.Where("route_path = ? AND locale = ?", "/support/help", "en").First(&currentPage).Error)
	assert.Equal(t, FAQRouteStatusCurrent, currentPage.RouteStatus)

	var deletedFAQ faq.FAQ
	assert.ErrorIs(t, db.Unscoped().Where("page_id = ? AND locale = ?", retiredPage.PageID, retiredPage.Locale).First(&deletedFAQ).Error, gorm.ErrRecordNotFound)
}
