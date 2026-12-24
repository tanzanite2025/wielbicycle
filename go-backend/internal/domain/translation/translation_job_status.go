package translation

// JobStatus describes the lifecycle of a complete translation job.
type JobStatus string

const (
	TranslationJobStatusDraft          JobStatus = "draft"
	TranslationJobStatusQueued         JobStatus = "queued"
	TranslationJobStatusRunning        JobStatus = "running"
	TranslationJobStatusReviewRequired JobStatus = "review_required"
	TranslationJobStatusPublished      JobStatus = "published"
	TranslationJobStatusFailed         JobStatus = "failed"
	TranslationJobStatusCancelled      JobStatus = "cancelled"
)

// CanTransitionTranslationJobStatusTo reports whether a job may move from its
// current lifecycle status to the requested next status. Persistence code will
// enforce this contract when the job tables are added in the next step.
func CanTransitionTranslationJobStatusTo(currentStatus, nextStatus JobStatus) bool {
	if currentStatus == nextStatus {
		return true
	}

	switch currentStatus {
	case TranslationJobStatusDraft:
		return nextStatus == TranslationJobStatusQueued || nextStatus == TranslationJobStatusCancelled
	case TranslationJobStatusQueued:
		return nextStatus == TranslationJobStatusRunning || nextStatus == TranslationJobStatusCancelled
	case TranslationJobStatusRunning:
		return nextStatus == TranslationJobStatusReviewRequired ||
			nextStatus == TranslationJobStatusFailed ||
			nextStatus == TranslationJobStatusCancelled
	case TranslationJobStatusReviewRequired:
		return nextStatus == TranslationJobStatusPublished ||
			nextStatus == TranslationJobStatusRunning ||
			nextStatus == TranslationJobStatusCancelled
	case TranslationJobStatusFailed:
		return nextStatus == TranslationJobStatusQueued || nextStatus == TranslationJobStatusCancelled
	case TranslationJobStatusPublished, TranslationJobStatusCancelled:
		return false
	default:
		return false
	}
}

// IsTerminalTranslationJobStatus reports whether the job cannot transition to
// another status without creating a new job or a later version.
func IsTerminalTranslationJobStatus(status JobStatus) bool {
	return status == TranslationJobStatusPublished || status == TranslationJobStatusCancelled
}
