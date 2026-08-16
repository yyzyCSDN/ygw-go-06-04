package mailstatus

import (
	"testing"
	"time"
)

func TestDecideNilProviderErrorIsNotRetryable(t *testing.T) {
	// A deferred delivery record may carry only a status and an attempt
	// number with no attached provider error detail. Such records must not
	// cause a panic; they are safely treated as not-retryable.
	policy := RetryPolicy{MaxAttempts: 3, BaseDelay: time.Minute, MaxDelay: time.Hour}
	attempt := Attempt{Number: 1, Status: StatusDeferred}

	decision := policy.Decide(attempt, nil)

	if decision.Retry {
		t.Fatalf("nil provider error must not be retryable, got %+v", decision)
	}
	if decision.Reason != "not-retryable" {
		t.Fatalf("expected reason not-retryable, got %q", decision.Reason)
	}
	if decision.After != 0 {
		t.Fatalf("expected zero delay for non-retryable decision, got %v", decision.After)
	}
}

func TestDecidePreservesTemporaryBackoff(t *testing.T) {
	policy := RetryPolicy{MaxAttempts: 5, BaseDelay: time.Minute, MaxDelay: time.Hour}
	cases := []struct {
		number int
		want   time.Duration
	}{
		{1, time.Minute},
		{2, 2 * time.Minute},
		{3, 4 * time.Minute},
	}
	for _, c := range cases {
		attempt := Attempt{Number: c.number, Status: StatusDeferred}
		providerErr := &ProviderError{Provider: "ses", Code: 429, Detail: "slow down"}
		decision := policy.Decide(attempt, providerErr)
		if !decision.Retry {
			t.Fatalf("attempt %d: expected retry, got %+v", c.number, decision)
		}
		if decision.After != c.want {
			t.Fatalf("attempt %d: expected delay %v, got %v", c.number, c.want, decision.After)
		}
		if decision.Reason != "provider-deferred" {
			t.Fatalf("attempt %d: expected reason provider-deferred, got %q", c.number, decision.Reason)
		}
	}
}

func TestDecideRespectsAttemptLimit(t *testing.T) {
	policy := RetryPolicy{MaxAttempts: 3, BaseDelay: time.Minute, MaxDelay: time.Hour}
	attempt := Attempt{Number: 3, Status: StatusDeferred}
	providerErr := &ProviderError{Provider: "ses", Code: 429, Detail: "slow down"}

	decision := policy.Decide(attempt, providerErr)

	if decision.Retry {
		t.Fatalf("attempt at limit must not retry, got %+v", decision)
	}
	if decision.Reason != "attempt-limit" {
		t.Fatalf("expected reason attempt-limit, got %q", decision.Reason)
	}
}

func TestDecideRespectsMaxDelayCap(t *testing.T) {
	policy := RetryPolicy{MaxAttempts: 10, BaseDelay: time.Hour, MaxDelay: 2 * time.Hour}
	attempt := Attempt{Number: 5, Status: StatusDeferred} // uncapped would be 16h
	providerErr := &ProviderError{Provider: "ses", Code: 429, Detail: "slow down"}

	decision := policy.Decide(attempt, providerErr)

	if !decision.Retry {
		t.Fatalf("expected retry under cap, got %+v", decision)
	}
	if decision.After != 2*time.Hour {
		t.Fatalf("expected delay capped at 2h, got %v", decision.After)
	}
}

func TestDecidePermanentErrorIsNotRetryable(t *testing.T) {
	policy := RetryPolicy{MaxAttempts: 3, BaseDelay: time.Minute, MaxDelay: time.Hour}
	attempt := Attempt{Number: 1, Status: StatusDeferred}
	providerErr := &ProviderError{Provider: "ses", Code: 550, Permanent: true, Detail: "mailbox gone"}

	decision := policy.Decide(attempt, providerErr)

	if decision.Retry {
		t.Fatalf("permanent error must not be retryable, got %+v", decision)
	}
	if decision.Reason != "not-retryable" {
		t.Fatalf("expected reason not-retryable, got %q", decision.Reason)
	}
}

func TestDecideNonDeferredStatusIsNotRetryable(t *testing.T) {
	policy := RetryPolicy{MaxAttempts: 3, BaseDelay: time.Minute, MaxDelay: time.Hour}
	providerErr := &ProviderError{Provider: "ses", Code: 429, Detail: "slow down"}
	for _, status := range []Status{StatusPending, StatusDelivered, StatusBounced, StatusFailed} {
		attempt := Attempt{Number: 1, Status: status}
		decision := policy.Decide(attempt, providerErr)
		if decision.Retry {
			t.Fatalf("status %s must not be retryable, got %+v", status, decision)
		}
		if decision.Reason != "not-retryable" {
			t.Fatalf("status %s: expected reason not-retryable, got %q", status, decision.Reason)
		}
	}
}
