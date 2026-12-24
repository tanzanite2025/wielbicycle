package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	translationdomain "commerce-platform/internal/domain/translation"
	"commerce-platform/internal/pkg/secretbox"
	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/repository"
)

const activeVolcengineTranslationSecretReference = "volcengine_translate/active"

var (
	ErrIncompleteVolcengineCredentials       = errors.New("请同时填写 Access Key ID 和 Secret Access Key")
	ErrTranslationCredentialMasterKeyMissing = errors.New("服务端尚未配置凭据加密主密钥")
)

type VolcengineTranslationCredentialStatus struct {
	Source    string     `json:"source"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

type VolcengineTranslationCredentials struct {
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
}

type VolcengineTranslationCredentialService struct {
	secrets         *repository.EncryptedTranslationProviderSecretRepository
	masterKey       string
	startupProvider translation.BatchTextTranslationProvider
}

func NewVolcengineTranslationCredentialService(secrets *repository.EncryptedTranslationProviderSecretRepository, masterKey string, startupProvider translation.BatchTextTranslationProvider) *VolcengineTranslationCredentialService {
	return &VolcengineTranslationCredentialService{secrets: secrets, masterKey: masterKey, startupProvider: startupProvider}
}

func (s *VolcengineTranslationCredentialService) VolcengineCredentialStatus(ctx context.Context) (VolcengineTranslationCredentialStatus, error) {
	record, err := s.secrets.FindByReference(ctx, activeVolcengineTranslationSecretReference)
	if err != nil {
		return VolcengineTranslationCredentialStatus{}, err
	}
	if record != nil {
		return VolcengineTranslationCredentialStatus{Source: "admin", UpdatedAt: &record.UpdatedAt}, nil
	}
	if _, ok := s.startupProvider.(*translation.VolcengineTextTranslationClient); ok {
		return VolcengineTranslationCredentialStatus{Source: "server"}, nil
	}
	return VolcengineTranslationCredentialStatus{Source: "unconfigured"}, nil
}

func (s *VolcengineTranslationCredentialService) ReplaceVolcengineCredentials(ctx context.Context, credentials VolcengineTranslationCredentials) (VolcengineTranslationCredentialStatus, error) {
	credentials.AccessKeyID = strings.TrimSpace(credentials.AccessKeyID)
	credentials.SecretAccessKey = strings.TrimSpace(credentials.SecretAccessKey)
	if credentials.AccessKeyID == "" || credentials.SecretAccessKey == "" {
		return VolcengineTranslationCredentialStatus{}, ErrIncompleteVolcengineCredentials
	}
	if err := translation.ValidateVolcengineTranslationCredentialFormat(credentials.AccessKeyID, credentials.SecretAccessKey); err != nil {
		return VolcengineTranslationCredentialStatus{}, err
	}
	if strings.TrimSpace(s.masterKey) == "" {
		return VolcengineTranslationCredentialStatus{}, ErrTranslationCredentialMasterKeyMissing
	}
	payload, err := json.Marshal(credentials)
	if err != nil {
		return VolcengineTranslationCredentialStatus{}, err
	}
	encrypted, err := secretbox.EncryptString(string(payload), s.masterKey)
	if err != nil {
		return VolcengineTranslationCredentialStatus{}, err
	}
	record := translationdomain.EncryptedProviderSecret{SecretReference: activeVolcengineTranslationSecretReference, EncryptedValue: encrypted}
	if err = s.secrets.ReplaceByReference(ctx, &record); err != nil {
		return VolcengineTranslationCredentialStatus{}, err
	}
	return VolcengineTranslationCredentialStatus{Source: "admin", UpdatedAt: &record.UpdatedAt}, nil
}

// Resolve once per preview so all target languages use the same credential pair.
func (s *VolcengineTranslationCredentialService) TranslateTextsToLocales(ctx context.Context, request translation.BatchTextTranslationRequest) (map[string][]string, error) {
	record, err := s.secrets.FindByReference(ctx, activeVolcengineTranslationSecretReference)
	if err != nil {
		return nil, err
	}
	provider := s.startupProvider
	if record != nil {
		plaintext, err := secretbox.DecryptString(record.EncryptedValue, s.masterKey)
		if err != nil {
			return nil, errors.New("could not decrypt Volcengine translation credentials")
		}
		var credentials VolcengineTranslationCredentials
		if err := json.Unmarshal([]byte(plaintext), &credentials); err != nil {
			return nil, errors.New("invalid stored Volcengine translation credentials")
		}
		provider, err = translation.NewVolcengineTextTranslationClient(credentials.AccessKeyID, credentials.SecretAccessKey)
		if err != nil {
			return nil, err
		}
	}
	if provider == nil {
		return nil, ErrHomeSEOTranslationProviderUnavailable
	}
	return provider.TranslateTextsToLocales(ctx, request)
}
