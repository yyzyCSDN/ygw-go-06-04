package mailstatus

import (
	"context"
	"encoding/json"
	"errors"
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

// 已送达邮件收到供应商迟到的临时失败回执时：状态保持已送达、历史不变、
// 且不得排入重试任务导致后续重复发送。
func TestLateDeferredWebhookDoesNotReopenDelivered(t *testing.T) {
	now := time.Unix(1000, 0)
	secret := []byte("test-secret")
	policy := RetryPolicy{MaxAttempts: 3, BaseDelay: time.Minute, MaxDelay: time.Hour}
	service := NewService(nil, policy, secret, func() time.Time { return now })
	message := Message{ID: "m-late", Recipient: "b@example.com", Provider: "ses"}
	if err := service.Register(message); err != nil {
		t.Fatal(err)
	}

	// 先送达：投递成功回执。
	delivered := WebhookEvent{MessageID: message.ID, Attempt: 1, Code: 250, Detail: "accepted", UnixTime: now.Unix()}
	body, err := json.Marshal(delivered)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.HandleWebhook(context.Background(), body, SignWebhook(secret, body)); err != nil {
		t.Fatal(err)
	}

	// 供应商补发的迟到临时失败回执（attempt 号顺延）。
	lateDeferred := WebhookEvent{MessageID: message.ID, Attempt: 2, Code: 429, Detail: "slow down", UnixTime: now.Unix()}
	body, err = json.Marshal(lateDeferred)
	if err != nil {
		t.Fatal(err)
	}
	err = service.HandleWebhook(context.Background(), body, SignWebhook(secret, body))
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition for late deferred receipt, got %v", err)
	}

	// 状态与历史保持原样。
	delivery, err := service.Delivery(context.Background(), message.ID)
	if err != nil {
		t.Fatal(err)
	}
	if delivery.Status != StatusDelivered {
		t.Fatalf("status reopened to %s, want delivered", delivery.Status)
	}
	if len(delivery.History) != 1 {
		t.Fatalf("history grew to %d entries, want 1", len(delivery.History))
	}
	if delivery.History[0].Status != StatusDelivered || delivery.History[0].Number != 1 {
		t.Fatalf("history entry changed to %+v, want original delivered attempt", delivery.History[0])
	}

	// 迟到回执不得排入任何重试任务。
	if jobs := service.DueRetries(now.Add(time.Hour)); len(jobs) != 0 {
		t.Fatalf("expected no retry jobs after late receipt, got %+v", jobs)
	}
}
