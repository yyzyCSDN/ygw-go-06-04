package mailstatus

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestDeferredWebhookSchedulesRetry(t *testing.T) {
	now := time.Unix(100, 0)
	secret := []byte("test-secret")
	service := NewService(nil, RetryPolicy{MaxAttempts: 3, BaseDelay: time.Minute, MaxDelay: time.Hour}, secret, func() time.Time { return now })
	message := Message{ID: "m-2", Recipient: "b@example.com", Provider: "ses"}
	if err := service.Register(message); err != nil {
		t.Fatal(err)
	}
	event := WebhookEvent{MessageID: message.ID, Attempt: 1, Code: 429, Detail: "slow down", UnixTime: now.Unix()}
	body, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.HandleWebhook(context.Background(), body, SignWebhook(secret, body)); err != nil {
		t.Fatal(err)
	}
	jobs := service.DueRetries(now.Add(time.Minute))
	if len(jobs) != 1 || jobs[0].Attempt != 2 {
		t.Fatalf("unexpected retry jobs: %+v", jobs)
	}
}

func TestWebhookRejectsInvalidSignature(t *testing.T) {
	service := NewService(nil, RetryPolicy{}, []byte("correct"), time.Now)
	if err := service.HandleWebhook(context.Background(), []byte(`{"message_id":"m"}`), SignWebhook([]byte("wrong"), []byte(`{"message_id":"m"}`))); err != ErrInvalidSignature {
		t.Fatalf("expected signature error, got %v", err)
	}
}
