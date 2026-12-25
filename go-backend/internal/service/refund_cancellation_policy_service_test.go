package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	refundcancellationdomain "commerce-platform/internal/domain/refundcancellation"
	settingdomain "commerce-platform/internal/domain/setting"
	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestRefundCancellationPolicyTranslationPreservesMarkupAndRequiresReviewedVersion(t *testing.T) {
	db := newSiteLogoTestDB(t)
	require.NoError(t, db.AutoMigrate(&settingdomain.Setting{}))
	verifyRefundPolicyTranslationDraftAndVersionedSave(t, repository.NewSettingRepository(db))
}

func TestPostgreSQLRefundCancellationPolicyTranslationPreservesMarkupAndRequiresReviewedVersion(t *testing.T) {
	environment, _, _ := createIsolatedPostgreSQLCustomerServiceAttachmentRetirementTestEnvironment(t)
	require.NoError(t, environment.db.AutoMigrate(&settingdomain.Setting{}))
	verifyRefundPolicyTranslationDraftAndVersionedSave(t, repository.NewSettingRepository(environment.db))
}

func TestRefundCancellationPolicyPublicationStatusCountsOnlyPublicTargetBodies(t *testing.T) {
	db := newSiteLogoTestDB(t)
	require.NoError(t, db.AutoMigrate(&settingdomain.Setting{}))
	policies := NewRefundCancellationPolicyService(repository.NewSettingRepository(db))

	englishFallback, err := policies.GetPublic("en")
	require.NoError(t, err)
	require.True(t, englishFallback.Fallback)
	require.NotEmpty(t, englishFallback.Policy.Sections)
	published, err := policies.ListPublishedRefundCancellationPolicyTargetLocales(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{}, published)

	for _, fixture := range []struct {
		locale, value string
		public        bool
	}{
		{"zh_cn", `{"sections":[{"id":"policy-body","body":"<p>中文原文</p>"}]}`, true},
		{"fr", `{"intro":"Texte de politique existant"}`, true},
		{"ja", `{"sections":[{"id":"policy-body","body":"<img src=/images/policy.webp alt=''>"}]}`, true},
		{"de", `{"sections":[{"id":"policy-body","body":"Interner Entwurf"}]}`, false},
		{"it", `{"sections":[{"id":"policy-body","body":"<div>&nbsp;<br></div>"}]}`, true},
		{"es", `{"title":"Política","contact_label":"Contacto"}`, true},
		{"zz", `{"intro":"Unsupported locale"}`, true},
	} {
		record := settingdomain.Setting{
			Key: refundcancellationdomain.Key, Group: refundcancellationdomain.Group,
			Locale: fixture.locale, Value: fixture.value, Type: "json",
		}
		require.NoError(t, db.Create(&record).Error)
		if !fixture.public {
			require.NoError(t, db.Model(&record).UpdateColumn("is_public", false).Error)
		}
	}
	published, err = policies.ListPublishedRefundCancellationPolicyTargetLocales(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"fr", "ja"}, published)

	_, err = policies.Update("en", refundcancellationdomain.Policy{Sections: []refundcancellationdomain.Section{{ID: "policy-body", Body: "Published English body"}}}, "")
	require.NoError(t, err)
	published, err = policies.ListPublishedRefundCancellationPolicyTargetLocales(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"en", "fr", "ja"}, published)
}

func TestRefundCancellationPolicyTranslationTranslatesSingleBodyAndImageAltWithoutChangingMediaReferences(t *testing.T) {
	db := newSiteLogoTestDB(t)
	require.NoError(t, db.AutoMigrate(&settingdomain.Setting{}))
	settings := repository.NewSettingRepository(db)
	policies := NewRefundCancellationPolicyService(settings)
	provider := &recordingHomeHeroCardTranslationProvider{}
	policy := refundcancellationdomain.Policy{Sections: []refundcancellationdomain.Section{{
		ID: "policy-body", Body: `<div id="refund-cancellation-condition"><h2>退货条件</h2><ul><li>请保留包装</li></ul><a href="/company/contact">联系我们</a><img src="/images/proof.webp" alt="退货 &amp; 凭证"><img src="/images/divider.webp" alt=""></div>`,
	}}}
	preview, err := policies.PreviewRefundCancellationPolicyTranslation(t.Context(), provider, RefundCancellationPolicyTranslationRequest{
		SourceLocale: "zh_cn", TargetLocale: "fr", Policy: policy,
	})
	require.NoError(t, err)
	require.Len(t, provider.requests, 1)
	require.Equal(t, []string{"退货条件", "请保留包装", "联系我们", "退货 & 凭证"}, provider.requests[0].Texts)
	wantBody := `<div id="refund-cancellation-condition"><h2>fr 退货条件</h2><ul><li>fr 请保留包装</li></ul><a href="/company/contact">fr 联系我们</a><img src="/images/proof.webp" alt="fr 退货 &amp; 凭证"><img src="/images/divider.webp" alt=""></div>`
	require.Equal(t, wantBody, preview.Policy.Sections[0].Body)
	before, err := policies.GetPublic("fr")
	require.NoError(t, err)
	require.True(t, before.Fallback)
	saved, err := policies.Update("fr", preview.Policy, *preview.Target.Version)
	require.NoError(t, err)
	published, err := policies.GetPublic("fr")
	require.NoError(t, err)
	require.False(t, published.Fallback)
	require.Equal(t, saved.Policy, published.Policy)
	require.Equal(t, wantBody, published.Policy.Sections[0].Body)
}

func verifyRefundPolicyTranslationDraftAndVersionedSave(t *testing.T, settings *repository.SettingRepository) {
	t.Helper()
	policyService := NewRefundCancellationPolicyService(settings)
	provider := &recordingHomeHeroCardTranslationProvider{}
	source := refundcancellationdomain.Policy{
		Title: "退款与取消政策", Intro: "退货 & 退款", ContactLabel: "联系支持", ContactURL: "/company/contact",
		Sections: []refundcancellationdomain.Section{
			{ID: "refund-timing", Title: "退款期限", Body: `<p>请在 <strong>30</strong> 天内 <a href="/company/contact">联系我们 &amp; 咨询</a></p><img src="/images/refund.webp" alt="">`, Bullets: []string{"原支付方式", "无需手续费"}},
			{ID: "condition", Title: "条件", Body: "商品未使用"},
		},
	}
	preview, err := policyService.PreviewRefundCancellationPolicyTranslation(t.Context(), provider, RefundCancellationPolicyTranslationRequest{
		SourceLocale: "zh_cn", TargetLocale: "fr", Policy: source,
	})
	require.NoError(t, err)
	require.Empty(t, preview.Policy.Title)
	require.Empty(t, preview.Policy.Intro)
	require.Equal(t, refundcancellationdomain.Section{ID: "policy-opening-paragraph", Body: "fr 退货 & 退款"}, preview.Policy.Sections[0])
	require.Equal(t, source.ContactURL, preview.Policy.ContactURL)
	require.Equal(t, []string{"fr 原支付方式", "fr 无需手续费"}, preview.Policy.Sections[1].Bullets)
	require.Equal(t, "refund-timing", preview.Policy.Sections[1].ID)
	require.Equal(t, "condition", preview.Policy.Sections[2].ID)
	require.Equal(t, `<p>fr 请在 <strong>30</strong> fr 天内 <a href="/company/contact">fr 联系我们 &amp; 咨询</a></p><img src="/images/refund.webp" alt="">`, preview.Policy.Sections[1].Body)
	require.NotNil(t, preview.Target.Version)
	require.Empty(t, *preview.Target.Version)
	require.Len(t, provider.requests, 1)
	require.NotContains(t, provider.requests[0].Texts, source.Title)
	require.Equal(t, []string{"fr"}, provider.requests[0].TargetLocales)
	require.Equal(t, translation.TranslationProviderContentTypePlainText, provider.requests[0].ContentType)
	_, err = settings.Get(refundcancellationdomain.Key, "fr")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	first, err := policyService.Update("fr", preview.Policy, *preview.Target.Version)
	require.NoError(t, err)
	require.NotNil(t, first.Version)
	require.NotEmpty(t, *first.Version)
	_, err = policyService.Update("fr", source, *preview.Target.Version)
	require.ErrorIs(t, err, repository.ErrSettingVersionChanged)
	admin, err := policyService.GetAdmin("fr")
	require.NoError(t, err)
	require.Equal(t, first.Version, admin.Version)
	second, err := policyService.Update("fr", preview.Policy, *first.Version)
	require.NoError(t, err)
	require.NotEqual(t, first.Version, second.Version)
	public, err := policyService.GetPublic("fr")
	require.NoError(t, err)
	require.Nil(t, public.Version)
	require.Len(t, public.Policy.Sections, 3)
	require.Equal(t, preview.Policy.Sections[0].Body, public.Policy.Sections[0].Body)
}

func TestRefundCancellationPolicyServiceFallsBackAndPersistsLocaleContent(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&settingdomain.Setting{}))

	policyService := NewRefundCancellationPolicyService(repository.NewSettingRepository(db))
	defaultResult, err := policyService.GetPublic("fr")
	require.NoError(t, err)
	require.True(t, defaultResult.Fallback)
	require.Equal(t, "en", defaultResult.Locale)
	require.NotEmpty(t, defaultResult.Policy.Sections)

	type CachePurgeRequest struct {
		Method string
		Token  string
		Reason string
	}
	cachePurgeRequests := make(chan CachePurgeRequest, 1)
	storefrontCache := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		var payload struct {
			Reason string `json:"reason"`
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			response.WriteHeader(http.StatusBadRequest)
			return
		}
		cachePurgeRequests <- CachePurgeRequest{
			Method: request.Method,
			Token:  request.Header.Get(storefrontHTMLCachePurgeHeader),
			Reason: payload.Reason,
		}
		response.WriteHeader(http.StatusNoContent)
	}))
	defer storefrontCache.Close()
	policyService.SetStorefrontHTMLCacheInvalidator(&StorefrontHTMLCacheInvalidator{
		purgeURL: storefrontCache.URL,
		token:    "refund-policy-test-token",
		client:   storefrontCache.Client(),
		timeout:  3 * time.Second,
	})

	policy := refundcancellationdomain.DefaultPolicy()
	policy.Title = "Politique de retour"
	policy.Sections = []refundcancellationdomain.Section{{
		ID:    "image-proof",
		Title: "Photo evidence",
		Body:  "Attach a clear photo when the package arrives damaged.",
		Image: &refundcancellationdomain.Image{
			URL:     "/uploads/policy/damaged-package.webp",
			Alt:     "Damaged package",
			Caption: "Example of visible package damage.",
		},
	}}
	_, err = policyService.Update("fr-FR", policy)
	require.NoError(t, err)

	select {
	case purgeRequest := <-cachePurgeRequests:
		require.Equal(t, http.MethodPost, purgeRequest.Method)
		require.Equal(t, "refund-policy-test-token", purgeRequest.Token)
		require.Equal(t, "refund and cancellation policy updated", purgeRequest.Reason)
	case <-time.After(3 * time.Second):
		t.Fatal("saving the refund and cancellation policy must trigger a storefront HTML cache purge")
	}

	savedResult, err := policyService.GetPublic("fr")
	require.NoError(t, err)
	require.False(t, savedResult.Fallback)
	require.Equal(t, "fr", savedResult.Locale)
	require.Equal(t, "Politique de retour", savedResult.Policy.Title)
	require.Equal(t, policy.Intro, savedResult.Policy.Sections[0].Body)
	require.Equal(t, "/uploads/policy/damaged-package.webp", savedResult.Policy.Sections[1].Image.URL)
}

func TestRefundCancellationPolicyServiceDoesNotFallbackOnDatabaseError(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&settingdomain.Setting{}))
	require.NoError(t, db.Migrator().DropTable(&settingdomain.Setting{}))

	policyService := NewRefundCancellationPolicyService(repository.NewSettingRepository(db))
	result, err := policyService.GetPublic("fr")

	require.Error(t, err)
	require.Empty(t, result.Policy.Title)
	require.NotContains(t, err.Error(), "Refund & Cancellation Policy")
}
