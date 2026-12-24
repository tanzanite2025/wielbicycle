package translation

import "testing"

func TestTranslationJobStatusAllowsOnlyDeclaredLifecycleTransitions(t *testing.T) {
	testCases := []struct {
		name          string
		currentStatus JobStatus
		nextStatus    JobStatus
		allowed       bool
	}{
		{name: "draft queues", currentStatus: TranslationJobStatusDraft, nextStatus: TranslationJobStatusQueued, allowed: true},
		{name: "running requires review", currentStatus: TranslationJobStatusRunning, nextStatus: TranslationJobStatusReviewRequired, allowed: true},
		{name: "failed retries", currentStatus: TranslationJobStatusFailed, nextStatus: TranslationJobStatusQueued, allowed: true},
		{name: "published cannot restart", currentStatus: TranslationJobStatusPublished, nextStatus: TranslationJobStatusRunning, allowed: false},
		{name: "cancelled cannot restart", currentStatus: TranslationJobStatusCancelled, nextStatus: TranslationJobStatusQueued, allowed: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := CanTransitionTranslationJobStatusTo(testCase.currentStatus, testCase.nextStatus); got != testCase.allowed {
				t.Fatalf("CanTransitionTranslationJobStatusTo(%q, %q) = %t, want %t", testCase.currentStatus, testCase.nextStatus, got, testCase.allowed)
			}
		})
	}
}

func TestTranslationJobItemStatusAllowsRetryOnlyForRetryableFailures(t *testing.T) {
	if !CanTransitionTranslationJobItemStatusTo(TranslationJobItemStatusFailedRetryable, TranslationJobItemStatusQueued) {
		t.Fatal("retryable task item failure should return to queued")
	}
	if CanTransitionTranslationJobItemStatusTo(TranslationJobItemStatusFailedTerminal, TranslationJobItemStatusQueued) {
		t.Fatal("terminal task item failure must not return to queued")
	}
}
