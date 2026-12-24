package app

import (
	"strings"

	"commerce-platform/internal/pkg/config"
	"commerce-platform/internal/pkg/translation"
)

func buildConfiguredHomeSEOTranslationProvider(cfg *config.Config) (translation.BatchTextTranslationProvider, error) {
	accessKeyID := strings.TrimSpace(cfg.VolcengineTranslate.AccessKeyID)
	secretAccessKey := strings.TrimSpace(cfg.VolcengineTranslate.SecretAccessKey)
	switch {
	case accessKeyID != "" && secretAccessKey != "":
		return translation.NewVolcengineTextTranslationClient(accessKeyID, secretAccessKey)
	case accessKeyID != "" || secretAccessKey != "":
		// A partially configured Volcengine account keeps preview unavailable.
		return nil, nil
	case strings.TrimSpace(cfg.AzureTranslator.APIKey) != "":
		return translation.NewAzureTranslatorTextHTTPClient(translation.AzureTranslatorTextHTTPClientConfiguration{
			APIKey:             strings.TrimSpace(cfg.AzureTranslator.APIKey),
			SubscriptionRegion: cfg.AzureTranslator.Region,
		})
	default:
		return nil, nil
	}
}
