package translation

import (
	"context"
	"errors"
	"time"

	translationdomain "commerce-platform/internal/domain/translation"
)

// TranslationJobWorker runs generic translation task items. It has no
// knowledge of resource-specific fields or UI actions.
type TranslationJobWorker struct {
	translationJobRepository  TranslationJobRepository
	translationJobItemService *TranslationJobItemService
	clock                     func() time.Time
}

// NewTranslationJobWorker creates a worker for one-provider task execution.
func NewTranslationJobWorker(
	translationJobRepository TranslationJobRepository,
	translationJobItemService *TranslationJobItemService,
) (*TranslationJobWorker, error) {
	if translationJobRepository == nil {
		return nil, errors.New("translation job repository is required")
	}
	if translationJobItemService == nil {
		return nil, errors.New("translation job item service is required")
	}
	return &TranslationJobWorker{
		translationJobRepository:  translationJobRepository,
		translationJobItemService: translationJobItemService,
		clock:                     time.Now,
	}, nil
}

// RunTranslationJob processes queued items until no queued item remains or
// the context is cancelled. The repository claim operation must be atomic so
// multiple workers cannot execute the same item.
func (worker *TranslationJobWorker) RunTranslationJob(ctx context.Context, translationJobID uint) error {
	translationJob, err := worker.translationJobRepository.FindTranslationJobByID(ctx, translationJobID)
	if err != nil {
		return err
	}
	if translationJob == nil {
		return errors.New("translation job was not found")
	}
	if translationJob.Status != translationdomain.TranslationJobStatusQueued && translationJob.Status != translationdomain.TranslationJobStatusRunning {
		return errors.New("translation job must be queued or running before execution")
	}

	if translationJob.Status == translationdomain.TranslationJobStatusQueued {
		translationJob.Status = translationdomain.TranslationJobStatusRunning
		startedAt := worker.clock()
		translationJob.StartedAt = &startedAt
		if err := worker.translationJobRepository.UpdateTranslationJob(ctx, translationJob); err != nil {
			return err
		}
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		item, err := worker.translationJobRepository.ClaimNextQueuedTranslationJobItem(ctx, translationJobID)
		if errors.Is(err, ErrNoQueuedTranslationJobItem) {
			return worker.finishTranslationJobAfterNoQueuedItems(ctx, translationJob)
		}
		if err != nil {
			return err
		}
		if item == nil {
			return worker.finishTranslationJobAfterNoQueuedItems(ctx, translationJob)
		}

		if err := worker.translationJobItemService.ExecuteClaimedTranslationJobItem(ctx, item); err != nil {
			return err
		}
		if item.Status == translationdomain.TranslationJobItemStatusFailedRetryable {
			item.Status = translationdomain.TranslationJobItemStatusQueued
			if err := worker.translationJobRepository.UpdateTranslationJobItem(ctx, item); err != nil {
				return err
			}
			continue
		}
		if err := worker.refreshTranslationJobProgress(ctx, translationJob); err != nil {
			return err
		}
	}
}

func (worker *TranslationJobWorker) refreshTranslationJobProgress(ctx context.Context, translationJob *translationdomain.Job) error {
	items, err := worker.translationJobRepository.FindTranslationJobItems(ctx, translationJob.ID)
	if err != nil {
		return err
	}
	translationJob.TotalItems = len(items)
	translationJob.CompletedItems = 0
	translationJob.FailedItems = 0
	for _, item := range items {
		switch item.Status {
		case translationdomain.TranslationJobItemStatusReviewRequired, translationdomain.TranslationJobItemStatusPublished:
			translationJob.CompletedItems++
		case translationdomain.TranslationJobItemStatusValidationFailed,
			translationdomain.TranslationJobItemStatusFailedRetryable,
			translationdomain.TranslationJobItemStatusFailedTerminal:
			translationJob.FailedItems++
		}
	}
	return worker.translationJobRepository.UpdateTranslationJob(ctx, translationJob)
}

func (worker *TranslationJobWorker) finishTranslationJobAfterNoQueuedItems(ctx context.Context, translationJob *translationdomain.Job) error {
	if err := worker.refreshTranslationJobProgress(ctx, translationJob); err != nil {
		return err
	}
	items, err := worker.translationJobRepository.FindTranslationJobItems(ctx, translationJob.ID)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.Status == translationdomain.TranslationJobItemStatusQueued || item.Status == translationdomain.TranslationJobItemStatusRunning {
			return nil
		}
	}

	if translationJob.FailedItems > 0 {
		translationJob.Status = translationdomain.TranslationJobStatusFailed
	} else {
		translationJob.Status = translationdomain.TranslationJobStatusReviewRequired
	}
	completedAt := worker.clock()
	translationJob.CompletedAt = &completedAt
	return worker.translationJobRepository.UpdateTranslationJob(ctx, translationJob)
}
