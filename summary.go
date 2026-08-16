package mailstatus

type Summary struct {
	Total     int
	Delivered int
	Deferred  int
	Bounced   int
	Failed    int
}

func Summarize(deliveries []Delivery) Summary {
	summary := Summary{Total: len(deliveries)}
	for _, delivery := range deliveries {
		switch delivery.Status {
		case StatusDelivered:
			summary.Delivered++
		case StatusDeferred:
			summary.Deferred++
		case StatusBounced:
			summary.Bounced++
		case StatusFailed:
			summary.Failed++
		}
	}
	return summary
}
