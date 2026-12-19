package localbackup

import (
	"encoding/json"
	"testing"

	"commerce-platform/internal/pkg/secretbox"

	"github.com/stretchr/testify/require"
)

const configurationFpxAccountSyntheticMasterKey = "synthetic-original-4px-master-key-must-not-be-task-data"
const configurationFpxAccountSyntheticCredential = "synthetic-original-4px-credential-must-not-be-task-data"

func TestConfigurationFpxAccountsRequireOriginalBusinessKeysAndCanonicalGatewayFields(t *testing.T) {
	encrypted, err := secretbox.EncryptString(configurationFpxAccountSyntheticCredential, configurationFpxAccountSyntheticMasterKey)
	require.NoError(t, err)
	row, err := json.Marshal(map[string]any{
		"id": 1, "environment": "production", "endpoint": "https://open.4px.com/router/api/service", "enabled": true,
		"app_key_encrypted": encrypted, "app_secret_encrypted": encrypted, "access_token_encrypted": "",
		"last_sync_scanned": 13, "last_sync_added": 3, "last_sync_updated": 5, "last_sync_preserved_enabled": 7,
		"last_synced_at": "2025-01-02T03:04:05Z",
	})
	require.NoError(t, err)
	for _, sample := range []struct {
		name, column string
		value        any
		key          string
		valid        bool
	}{
		{"original_credentials", "", nil, configurationFpxAccountSyntheticMasterKey, true},
		{"missing_original_key", "", nil, "", false},
		{"wrong_original_key", "", nil, "different-synthetic-key", false},
		{"wrong_environment", "environment", "fat", configurationFpxAccountSyntheticMasterKey, false},
		{"wrong_environment_gateway", "endpoint", "https://open-test.4px.com/router/api/service", configurationFpxAccountSyntheticMasterKey, false},
		{"gateway_userinfo", "endpoint", "https://secret@open.4px.com/router/api/service", configurationFpxAccountSyntheticMasterKey, false},
		{"gateway_query", "endpoint", "https://open.4px.com/router/api/service?secret=hidden", configurationFpxAccountSyntheticMasterKey, false},
		{"gateway_fragment", "endpoint", "https://open.4px.com/router/api/service#fragment", configurationFpxAccountSyntheticMasterKey, false},
		{"ciphertext_corrupted", "app_secret_encrypted", "v1:corrupted", configurationFpxAccountSyntheticMasterKey, false},
		{"ciphertext_plaintext", "app_secret_encrypted", configurationFpxAccountSyntheticCredential, configurationFpxAccountSyntheticMasterKey, false},
		{"enabled_missing_secret", "app_secret_encrypted", "", configurationFpxAccountSyntheticMasterKey, false},
		{"null_credential", "app_key_encrypted", nil, configurationFpxAccountSyntheticMasterKey, false},
		{"negative_sync_count", "last_sync_scanned", -1, configurationFpxAccountSyntheticMasterKey, false},
		{"fractional_sync_count", "last_sync_scanned", 1.5, configurationFpxAccountSyntheticMasterKey, false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			var fields map[string]any
			require.NoError(t, json.Unmarshal(row, &fields))
			if sample.column != "" {
				fields[sample.column] = sample.value
			}
			original, err := json.Marshal(fields)
			require.NoError(t, err)
			cfg := Configuration{RecoverySecrets: map[string]string{"FPX_API_MASTER_KEY": sample.key}}
			before := string(original)
			err = cfg.validateConfigurationModuleMissingFpxAccountCredentialsWithOriginalBusinessKeys(map[string][]json.RawMessage{"shipping_fpx_api_configs": {original}})
			require.Equal(t, sample.valid, err == nil, "%v", err)
			if err != nil {
				require.NotContains(t, err.Error(), configurationFpxAccountSyntheticCredential)
				require.NotContains(t, err.Error(), encrypted)
				require.NotContains(t, err.Error(), configurationFpxAccountSyntheticMasterKey)
			}
			require.Equal(t, before, string(original))
		})
	}
}
