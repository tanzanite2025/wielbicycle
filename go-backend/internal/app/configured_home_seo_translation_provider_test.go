package app

import (
	"testing"

	"commerce-platform/internal/pkg/config"
	"commerce-platform/internal/pkg/translation"

	"github.com/stretchr/testify/require"
)

func TestHomeSEOTranslationProviderPrefersConfiguredVolcengineCredentials(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-at-least-thirty-two-characters")
	for _, test := range []struct {
		name, accessKey, secretKey, azureKey string
		expected                             translation.BatchTextTranslationProvider
	}{
		{"Volcengine only", "id", "secret", "", (*translation.VolcengineTextTranslationClient)(nil)},
		{"both configured", "id", "secret", "azure", (*translation.VolcengineTextTranslationClient)(nil)},
		{"existing Azure only", "", "", "azure", (*translation.AzureTranslatorTextHTTPClient)(nil)},
		{"Volcengine missing secret", "id", "", "azure", nil},
		{"Volcengine missing ID", "", "secret", "azure", nil},
		{"no credentials", "", "", "", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("VOLCENGINE_TRANSLATE_ACCESS_KEY_ID", test.accessKey)
			t.Setenv("VOLCENGINE_TRANSLATE_SECRET_ACCESS_KEY", test.secretKey)
			t.Setenv("AZURE_TRANSLATOR_API_KEY", test.azureKey)
			cfg, err := config.Load()
			require.NoError(t, err)
			provider, err := buildConfiguredHomeSEOTranslationProvider(cfg)
			require.NoError(t, err)
			if test.expected == nil {
				require.Nil(t, provider)
			} else {
				require.IsType(t, test.expected, provider)
			}
		})
	}
}
