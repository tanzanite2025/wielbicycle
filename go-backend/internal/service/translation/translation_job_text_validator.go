package translation

import (
	"context"

	translationdomain "commerce-platform/internal/domain/translation"
)

// TranslationJobTextValidator checks a provider result before it is stored as
// a reviewable draft. Content adapters can provide a validator for HTML,
// Markdown, JSON values, or protected placeholders without changing the job
// worker.
type TranslationJobTextValidator interface {
	ValidateTranslationJobItem(ctx context.Context, item translationdomain.JobItem, translatedText string) []string
}

// TranslationJobTextValidatorFunc adapts a function to the validator contract.
type TranslationJobTextValidatorFunc func(ctx context.Context, item translationdomain.JobItem, translatedText string) []string

// ValidateTranslationJobItem calls the adapted validation function.
func (validator TranslationJobTextValidatorFunc) ValidateTranslationJobItem(ctx context.Context, item translationdomain.JobItem, translatedText string) []string {
	return validator(ctx, item, translatedText)
}

// TranslationJobTextValidatorThatAllowsAllResults is the neutral validator for
// the foundation worker. A later content adapter must replace it when a field
// needs structural or placeholder validation.
type TranslationJobTextValidatorThatAllowsAllResults struct{}

// ValidateTranslationJobItem accepts every non-empty provider result.
func (TranslationJobTextValidatorThatAllowsAllResults) ValidateTranslationJobItem(_ context.Context, _ translationdomain.JobItem, translatedText string) []string {
	if translatedText == "" {
		return []string{"translated text is empty"}
	}
	return nil
}
