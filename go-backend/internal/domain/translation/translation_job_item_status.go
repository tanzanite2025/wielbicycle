package translation

// JobItemStatus describes the lifecycle of one field and target-locale pair.
type JobItemStatus string

const (
	TranslationJobItemStatusQueued           JobItemStatus = "queued"
	TranslationJobItemStatusRunning          JobItemStatus = "running"
	TranslationJobItemStatusReviewRequired   JobItemStatus = "review_required"
	TranslationJobItemStatusValidationFailed JobItemStatus = "validation_failed"
	TranslationJobItemStatusFailedRetryable  JobItemStatus = "failed_retryable"
	TranslationJobItemStatusFailedTerminal   JobItemStatus = "failed_terminal"
	TranslationJobItemStatusPublished        JobItemStatus = "published"
	TranslationJobItemStatusCancelled        JobItemStatus = "cancelled"
)

// CanTransitionTranslationJobItemStatusTo reports whether one task item may
// move from its current status to the requested next status.
func CanTransitionTranslationJobItemStatusTo(currentStatus, nextStatus JobItemStatus) bool {
	if currentStatus == nextStatus {
		return true
	}

	switch currentStatus {
	case TranslationJobItemStatusQueued:
		return nextStatus == TranslationJobItemStatusRunning || nextStatus == TranslationJobItemStatusCancelled
	case TranslationJobItemStatusRunning:
		return nextStatus == TranslationJobItemStatusReviewRequired ||
			nextStatus == TranslationJobItemStatusValidationFailed ||
			nextStatus == TranslationJobItemStatusFailedRetryable ||
			nextStatus == TranslationJobItemStatusFailedTerminal ||
			nextStatus == TranslationJobItemStatusCancelled
	case TranslationJobItemStatusReviewRequired:
		return nextStatus == TranslationJobItemStatusPublished ||
			nextStatus == TranslationJobItemStatusRunning ||
			nextStatus == TranslationJobItemStatusCancelled
	case TranslationJobItemStatusValidationFailed, TranslationJobItemStatusFailedRetryable:
		return nextStatus == TranslationJobItemStatusQueued || nextStatus == TranslationJobItemStatusCancelled
	case TranslationJobItemStatusFailedTerminal, TranslationJobItemStatusPublished, TranslationJobItemStatusCancelled:
		return false
	default:
		return false
	}
}

// IsTerminalTranslationJobItemStatus reports whether a task item cannot
// transition to another status without a new item or a new translation job.
func IsTerminalTranslationJobItemStatus(status JobItemStatus) bool {
	return status == TranslationJobItemStatusFailedTerminal ||
		status == TranslationJobItemStatusPublished ||
		status == TranslationJobItemStatusCancelled
}
