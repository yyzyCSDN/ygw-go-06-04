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

// serviceRequeryObserver reproduces the downstream-event path: on a delivery
// notification it immediately re-queries the service for the same delivery to
// emit an event carrying the complete attempt history. It records what the
// notification argument carried and what the in-notification re-query observed.
type serviceRequeryObserver struct {
	service  *Service
	notified bool
	changed  Delivery
	queried  Delivery
	queryErr error
}

func (r *serviceRequeryObserver) Changed(ctx context.Context, delivery Delivery) {
	r.notified = true
	r.changed = delivery
	loaded, err := r.service.Delivery(ctx, delivery.Message.ID)
	r.queried = loaded
	r.queryErr = err
}

func TestWebhookNotificationRequerySeesDelivered(t *testing.T) {
	now := time.Unix(100, 0)
	secret := []byte("notify-secret")
	obs := &serviceRequeryObserver{}
	service := NewService(obs, RetryPolicy{MaxAttempts: 3, BaseDelay: time.Minute, MaxDelay: time.Hour}, secret, func() time.Time { return now })
	obs.service = service

	message := Message{ID: "m-delivered", Recipient: "d@example.com", Provider: "ses"}
	if err := service.Register(message); err != nil {
		t.Fatal(err)
	}
	event := WebhookEvent{MessageID: message.ID, Attempt: 1, Code: 250, Detail: "delivered", UnixTime: now.Unix()}
	body, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.HandleWebhook(context.Background(), body, SignWebhook(secret, body)); err != nil {
		t.Fatal(err)
	}

	if !obs.notified {
		t.Fatal("observer was not notified for delivered webhook")
	}
	// The notification argument carries the just-recorded delivered state.
	if obs.changed.Status != StatusDelivered {
		t.Fatalf("notification status = %s, want delivered", obs.changed.Status)
	}
	if len(obs.changed.History) != 1 {
		t.Fatalf("notification history len = %d, want 1", len(obs.changed.History))
	}
	// The re-query performed inside the notification must read the already
	// committed state, not the pre-update pending state with empty history.
	if obs.queryErr != nil {
		t.Fatalf("re-query error inside notification = %v", obs.queryErr)
	}
	if obs.queried.Status != StatusDelivered {
		t.Fatalf("re-query status inside notification = %s, want delivered", obs.queried.Status)
	}
	if len(obs.queried.History) != 1 {
		t.Fatalf("re-query history len inside notification = %d, want 1", len(obs.queried.History))
	}
	if obs.queried.History[0].Code != 250 || obs.queried.History[0].Number != 1 {
		t.Fatalf("re-query attempt inside notification = %+v, want number 1 code 250", obs.queried.History[0])
	}
	// Normal status-update behaviour is unaffected: a Delivery call after the
	// webhook returns the committed state.
	after, err := service.Delivery(context.Background(), message.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != StatusDelivered || len(after.History) != 1 {
		t.Fatalf("post-webhook Delivery = %s / %d attempts, want delivered / 1", after.Status, len(after.History))
	}
}

func TestWebhookNotificationRequerySeesAccumulatedHistory(t *testing.T) {
	now := time.Unix(100, 0)
	secret := []byte("notify-secret")
	obs := &serviceRequeryObserver{}
	service := NewService(obs, RetryPolicy{MaxAttempts: 3, BaseDelay: time.Minute, MaxDelay: time.Hour}, secret, func() time.Time { return now })
	obs.service = service

	message := Message{ID: "m-accum", Recipient: "a@example.com", Provider: "ses"}
	if err := service.Register(message); err != nil {
		t.Fatal(err)
	}
	// First webhook: deferred, schedules a retry but still notifies.
	deferred := WebhookEvent{MessageID: message.ID, Attempt: 1, Code: 429, Detail: "slow down", UnixTime: now.Unix()}
	body, err := json.Marshal(deferred)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.HandleWebhook(context.Background(), body, SignWebhook(secret, body)); err != nil {
		t.Fatal(err)
	}

	// Reset observation to inspect only the second (delivered) notification.
	obs.notified = false
	obs.changed = Delivery{}
	obs.queried = Delivery{}
	obs.queryErr = nil

	// Second webhook: delivered, carries the full attempt history when re-queried.
	delivered := WebhookEvent{MessageID: message.ID, Attempt: 2, Code: 250, Detail: "ok", UnixTime: now.Unix()}
	body2, err := json.Marshal(delivered)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.HandleWebhook(context.Background(), body2, SignWebhook(secret, body2)); err != nil {
		t.Fatal(err)
	}

	if !obs.notified {
		t.Fatal("observer was not notified for delivered webhook")
	}
	if obs.queryErr != nil {
		t.Fatalf("re-query error inside second notification = %v", obs.queryErr)
	}
	if obs.queried.Status != StatusDelivered {
		t.Fatalf("re-query status inside second notification = %s, want delivered", obs.queried.Status)
	}
	if len(obs.queried.History) != 2 {
		t.Fatalf("re-query history len inside second notification = %d, want 2", len(obs.queried.History))
	}
	if obs.queried.History[0].Number != 1 || obs.queried.History[0].Code != 429 {
		t.Fatalf("re-query first attempt = %+v, want number 1 code 429", obs.queried.History[0])
	}
	if obs.queried.History[1].Number != 2 || obs.queried.History[1].Code != 250 {
		t.Fatalf("re-query second attempt = %+v, want number 2 code 250", obs.queried.History[1])
	}
}
