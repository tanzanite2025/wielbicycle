package translation

import (
	"context"
	"errors"

	translationdomain "commerce-platform/internal/domain/translation"
)

// ErrNoQueuedTranslationJobItem indicates that a job currently has no item
// that this worker can claim. It is not a task failure.
var ErrNoQueuedTranslationJobItem = errors.New("no queued translation job item")

// TranslationProviderConfigurationRepository persists provider settings and
// leaves secret resolution to the provider credential boundary.
type TranslationProviderConfigurationRepository interface {
	CreateProviderConfiguration(ctx context.Context, configuration *translationdomain.ProviderConfiguration) error
	FindProviderConfigurationByID(ctx context.Context, providerConfigurationID uint) (*translationdomain.ProviderConfiguration, error)
	ListEnabledProviderConfigurations(ctx context.Context) ([]translationdomain.ProviderConfiguration, error)
}

// TranslationJobRepository persists jobs and job items. The service layer uses
// this contract so task orchestration remains independent from GORM details.
type TranslationJobRepository interface {
	CreateTranslationJob(ctx context.Context, job *translationdomain.Job) error
	FindTranslationJobByID(ctx context.Context, translationJobID uint) (*translationdomain.Job, error)
	UpdateTranslationJob(ctx context.Context, job *translationdomain.Job) error
	CreateTranslationJobItems(ctx context.Context, items []translationdomain.JobItem) error
	FindTranslationJobItems(ctx context.Context, translationJobID uint) ([]translationdomain.JobItem, error)
	ClaimNextQueuedTranslationJobItem(ctx context.Context, translationJobID uint) (*translationdomain.JobItem, error)
	UpdateTranslationJobItem(ctx context.Context, item *translationdomain.JobItem) error
}

// TranslationGlossaryTermRepository reads the active glossary entries used to
// protect terminology before a provider request is sent.
type TranslationGlossaryTermRepository interface {
	ListEnabledGlossaryTerms(ctx context.Context, sourceLocale, targetLocale string) ([]translationdomain.GlossaryTerm, error)
}
