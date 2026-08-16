package mailstatus

func AllowedTransition(from, to Status) bool {
	if !validStatus(from) || !validStatus(to) {
		return false
	}
	switch from {
	case StatusPending, StatusDelivered:
		return to == StatusDelivered || to == StatusDeferred || to == StatusBounced || to == StatusFailed
	case StatusDeferred:
		return to == StatusDelivered || to == StatusDeferred || to == StatusBounced || to == StatusFailed
	default:
		return false
	}
}
