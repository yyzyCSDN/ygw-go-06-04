package mailstatus

import (
	"testing"
	"time"
)

func TestRetryPolicyCapsHighAttemptDelay(t *testing.T) {
	policy := RetryPolicy{
		MaxAttempts: 64,
		BaseDelay:   time.Nanosecond,
		MaxDelay:    2 * time.Second,
	}
	attempt := Attempt{Number: 63, Status: StatusDeferred}
	decision := policy.Decide(attempt, &ProviderError{Code: 429})

	if !decision.Retry {
		t.Fatalf("expected attempt 63 to remain retryable: %+v", decision)
	}
	if decision.After != policy.MaxDelay {
		t.Fatalf("expected capped delay %s, got %s", policy.MaxDelay, decision.After)
	}
}
