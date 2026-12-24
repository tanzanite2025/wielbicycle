package translation

import (
	"context"
	"encoding/json"
	"errors"

	translationdomain "commerce-platform/internal/domain/translation"
	translationpkg "commerce-platform/internal/pkg/translation"
)

// TranslationJobItemService executes one claimed task item through one
// provider client and persists the result or normalized failure state.
type TranslationJobItemService struct {
	translationJobRepository    TranslationJobRepository
	translationProviderClient   translationpkg.TranslationProviderClient
	translationJobTextValidator TranslationJobTextValidator
	translationJobRetryPolicy   TranslationJobRetryPolicy
}

// NewTranslationJobItemService creates the generic item executor. It does not
// know which product, article, FAQ, or button requested the item.
func NewTranslationJobItemService(
	translationJobRepository TranslationJobRepository,
	translationProviderClient translationpkg.TranslationProviderClient,
	translationJobTextValidator TranslationJobTextValidator,
	translationJobRetryPolicy TranslationJobRetryPolicy,
) (*TranslationJobItemService, error) {
	if translationJobRepository == nil {
		return nil, errors.New("translation job repository is required")
	}
	if translationProviderClient == nil {
		return nil, errors.New("translation provider client is required")
	}
	if translationJobTextValidator == nil {
		translationJobTextValidator = TranslationJobTextValidatorThatAllowsAllResults{}
	}
	if translationJobRetryPolicy.MaximumAttempts < 1 {
		translationJobRetryPolicy = NewTranslationJobRetryPolicy(3)
	}

	return &TranslationJobItemService{
		translationJobRepository:    translationJobRepository,
		translationProviderClient:   translationProviderClient,
		translationJobTextValidator: translationJobTextValidator,
		translationJobRetryPolicy:   translationJobRetryPolicy,
	}, nil
}

// ExecuteClaimedTranslationJobItem translates a task item that has already
// been atomically claimed and marked running by the repository.
func (service *TranslationJobItemService) ExecuteClaimedTranslationJobItem(ctx context.Context, item *translationdomain.JobItem) error {
	if item == nil {
		return errors.New("translation job item is required")
	}
	if item.Status != translationdomain.TranslationJobItemStatusRunning {
		return errors.New("translation job item must be running before execution")
	}

	providerResponse, providerError := service.translationProviderClient.TranslateText(ctx, translationpkg.TranslationProviderTextRequest{
		SourceLocale:   item.SourceLocale,
		TargetLocale:   item.TargetLocale,
		Text:           item.SourceText,
		ContentType:    translationpkg.TranslationProviderContentTypePlainText,
		IdempotencyKey: item.IdempotencyKey,
	})
	if providerError != nil {
		item.Status = translationdomain.TranslationJobItemStatusFailedTerminal
		if service.translationJobRetryPolicy.ShouldRetryTranslationJobItem(*item, providerError) {
			item.Status = translationdomain.TranslationJobItemStatusFailedRetryable
		}
		item.ValidationErrors = marshalTranslationJobItemDiagnostics([]string{providerError.Error()})
		return service.translationJobRepository.UpdateTranslationJobItem(ctx, item)
	}

	validationErrors := service.translationJobTextValidator.ValidateTranslationJobItem(ctx, *item, providerResponse.TranslatedText)
	item.TranslatedText = providerResponse.TranslatedText
	item.ProviderModel = providerResponse.ProviderModel
	item.ValidationErrors = marshalTranslationJobItemDiagnostics(validationErrors)
	if len(validationErrors) > 0 {
		item.Status = translationdomain.TranslationJobItemStatusValidationFailed
	} else {
		item.Status = translationdomain.TranslationJobItemStatusReviewRequired
	}
	return service.translationJobRepository.UpdateTranslationJobItem(ctx, item)
}

func marshalTranslationJobItemDiagnostics(diagnostics []string) []byte {
	if diagnostics == nil {
		diagnostics = []string{}
	}
	serializedDiagnostics, err := json.Marshal(diagnostics)
	if err != nil {
		return []byte("[]")
	}
	return serializedDiagnostics
}
