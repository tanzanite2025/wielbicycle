package service

import (
	"testing"

	"commerce-platform/internal/domain/refundcancellation"
	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/repository"

	"github.com/stretchr/testify/require"
)

func TestWarrantyCoveragePolicyPublishesOnlyTheEditedLocaleAndChecksItsVersion(t *testing.T) {
	db := newSiteLogoTestDB(t)
	require.NoError(t, db.AutoMigrate(&setting.Setting{}))
	settings := repository.NewSettingRepository(db)
	warrantyPolicy := NewWarrantyCoveragePolicyService(settings)
	refundPolicy := NewRefundCancellationPolicyService(settings)

	frenchDraft := setting.Setting{
		Key: setting.WarrantyCoveragePolicyKey, Group: setting.WarrantyCoveragePolicyGroup,
		Locale: "fr", Type: "json", Value: `{"sections":[{"id":"policy-body","body":"<p>Conditions de garantie</p>"}]}`,
	}
	require.NoError(t, db.Create(&frenchDraft).Error)
	require.NoError(t, db.Model(&frenchDraft).UpdateColumn("is_public", false).Error)

	englishPolicy := refundcancellation.Policy{Sections: []refundcancellation.Section{{ID: "policy-body", Body: "English warranty coverage"}}}
	_, err := warrantyPolicy.Update("en", englishPolicy, "")
	require.NoError(t, err)

	frenchPublic, err := warrantyPolicy.GetPublic("fr")
	require.NoError(t, err)
	require.True(t, frenchPublic.Fallback)
	require.Empty(t, frenchPublic.Policy.Sections)

	frenchAdmin, err := warrantyPolicy.GetAdmin("fr")
	require.NoError(t, err)
	require.False(t, frenchAdmin.Fallback)
	require.Equal(t, "<p>Conditions de garantie</p>", frenchAdmin.Policy.Sections[0].Body)
	require.NotEmpty(t, *frenchAdmin.Version)

	locales, err := warrantyPolicy.ListPublishedPolicyTargetLocales(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"en"}, locales)

	_, err = warrantyPolicy.Update("fr", frenchAdmin.Policy, "")
	require.ErrorIs(t, err, repository.ErrSettingVersionChanged)
	saved, err := warrantyPolicy.Update("fr", frenchAdmin.Policy, *frenchAdmin.Version)
	require.NoError(t, err)
	frenchPublic, err = warrantyPolicy.GetPublic("fr")
	require.NoError(t, err)
	require.False(t, frenchPublic.Fallback)
	require.Equal(t, saved.Policy, frenchPublic.Policy)
	require.Nil(t, frenchPublic.Version)
	locales, err = warrantyPolicy.ListPublishedPolicyTargetLocales(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"en", "fr"}, locales)

	refundPublic, err := refundPolicy.GetPublic("fr")
	require.NoError(t, err)
	require.True(t, refundPublic.Fallback)
	require.NotEqual(t, saved.Policy.Sections, refundPublic.Policy.Sections)
}

func TestWarrantyCoveragePolicyTranslationPreviewsChineseDraftAndPublishesOnlyItsTarget(t *testing.T) {
	db := newSiteLogoTestDB(t)
	require.NoError(t, db.AutoMigrate(&setting.Setting{}))
	settings := repository.NewSettingRepository(db)
	warranty := NewWarrantyCoveragePolicyService(settings)
	refund := NewRefundCancellationPolicyService(settings)
	oldWarranty := setting.Setting{
		Key: setting.WarrantyCoveragePolicyKey, Group: setting.WarrantyCoveragePolicyGroup,
		Locale: "fr", Type: "json", Value: `{"sections":[{"id":"policy-body","body":"Ancienne garantie"}]}`,
	}
	require.NoError(t, db.Create(&oldWarranty).Error)
	require.NoError(t, db.Model(&oldWarranty).UpdateColumn("is_public", false).Error)
	before, err := warranty.GetAdmin("fr")
	require.NoError(t, err)
	refundBefore, err := refund.GetPublic("fr")
	require.NoError(t, err)

	provider := &recordingHomeHeroCardTranslationProvider{}
	source := refundcancellation.Policy{Title: "静态页面标题", Sections: []refundcancellation.Section{{
		ID: "policy-body", Body: `<div id="warranty-coverage-conditions"><h2>适用范围</h2><ul><li>请保留凭证</li></ul><a href="/company/contact">联系客服</a><img src="/images/warranty.webp" alt="保修凭证"></div>`,
	}}}
	preview, err := warranty.PreviewStorefrontPolicyTranslation(t.Context(), provider, RefundCancellationPolicyTranslationRequest{
		SourceLocale: "zh_cn", TargetLocale: "fr", Policy: source,
	})
	require.NoError(t, err)
	require.Equal(t, before.Version, preview.Target.Version)
	require.Equal(t, []string{"适用范围", "请保留凭证", "联系客服", "保修凭证"}, provider.requests[0].Texts)
	require.Empty(t, preview.Policy.Title)
	wantBody := `<div id="warranty-coverage-conditions"><h2>fr 适用范围</h2><ul><li>fr 请保留凭证</li></ul><a href="/company/contact">fr 联系客服</a><img src="/images/warranty.webp" alt="fr 保修凭证"></div>`
	require.Equal(t, wantBody, preview.Policy.Sections[0].Body)
	stillDraft, err := warranty.GetAdmin("fr")
	require.NoError(t, err)
	require.Equal(t, before, stillDraft)
	public, err := warranty.GetPublic("fr")
	require.NoError(t, err)
	require.Empty(t, public.Policy.Sections)

	_, err = warranty.Update("fr", preview.Policy, *preview.Target.Version)
	require.NoError(t, err)
	public, err = warranty.GetPublic("fr")
	require.NoError(t, err)
	require.Equal(t, wantBody, public.Policy.Sections[0].Body)
	_, err = warranty.Update("fr", preview.Policy, *preview.Target.Version)
	require.ErrorIs(t, err, repository.ErrSettingVersionChanged)
	refundAfter, err := refund.GetPublic("fr")
	require.NoError(t, err)
	require.Equal(t, refundBefore, refundAfter)
}

func TestEmptyWarrantyCoverageBodyKeepsStorefrontLocaleFallbackAndEditorVersion(t *testing.T) {
	db := newSiteLogoTestDB(t)
	require.NoError(t, db.AutoMigrate(&setting.Setting{}))
	warranty := NewWarrantyCoveragePolicyService(repository.NewSettingRepository(db))
	for locale, payload := range map[string]string{
		"fr": `{"sections":[]}`,
		"de": `{"sections":[{"id":"policy-body","body":"<div>&nbsp;<br></div>"}]}`,
	} {
		legacyRecord := setting.Setting{
			Key: setting.WarrantyCoveragePolicyKey, Group: setting.WarrantyCoveragePolicyGroup,
			Locale: locale, Type: "json", Value: payload, IsPublic: true,
		}
		require.NoError(t, db.Create(&legacyRecord).Error)
		public, err := warranty.GetPublic(locale)
		require.NoError(t, err)
		require.True(t, public.Fallback)
		require.Equal(t, locale, public.Locale)
		require.Empty(t, public.Policy.Sections)
		published, err := warranty.ListPublishedPolicyTargetLocales(t.Context())
		require.NoError(t, err)
		require.Empty(t, published)
		editor, err := warranty.GetAdmin(locale)
		require.NoError(t, err)
		require.False(t, editor.Fallback)
		require.NotNil(t, editor.Version)
		require.NotEmpty(t, *editor.Version)
	}
}
