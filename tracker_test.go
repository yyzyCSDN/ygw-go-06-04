package mailstatus

import (
	"context"
	"errors"
	"testing"
	"time"
)

type trackerObserverFunc func(context.Context, Delivery)

func (f trackerObserverFunc) Changed(ctx context.Context, delivery Delivery) {
	f(ctx, delivery)
}

func TestTrackerRecordsIndependentHistory(t *testing.T) {
	tracker := NewTracker(nil)
	message := Message{ID: "m-1", Recipient: "a@example.com", Provider: "mailgun"}
	if err := tracker.Register(message); err != nil {
		t.Fatal(err)
	}
	attempt := Attempt{MessageID: message.ID, Number: 1, Status: StatusDeferred, Code: 429, At: time.Unix(1, 0)}
	if err := tracker.Record(context.Background(), attempt); err != nil {
		t.Fatal(err)
	}
	loaded, err := tracker.Get(context.Background(), message.ID)
	if err != nil {
		t.Fatal(err)
	}
	loaded.History[0].Detail = "changed"
	again, err := tracker.Get(context.Background(), message.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.History[0].Detail != "" {
		t.Fatal("history was mutated through caller")
	}
	if err := tracker.Record(context.Background(), attempt); !errors.Is(err, ErrInvalidAttempt) {
		t.Fatalf("expected attempt number validation, got %v", err)
	}
}

func TestTrackerCommitsDeliveryBeforeNotifyingObserver(t *testing.T) {
	var tracker *Tracker
	var observed Delivery
	var observedErr error
	tracker = NewTracker(trackerObserverFunc(func(ctx context.Context, delivery Delivery) {
		observed, observedErr = tracker.Get(ctx, delivery.Message.ID)
	}))

	message := Message{ID: "m-2", Recipient: "observer@example.com", Provider: "smtp"}
	if err := tracker.Register(message); err != nil {
		t.Fatal(err)
	}
	attempt := Attempt{MessageID: message.ID, Number: 1, Status: StatusDelivered}
	if err := tracker.Record(context.Background(), attempt); err != nil {
		t.Fatal(err)
	}
	if observedErr != nil {
		t.Fatal(observedErr)
	}
	if observed.Status != StatusDelivered {
		t.Fatalf("observer read status %q, want %q", observed.Status, StatusDelivered)
	}
	if len(observed.History) != 1 || observed.History[0].Number != attempt.Number {
		t.Fatalf("observer read history %+v, want committed attempt 1", observed.History)
	}
}
