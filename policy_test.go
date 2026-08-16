package mailstatus

import (
	"testing"
	"time"
)

func TestRetryPolicyHandlesMissingProviderError(t *testing.T) {
	policy := RetryPolicy{MaxAttempts: 3, BaseDelay: time.Second}
	decision := policy.Decide(Attempt{Status: StatusDeferred, Number: 1}, nil)
	if decision.Retry || decision.Reason != "not-retryable" {
		t.Fatalf("unexpected decision without provider details: %+v", decision)
	}
}

func TestRetryPolicyKeepsBackoffAndAttemptLimit(t *testing.T) {
	policy := RetryPolicy{MaxAttempts: 3, BaseDelay: time.Second, MaxDelay: 1500 * time.Millisecond}
	temporary := &ProviderError{Code: 429}

	decision := policy.Decide(Attempt{Status: StatusDeferred, Number: 2}, temporary)
	if !decision.Retry || decision.After != 1500*time.Millisecond {
		t.Fatalf("unexpected temporary-error backoff: %+v", decision)
	}

	decision = policy.Decide(Attempt{Status: StatusDeferred, Number: 3}, temporary)
	if decision.Retry || decision.Reason != "attempt-limit" {
		t.Fatalf("unexpected attempt-limit decision: %+v", decision)
	}
}
