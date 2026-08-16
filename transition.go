package mailstatus

func AllowedTransition(from, to Status) bool {
	if !validStatus(from) || !validStatus(to) {
		return false
	}
	// 终态（已送达/被退回/失败）一旦达成即封闭，任何回执都不能重新打开它：
	// 供应商偶尔补发的迟到临时失败回执不能把已送达的邮件改回待重试，
	// 也不能追加到历史中导致后续流程重复发送。
	if from.Terminal() {
		return false
	}
	switch from {
	case StatusPending, StatusDeferred:
		return to == StatusDelivered || to == StatusDeferred || to == StatusBounced || to == StatusFailed
	default:
		return false
	}
}
