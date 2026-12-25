package service

import (
	"testing"

	"commerce-platform/internal/domain/refundcancellation"
	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/repository"

	"github.com/stretchr/testify/require"
)

func TestCrashReplacementPolicyKeepsVersionedPublicationAndLocaleFallbackIndependent(t *testing.T) {
	db := newSiteLogoTestDB(t)
	require.NoError(t, db.AutoMigrate(&setting.Setting{}))
	settings := repository.NewSettingRepository(db)
	warranty := NewWarrantyCoveragePolicyService(settings)
	crashReplacement := NewAccidentalDamageCrashReplacementPolicyService(settings)

	body := refundcancellation.Policy{Sections: []refundcancellation.Section{{ID: "policy-body", Body: "Crash replacement in English"}}}
	published, err := crashReplacement.Update("en", body, "")
	require.NoError(t, err)
	require.NotNil(t, published.Version)
	_, err = crashReplacement.Update("en", body, "")
	require.ErrorIs(t, err, repository.ErrSettingVersionChanged)
	current, err := crashReplacement.GetPublic("en")
	require.NoError(t, err)
	require.False(t, current.Fallback)
	require.Equal(t, body.Sections, current.Policy.Sections)
	otherLocale, err := crashReplacement.GetPublic("zh_cn")
	require.NoError(t, err)
	require.True(t, otherLocale.Fallback)
	otherPolicy, err := warranty.GetPublic("en")
	require.NoError(t, err)
	require.True(t, otherPolicy.Fallback)

	cleared, err := crashReplacement.Update("en", refundcancellation.Policy{}, *published.Version)
	require.NoError(t, err)
	publicFallback, err := crashReplacement.GetPublic("en")
	require.NoError(t, err)
	require.True(t, publicFallback.Fallback)
	require.Empty(t, publicFallback.Policy.Sections)
	storefrontEditor, err := crashReplacement.GetAdmin("en")
	require.NoError(t, err)
	require.Equal(t, cleared.Version, storefrontEditor.Version)
}
