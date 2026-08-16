package mailstatus

import "fmt"

type ProviderResponse struct {
	Provider string
	Code     int
	Detail   string
}

func Interpret(response ProviderResponse) (Status, error) {
	switch {
	case response.Code >= 200 && response.Code < 300:
		return StatusDelivered, nil
	case response.Code >= 400 && response.Code < 500:
		return StatusDeferred, &ProviderError{Provider: response.Provider, Code: response.Code, Detail: response.Detail}
	case response.Code >= 500 && response.Code < 600:
		return StatusBounced, &ProviderError{Provider: response.Provider, Code: response.Code, Permanent: true, Detail: response.Detail}
	default:
		return StatusFailed, fmt.Errorf("unsupported provider status %d", response.Code)
	}
}
