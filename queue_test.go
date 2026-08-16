package mailstatus

import (
	"testing"
	"time"
)

func TestRetryQueueReturnsEarlierJobBeforeFutureJob(t *testing.T) {
	queue := &RetryQueue{}
	now := time.Unix(100, 0)
	queue.Schedule(RetryJob{MessageID: "late", Attempt: 2, DueAt: now.Add(10 * time.Minute)})
	queue.Schedule(RetryJob{MessageID: "early", Attempt: 2, DueAt: now.Add(time.Minute)})

	due := queue.Due(now.Add(2 * time.Minute))
	if len(due) != 1 || due[0].MessageID != "early" {
		t.Fatalf("expected only early job, got %+v", due)
	}
	remaining := queue.Due(now.Add(11 * time.Minute))
	if len(remaining) != 1 || remaining[0].MessageID != "late" {
		t.Fatalf("expected only late job, got %+v", remaining)
	}
}
