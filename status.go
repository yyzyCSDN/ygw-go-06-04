package mailstatus

type Status string

const (
	StatusPending   Status = "pending"
	StatusDelivered Status = "delivered"
	StatusDeferred  Status = "deferred"
	StatusBounced   Status = "bounced"
	StatusFailed    Status = "failed"
)

func (s Status) Terminal() bool {
	return s == StatusDelivered || s == StatusBounced || s == StatusFailed
}

func validStatus(status Status) bool {
	switch status {
	case StatusPending, StatusDelivered, StatusDeferred, StatusBounced, StatusFailed:
		return true
	default:
		return false
	}
}
