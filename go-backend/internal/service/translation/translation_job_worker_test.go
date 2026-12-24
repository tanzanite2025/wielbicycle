package translation

import (
	"context"
	"errors"
	"fmt"
	"testing"

	translationdomain "commerce-platform/internal/domain/translation"
	translationpkg "commerce-platform/internal/pkg/translation"

	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"
)

func TestTranslationJobWorkerRunsQueuedItemsAndLeavesReviewableDrafts(t *testing.T) {
	repository := newInMemoryTranslationJobRepositoryForWorkerTests()
	repository.jobs[41] = queuedTranslationJobForWorkerTest(41)
	repository.items[41] = []translationdomain.JobItem{queuedTranslationJobItemForWorkerTest(401, 41)}

	providerClient := &recordingTranslationProviderClientForWorkerTests{
		responses: []translationProviderTestResponse{
			{response: translationpkg.TranslationProviderTextResponse{
				TranslatedText: "Hallo",
				ProviderCode:   "azure_translator",
				ProviderModel:  "azure-translator-v3",
			}},
		},
	}
	itemService, err := NewTranslationJobItemService(
		repository,
		providerClient,
		TranslationJobTextValidatorThatAllowsAllResults{},
		NewTranslationJobRetryPolicy(3),
	)
	require.NoError(t, err)
	worker, err := NewTranslationJobWorker(repository, itemService)
	require.NoError(t, err)

	err = worker.RunTranslationJob(context.Background(), 41)
	require.NoError(t, err)

	item := repository.items[41][0]
	require.Equal(t, translationdomain.TranslationJobItemStatusReviewRequired, item.Status)
	require.Equal(t, "Hallo", item.TranslatedText)
	require.Equal(t, 1, item.AttemptCount)
	require.Equal(t, "azure-translator-v3", item.ProviderModel)
	require.Equal(t, "zh_cn", providerClient.requests[0].SourceLocale)
	require.Equal(t, "de", providerClient.requests[0].TargetLocale)
	require.Equal(t, translationpkg.TranslationProviderContentTypePlainText, providerClient.requests[0].ContentType)

	job := repository.jobs[41]
	require.Equal(t, translationdomain.TranslationJobStatusReviewRequired, job.Status)
	require.Equal(t, 1, job.TotalItems)
	require.Equal(t, 1, job.CompletedItems)
	require.Equal(t, 0, job.FailedItems)
	require.NotNil(t, job.StartedAt)
	require.NotNil(t, job.CompletedAt)
}

func TestTranslationJobWorkerRetriesRetryableProviderErrorBeforeCompletingItem(t *testing.T) {
	repository := newInMemoryTranslationJobRepositoryForWorkerTests()
	repository.jobs[42] = queuedTranslationJobForWorkerTest(42)
	repository.items[42] = []translationdomain.JobItem{queuedTranslationJobItemForWorkerTest(402, 42)}

	providerClient := &recordingTranslationProviderClientForWorkerTests{
		responses: []translationProviderTestResponse{
			{err: translationpkg.TranslationProviderError{
				Kind:      translationpkg.TranslationProviderErrorKindRateLimited,
				Retryable: true,
				Message:   "rate limited",
			}},
			{response: translationpkg.TranslationProviderTextResponse{TranslatedText: "Hallo", ProviderModel: "azure-translator-v3"}},
		},
	}
	itemService, err := NewTranslationJobItemService(repository, providerClient, nil, NewTranslationJobRetryPolicy(2))
	require.NoError(t, err)
	worker, err := NewTranslationJobWorker(repository, itemService)
	require.NoError(t, err)

	err = worker.RunTranslationJob(context.Background(), 42)
	require.NoError(t, err)

	require.Len(t, providerClient.requests, 2)
	require.Equal(t, translationdomain.TranslationJobItemStatusReviewRequired, repository.items[42][0].Status)
	require.Equal(t, 2, repository.items[42][0].AttemptCount)
	require.Equal(t, translationdomain.TranslationJobStatusReviewRequired, repository.jobs[42].Status)
}

func TestTranslationJobWorkerMarksTerminalProviderErrorAndValidationErrorAsFailed(t *testing.T) {
	tests := []struct {
		name               string
		providerError      error
		validationMessages []string
		itemStatus         translationdomain.JobItemStatus
	}{
		{
			name: "terminal provider error",
			providerError: translationpkg.TranslationProviderError{
				Kind:      translationpkg.TranslationProviderErrorKindAuthentication,
				Retryable: false,
				Message:   "authentication failed",
			},
			itemStatus: translationdomain.TranslationJobItemStatusFailedTerminal,
		},
		{
			name:               "validation error",
			validationMessages: []string{"protected placeholder is missing"},
			itemStatus:         translationdomain.TranslationJobItemStatusValidationFailed,
		},
	}

	for testIndex, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			jobID := uint(50 + testIndex)
			repository := newInMemoryTranslationJobRepositoryForWorkerTests()
			repository.jobs[jobID] = queuedTranslationJobForWorkerTest(jobID)
			repository.items[jobID] = []translationdomain.JobItem{queuedTranslationJobItemForWorkerTest(jobID+1000, jobID)}
			providerClient := &recordingTranslationProviderClientForWorkerTests{
				responses: []translationProviderTestResponse{{
					response: translationpkg.TranslationProviderTextResponse{TranslatedText: "Hallo"},
					err:      testCase.providerError,
				}},
			}
			validator := TranslationJobTextValidatorFunc(func(_ context.Context, _ translationdomain.JobItem, _ string) []string {
				return testCase.validationMessages
			})
			itemService, err := NewTranslationJobItemService(repository, providerClient, validator, NewTranslationJobRetryPolicy(3))
			require.NoError(t, err)
			worker, err := NewTranslationJobWorker(repository, itemService)
			require.NoError(t, err)

			err = worker.RunTranslationJob(context.Background(), jobID)
			require.NoError(t, err)

			item := repository.items[jobID][0]
			require.Equal(t, testCase.itemStatus, item.Status)
			require.Equal(t, translationdomain.TranslationJobStatusFailed, repository.jobs[jobID].Status)
			require.NotEqual(t, "[]", string(item.ValidationErrors))
		})
	}
}

func TestTranslationJobWorkerRejectsDraftJobWithoutChangingIt(t *testing.T) {
	repository := newInMemoryTranslationJobRepositoryForWorkerTests()
	repository.jobs[60] = queuedTranslationJobForWorkerTest(60)
	repository.jobs[60].Status = translationdomain.TranslationJobStatusDraft
	itemService, err := NewTranslationJobItemService(repository, &recordingTranslationProviderClientForWorkerTests{}, nil, NewTranslationJobRetryPolicy(3))
	require.NoError(t, err)
	worker, err := NewTranslationJobWorker(repository, itemService)
	require.NoError(t, err)

	err = worker.RunTranslationJob(context.Background(), 60)
	require.ErrorContains(t, err, "queued or running")
	require.Equal(t, translationdomain.TranslationJobStatusDraft, repository.jobs[60].Status)
}

type translationProviderTestResponse struct {
	response translationpkg.TranslationProviderTextResponse
	err      error
}

type recordingTranslationProviderClientForWorkerTests struct {
	responses []translationProviderTestResponse
	requests  []translationpkg.TranslationProviderTextRequest
}

func (client *recordingTranslationProviderClientForWorkerTests) TranslateText(_ context.Context, request translationpkg.TranslationProviderTextRequest) (translationpkg.TranslationProviderTextResponse, error) {
	client.requests = append(client.requests, request)
	if len(client.responses) == 0 {
		return translationpkg.TranslationProviderTextResponse{}, errors.New("no test provider response configured")
	}
	response := client.responses[0]
	client.responses = client.responses[1:]
	return response.response, response.err
}

type inMemoryTranslationJobRepositoryForWorkerTests struct {
	jobs  map[uint]*translationdomain.Job
	items map[uint][]translationdomain.JobItem
}

func newInMemoryTranslationJobRepositoryForWorkerTests() *inMemoryTranslationJobRepositoryForWorkerTests {
	return &inMemoryTranslationJobRepositoryForWorkerTests{
		jobs:  make(map[uint]*translationdomain.Job),
		items: make(map[uint][]translationdomain.JobItem),
	}
}

func (repository *inMemoryTranslationJobRepositoryForWorkerTests) CreateTranslationJob(_ context.Context, job *translationdomain.Job) error {
	repository.jobs[job.ID] = job
	return nil
}

func (repository *inMemoryTranslationJobRepositoryForWorkerTests) FindTranslationJobByID(_ context.Context, translationJobID uint) (*translationdomain.Job, error) {
	job, exists := repository.jobs[translationJobID]
	if !exists {
		return nil, errors.New("translation job not found")
	}
	return job, nil
}

func (repository *inMemoryTranslationJobRepositoryForWorkerTests) UpdateTranslationJob(_ context.Context, job *translationdomain.Job) error {
	repository.jobs[job.ID] = job
	return nil
}

func (repository *inMemoryTranslationJobRepositoryForWorkerTests) CreateTranslationJobItems(_ context.Context, items []translationdomain.JobItem) error {
	for _, item := range items {
		repository.items[item.TranslationJobID] = append(repository.items[item.TranslationJobID], item)
	}
	return nil
}

func (repository *inMemoryTranslationJobRepositoryForWorkerTests) FindTranslationJobItems(_ context.Context, translationJobID uint) ([]translationdomain.JobItem, error) {
	items := repository.items[translationJobID]
	clonedItems := make([]translationdomain.JobItem, len(items))
	copy(clonedItems, items)
	return clonedItems, nil
}

func (repository *inMemoryTranslationJobRepositoryForWorkerTests) ClaimNextQueuedTranslationJobItem(_ context.Context, translationJobID uint) (*translationdomain.JobItem, error) {
	items := repository.items[translationJobID]
	for itemIndex := range items {
		if items[itemIndex].Status != translationdomain.TranslationJobItemStatusQueued {
			continue
		}
		items[itemIndex].Status = translationdomain.TranslationJobItemStatusRunning
		items[itemIndex].AttemptCount++
		repository.items[translationJobID] = items
		return &items[itemIndex], nil
	}
	return nil, ErrNoQueuedTranslationJobItem
}

func (repository *inMemoryTranslationJobRepositoryForWorkerTests) UpdateTranslationJobItem(_ context.Context, item *translationdomain.JobItem) error {
	items := repository.items[item.TranslationJobID]
	for itemIndex := range items {
		if items[itemIndex].ID == item.ID {
			items[itemIndex] = *item
			repository.items[item.TranslationJobID] = items
			return nil
		}
	}
	return errors.New("translation job item not found")
}

func queuedTranslationJobForWorkerTest(jobID uint) *translationdomain.Job {
	return &translationdomain.Job{
		ID:              jobID,
		IdempotencyKey:  fmt.Sprintf("job-%d", jobID),
		ResourceType:    translationdomain.TranslationResourceTypeProduct,
		ResourceID:      100,
		SourceLocale:    "zh_cn",
		TargetLocales:   datatypes.JSON([]byte(`["de"]`)),
		TranslationMode: translationdomain.TranslationModeMissingOnly,
		Status:          translationdomain.TranslationJobStatusQueued,
	}
}

func queuedTranslationJobItemForWorkerTest(itemID uint, jobID uint) translationdomain.JobItem {
	return translationdomain.JobItem{
		ID:               itemID,
		TranslationJobID: jobID,
		IdempotencyKey:   fmt.Sprintf("item-%d", itemID),
		ResourceType:     translationdomain.TranslationResourceTypeProduct,
		ResourceID:       100,
		FieldPath:        "name",
		SourceLocale:     "zh_cn",
		TargetLocale:     "de",
		SourceText:       "你好",
		Status:           translationdomain.TranslationJobItemStatusQueued,
	}
}
