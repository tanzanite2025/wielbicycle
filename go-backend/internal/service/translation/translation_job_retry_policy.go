package translation

import (
	"errors"

	translationdomain "commerce-platform/internal/domain/translation"
	translationpkg "commerce-platform/internal/pkg/translation"
)

// TranslationJobRetryPolicy defines the maximum number of provider attempts
// for one task item. The policy is independent of any specific provider.
type TranslationJobRetryPolicy struct {
	MaximumAttempts int
}

// NewTranslationJobRetryPolicy creates a retry policy with a safe default.
func NewTranslationJobRetryPolicy(maximumAttempts int) TranslationJobRetryPolicy {
	if maximumAttempts < 1 {
		maximumAttempts = 3
	}
	return TranslationJobRetryPolicy{MaximumAttempts: maximumAttempts}
}

// ShouldRetryTranslationJobItem reports whether a provider failure can be
// retried for the current item.
func (policy TranslationJobRetryPolicy) ShouldRetryTranslationJobItem(item translationdomain.JobItem, providerError error) bool {
	if item.AttemptCount >= policy.MaximumAttempts {
		return false
	}

	var normalizedError translationpkg.TranslationProviderError
	if !errors.As(providerError, &normalizedError) {
		return false
	}
	return normalizedError.Retryable
}
