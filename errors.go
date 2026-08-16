package mailstatus

import (
	"errors"
	"fmt"
)

var (
	ErrMessageNotFound   = errors.New("mail message not found")
	ErrInvalidMessage    = errors.New("invalid mail message")
	ErrInvalidAttempt    = errors.New("invalid delivery attempt")
	ErrInvalidTransition = errors.New("invalid delivery transition")
	ErrInvalidSignature  = errors.New("invalid webhook signature")
)

type ProviderError struct {
	Provider  string
	Code      int
	Permanent bool
	Detail    string
}

func (e *ProviderError) Error() string {
	return fmt.Sprintf("provider %s returned %d: %s", e.Provider, e.Code, e.Detail)
}
