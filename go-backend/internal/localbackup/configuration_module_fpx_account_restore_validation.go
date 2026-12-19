package localbackup

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"commerce-platform/internal/pkg/secretbox"
)

// Fpx API credentials are restored as original encrypted rows and checked with
// their original application-bound key before any database write.
func configurationModuleMissingFpxAccountWritableTableNames() []string {
	return []string{"shipping_fpx_api_configs"}
}

func validateConfigurationModuleMissingFpxAccountDomainRows(missing map[string][]json.RawMessage) error {
	for _, row := range missing["shipping_fpx_api_configs"] {
		if err := validateConfigurationModuleOriginalFpxAccountRow(row); err != nil {
			return fmt.Errorf("4PX 账号原环境、网关或字段无效：%w", err)
		}
	}
	return nil
}

func validateConfigurationModuleOriginalFpxAccountRow(row json.RawMessage) error {
	var fields map[string]json.RawMessage
	if json.Unmarshal(row, &fields) != nil || fields == nil {
		return errors.New("original complete account row is required")
	}
	id, err := strconv.ParseUint(string(fields["id"]), 10, 64)
	if err != nil || id == 0 {
		return errors.New("original account identity is invalid")
	}
	if string(fields["enabled"]) != "true" && string(fields["enabled"]) != "false" {
		return errors.New("original account enabled state is required")
	}
	readOriginalText := func(column string) string {
		value, _ := readBusinessModuleSnapshotRowColumnText(row, column)
		return value
	}
	environment := readOriginalText("environment")
	host := "open.4px.com"
	if environment == "test" {
		host = "open-test.4px.com"
	} else if environment != "production" {
		return errors.New("original 4PX environment must be test or production")
	}
	for _, column := range []string{"last_sync_scanned", "last_sync_added", "last_sync_updated", "last_sync_preserved_enabled"} {
		value, err := strconv.ParseInt(string(fields[column]), 10, 64)
		if err != nil || value < 0 {
			return errors.New("original account sync count is invalid")
		}
	}
	if original := readOriginalText("last_synced_at"); original != "" {
		if _, err := time.Parse(time.RFC3339Nano, original); err != nil {
			return errors.New("original account sync timestamp is invalid")
		}
	}
	endpoint, err := url.Parse(readOriginalText("endpoint"))
	if err != nil || endpoint == nil || endpoint.Scheme != "https" || !strings.EqualFold(endpoint.Host, host) || endpoint.Path != "/router/api/service" || endpoint.RawPath != "" || endpoint.RawQuery != "" || endpoint.ForceQuery || endpoint.User != nil || endpoint.Fragment != "" {
		return errors.New("original account gateway must match its official environment")
	}
	for _, column := range configurationModuleFpxAccountEncryptedCredentialColumns() {
		var encrypted string
		if string(fields[column]) == "null" || json.Unmarshal(fields[column], &encrypted) != nil {
			return errors.New("original encrypted credential field is required")
		}
		if string(fields["enabled"]) == "true" && column != "access_token_encrypted" && strings.TrimSpace(encrypted) == "" {
			return errors.New("enabled account requires its original encrypted credentials")
		}
	}
	return nil
}

func configurationModuleFpxAccountEncryptedCredentialColumns() []string {
	return []string{"app_key_encrypted", "app_secret_encrypted", "access_token_encrypted"}
}

func (cfg Configuration) validateConfigurationModuleMissingFpxAccountCredentialsWithOriginalBusinessKeys(missing map[string][]json.RawMessage) error {
	if err := validateConfigurationModuleMissingFpxAccountDomainRows(missing); err != nil {
		return err
	}
	for _, row := range missing["shipping_fpx_api_configs"] {
		for _, column := range configurationModuleFpxAccountEncryptedCredentialColumns() {
			encrypted, _ := readBusinessModuleSnapshotRowColumnText(row, column)
			if encrypted == "" {
				continue
			}
			plaintext, err := secretbox.DecryptString(encrypted, strings.TrimSpace(cfg.RecoverySecrets["FPX_API_MASTER_KEY"]))
			if err != nil || strings.TrimSpace(plaintext) == "" {
				return errors.New("4PX 原凭据无法用已绑定业务密钥验证；请核对 FPX_API_MASTER_KEY 后重新演练")
			}
		}
	}
	return nil
}
