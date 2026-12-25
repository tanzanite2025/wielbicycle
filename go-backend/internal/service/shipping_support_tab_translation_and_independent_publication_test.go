package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/repository"
)

func seedLegacyShippingSupportContent(t *testing.T, db *gorm.DB, locale string, content ShippingSupportContent) {
	t.Helper()
	payload, err := json.Marshal(content)
	require.NoError(t, err)
	require.NoError(t, db.Create(&setting.Setting{Key: shippingSupportContentKey, Locale: locale, Type: "json", Value: string(payload), IsPublic: true}).Error)
}

func TestShippingSupportTabTranslationKeepsTheOtherLocalizedTabAndDoesNotPublishPreview(t *testing.T) {
	db := newSiteLogoTestDB(t)
	require.NoError(t, db.AutoMigrate(&setting.Setting{}))
	settings := repository.NewSettingRepository(db)
	service := NewShippingSupportContentService(settings)
	provider := &recordingHomeHeroCardTranslationProvider{}
	seedLegacyShippingSupportContent(t, db, "fr", ShippingSupportContent{Overview: "Ancien aperçu", DeliveryIssues: "Incidents existants"})

	preview, err := service.PreviewShippingSupportTabTranslation(t.Context(), provider, ShippingSupportTabTranslationRequest{
		Tab: ShippingSupportOverviewTab, SourceLocale: "zh_cn", TargetLocale: "fr",
		HTML: `<h2>物流概览</h2><a href="/company/contact">联系我们</a><img src="/images/shipping.webp" alt="配送照片">`,
	})
	require.NoError(t, err)
	require.Equal(t, ShippingSupportOverviewTab, preview.Tab)
	require.True(t, preview.HasTargetContent)
	require.Empty(t, preview.ExpectedVersion)
	require.Equal(t, []string{"物流概览", "联系我们", "配送照片"}, provider.requests[0].Texts)
	require.Equal(t, `<h2>fr 物流概览</h2><a href="/company/contact">fr 联系我们</a><img src="/images/shipping.webp" alt="fr 配送照片">`, preview.HTML)
	_, err = settings.Get(shippingSupportTabSettingsKeys[ShippingSupportOverviewTab], "fr")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)

	_, err = service.UpdateShippingSupportTab("fr", preview.Tab, preview.HTML, preview.ExpectedVersion)
	require.NoError(t, err)
	published, err := service.Get("fr", true)
	require.NoError(t, err)
	require.Equal(t, preview.HTML, published.Content.Overview)
	require.Equal(t, "Incidents existants", published.Content.DeliveryIssues)
	require.Nil(t, published.Tabs[ShippingSupportOverviewTab].Version)
	_, err = service.UpdateShippingSupportTab("fr", preview.Tab, "Stale update", preview.ExpectedVersion)
	require.ErrorIs(t, err, repository.ErrSettingVersionChanged)
}

func TestShippingSupportTabsPublishIndependentlyAndFallBackPerTab(t *testing.T) {
	db := newSiteLogoTestDB(t)
	require.NoError(t, db.AutoMigrate(&setting.Setting{}))
	service := NewShippingSupportContentService(repository.NewSettingRepository(db))
	seedLegacyShippingSupportContent(t, db, "en", ShippingSupportContent{Overview: "English overview", DeliveryIssues: "English issues"})

	initial, err := service.Get("de", false)
	require.NoError(t, err)
	require.True(t, initial.Tabs[ShippingSupportOverviewTab].Fallback)
	require.True(t, initial.Tabs[ShippingSupportDeliveryIssuesTab].Fallback)
	_, err = service.UpdateShippingSupportTab("de", ShippingSupportDeliveryIssuesTab, "Deutsche Probleme", *initial.Tabs[ShippingSupportDeliveryIssuesTab].Version)
	require.NoError(t, err)
	partial, err := service.Get("de", true)
	require.NoError(t, err)
	require.Equal(t, "Deutsche Probleme", partial.Content.DeliveryIssues)
	require.Equal(t, "English overview", partial.Content.Overview)
	require.Equal(t, "en", partial.Tabs[ShippingSupportOverviewTab].Locale)
	require.True(t, partial.Tabs[ShippingSupportOverviewTab].Fallback)
	require.False(t, partial.Tabs[ShippingSupportDeliveryIssuesTab].Fallback)

	_, err = service.UpdateShippingSupportTab("de", ShippingSupportOverviewTab, "Deutsche Übersicht", *initial.Tabs[ShippingSupportOverviewTab].Version)
	require.NoError(t, err)
	complete, err := service.Get("de", true)
	require.NoError(t, err)
	require.Equal(t, "Deutsche Übersicht", complete.Content.Overview)
	require.Equal(t, "Deutsche Probleme", complete.Content.DeliveryIssues)
	require.False(t, complete.Tabs[ShippingSupportOverviewTab].Fallback)
}
