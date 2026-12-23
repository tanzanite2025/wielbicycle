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

func TestFrontendMaintainedFAQPagesAreReadOnlyAndExcludedFromRouteSync(t *testing.T) {
	for _, frontendPage := range faq.FrontendMaintainedFAQPages() {
		t.Run(frontendPage.RoutePath, func(t *testing.T) {
			require.NotEmpty(t, frontendPage.Title["zh-CN"])
			require.NotEmpty(t, frontendPage.Title["en-US"])
			require.NotEmpty(t, frontendPage.ContentSource)
			verifyFrontendMaintainedFAQPageIsReadOnlyAndExcludedFromRouteSync(t, frontendPage.RoutePath)
		})
	}
}

func TestInvalidFAQRouteManifestCannotRemoveExistingFAQContent(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&faq.FAQPage{}, &faq.FAQ{}))
	page := faq.FAQPage{PageID: "support-warranty", RoutePath: "/support/warranty", Locale: "en"}
	require.NoError(t, db.Create(&page).Error)
	item := faq.FAQ{PageID: page.PageID, Locale: page.Locale, Question: "Existing question", Answer: "Existing answer"}
	require.NoError(t, db.Create(&item).Error)
	s := NewFAQService(repository.NewFAQRepository(db))
	for _, routes := range [][]seodomain.StorefrontRouteManifestRoute{
		nil,
		{{Key: "missing-path"}},
		{{Key: "same", Path: "/a"}, {Key: "same", Path: "/b"}},
		{{Key: page.PageID, Path: page.RoutePath, FAQLocales: []string{"unknown"}}},
	} {
		_, err := s.ReconcileStorefrontRoutes(context.Background(), seodomain.StorefrontRouteManifest{Version: "incomplete", Routes: routes})
		require.Error(t, err)
		require.NoError(t, db.First(&page, page.ID).Error)
		require.NoError(t, db.First(&item, item.ID).Error)
	}
	routes := []seodomain.StorefrontRouteManifestRoute{{Key: "another", Path: "/another"}}
	_, err = s.ReconcileStorefrontRoutes(context.Background(), seodomain.StorefrontRouteManifest{
		Version: "incompatible", Routes: routes, FrontendMaintainedFAQRoutes: []string{"/new-page"},
	})
	require.ErrorIs(t, err, ErrFrontendMaintainedFAQDirectoryMismatch)
	require.NoError(t, db.First(&item, item.ID).Error)
}

func verifyFrontendMaintainedFAQPageIsReadOnlyAndExcludedFromRouteSync(t *testing.T, routePath string) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&faq.FAQPage{}, &faq.FAQ{}))
	page := faq.FAQPage{PageID: "legacy-page-id", RoutePath: routePath, Locale: "en"}
	require.NoError(t, db.Create(&page).Error)
	item := faq.FAQ{PageID: page.PageID, Locale: page.Locale, Question: "Archived question", Answer: "Archived answer"}
	require.NoError(t, db.Create(&item).Error)

	s := NewFAQService(repository.NewFAQRepository(db))
	structure, err := s.ListAdminStructure("en")
	require.NoError(t, err)
	require.Empty(t, structure)
	groups, total, err := s.ListAdminGrouped("", "", "", "")
	require.NoError(t, err)
	require.Empty(t, groups)
	require.Zero(t, total)
	items, total, err := s.ListAdmin("", "", "", "", 1, 10)
	require.NoError(t, err)
	require.Empty(t, items)
	require.Zero(t, total)
	require.ErrorIs(t, s.Create(&faq.FAQ{PageID: page.PageID, Locale: "en", Question: "New question", Answer: "New answer"}), ErrFAQPageRouteNotCurrent)
	_, err = s.UpsertAdminPage(page.PageID, FAQPageAdminInput{Locale: "en", Title: "New title"})
	require.ErrorIs(t, err, ErrFAQPageRouteNotCurrent)

	summary, err := s.ReconcileStorefrontRoutes(context.Background(), seodomain.StorefrontRouteManifest{
		Version:                     "test-frontend-faq-ownership",
		FrontendMaintainedFAQRoutes: faq.FrontendMaintainedFAQRoutePaths(),
		Routes: []seodomain.StorefrontRouteManifestRoute{
			{Key: "storefront-page-with-local-faq", Path: page.RoutePath},
			{Key: "support-warranty", Path: "/support/warranty"},
		},
	})
	require.NoError(t, err)
	var matchingPages int64
	require.True(t, summary.FrontendDirectoryVerified)
	require.NoError(t, db.Model(&faq.FAQPage{}).Where("route_path = ?", page.RoutePath).Count(&matchingPages).Error)
	require.EqualValues(t, 1, matchingPages)
	require.NoError(t, db.First(&item, item.ID).Error)
	structure, err = s.ListAdminStructure("en")
	require.NoError(t, err)
	var paths []string
	for _, entry := range structure {
		paths = append(paths, entry.RoutePath)
	}
	require.Contains(t, paths, "/support/warranty")
	require.NotContains(t, paths, page.RoutePath)
}

func TestFAQRouteSyncRefusesManifestsThatDoNotDeclareFrontendFAQOwnership(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"version":"legacy-manifest","routes":[{"key":"support-help","path":"/support/help","label":"Support Help"}]}`))
	}))
	defer server.Close()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&faq.FAQPage{}, &faq.FAQ{}))
	page := faq.FAQPage{PageID: "historical-frontend-faq", RoutePath: faq.FrontendAccidentalDamageFAQRoutePath, Locale: "en"}
	require.NoError(t, db.Create(&page).Error)
	item := faq.FAQ{PageID: page.PageID, Locale: page.Locale, Question: "Keep me", Answer: "Keep this answer"}
	require.NoError(t, db.Create(&item).Error)

	service := NewFAQService(repository.NewFAQRepository(db))
	service.ConfigureStorefrontRouteManifestSource(NewStorefrontRouteManifestSource(server.URL))
	_, err = service.SyncStorefrontRoutes(context.Background())
	require.ErrorIs(t, err, ErrFrontendMaintainedFAQDirectoryMismatch)
	require.NoError(t, db.First(&page, page.ID).Error)
	require.NoError(t, db.First(&item, item.ID).Error)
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
		_, _ = writer.Write([]byte(`{"version":"faq-only-sync","frontend_maintained_faq_routes":["/support/warranty/accidental-damage","/policies/privacy","/tools/tire-rim-width-compatibility-engine"],"routes":[{"key":"support-help","path":"/support/help","label":"Support Help"}]}`))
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
