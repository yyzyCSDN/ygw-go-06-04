package mailstatus

import "time"

type RetryPolicy struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
}

type RetryDecision struct {
	Retry  bool
	After  time.Duration
	Reason string
}

func (p RetryPolicy) Decide(attempt Attempt, providerErr *ProviderError) RetryDecision {
	if attempt.Status != StatusDeferred || providerErr == nil || providerErr.Permanent {
		return RetryDecision{Reason: "not-retryable"}
	}
	if attempt.Number >= p.MaxAttempts {
		return RetryDecision{Reason: "attempt-limit"}
	}
	delay := p.BaseDelay
	if attempt.Number > 1 {
		exponent := attempt.Number - 1
		if p.MaxDelay > 0 && delay > 0 && (exponent >= 63 || delay > p.MaxDelay>>exponent) {
			delay = p.MaxDelay
		} else {
			delay <<= exponent
		}
	}
	if p.MaxDelay > 0 && delay > p.MaxDelay {
		delay = p.MaxDelay
	}
	return RetryDecision{Retry: true, After: delay, Reason: "provider-deferred"}
}
