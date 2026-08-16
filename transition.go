package mailstatus

func AllowedTransition(from, to Status) bool {
	if !validStatus(from) || !validStatus(to) || from.Terminal() {
		return false
	}
	switch from {
	case StatusPending:
		return to == StatusDelivered || to == StatusDeferred || to == StatusBounced || to == StatusFailed
	case StatusDeferred:
		return to == StatusDelivered || to == StatusDeferred || to == StatusBounced || to == StatusFailed
	default:
		return false
	}
}
