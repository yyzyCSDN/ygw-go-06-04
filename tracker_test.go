package mailstatus

import (
	"context"
	"errors"
	"testing"
	"time"
)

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

// requeryObserver mirrors the downstream-event path: when notified about a
// delivery change it immediately re-queries the same delivery to build an
// event carrying the complete attempt history. It records what the notification
// argument carried and what the in-notification re-query observed.
type requeryObserver struct {
	tracker  *Tracker
	notified bool
	changed  Delivery
	queried  Delivery
	queryErr error
}

func (r *requeryObserver) Changed(ctx context.Context, delivery Delivery) {
	r.notified = true
	r.changed = delivery
	loaded, err := r.tracker.Get(ctx, delivery.Message.ID)
	r.queried = loaded
	r.queryErr = err
}

func TestObserverRequerySeesCommittedState(t *testing.T) {
	obs := &requeryObserver{}
	tracker := NewTracker(obs)
	obs.tracker = tracker

	message := Message{ID: "m-notify", Recipient: "notify@example.com", Provider: "mailgun"}
	if err := tracker.Register(message); err != nil {
		t.Fatal(err)
	}
	attempt := Attempt{MessageID: message.ID, Number: 1, Status: StatusDelivered, Code: 250, Detail: "delivered", At: time.Unix(2, 0)}
	if err := tracker.Record(context.Background(), attempt); err != nil {
		t.Fatal(err)
	}

	if !obs.notified {
		t.Fatal("observer was not notified")
	}
	// The notification argument must carry the just-recorded state.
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
	if obs.queried.History[0].Number != 1 || obs.queried.History[0].Code != 250 {
		t.Fatalf("re-query attempt inside notification = %+v, want number 1 code 250", obs.queried.History[0])
	}
	// Normal status-update behaviour is unaffected: a Get after Record still
	// returns the committed state.
	after, err := tracker.Get(context.Background(), message.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != StatusDelivered || len(after.History) != 1 {
		t.Fatalf("post-record Get = %s / %d attempts, want delivered / 1", after.Status, len(after.History))
	}
}

func TestObserverRequerySeesAccumulatedHistory(t *testing.T) {
	obs := &requeryObserver{}
	tracker := NewTracker(obs)
	obs.tracker = tracker

	message := Message{ID: "m-accum", Recipient: "accum@example.com", Provider: "ses"}
	if err := tracker.Register(message); err != nil {
		t.Fatal(err)
	}
	first := Attempt{MessageID: message.ID, Number: 1, Status: StatusDeferred, Code: 429, Detail: "slow down", At: time.Unix(1, 0)}
	if err := tracker.Record(context.Background(), first); err != nil {
		t.Fatal(err)
	}

	// Reset observation to inspect only the second notification.
	obs.notified = false
	obs.changed = Delivery{}
	obs.queried = Delivery{}
	obs.queryErr = nil

	second := Attempt{MessageID: message.ID, Number: 2, Status: StatusDelivered, Code: 250, Detail: "ok", At: time.Unix(2, 0)}
	if err := tracker.Record(context.Background(), second); err != nil {
		t.Fatal(err)
	}

	if !obs.notified {
		t.Fatal("observer was not notified for second attempt")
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
	if obs.queried.History[0].Number != 1 || obs.queried.History[1].Number != 2 {
		t.Fatalf("re-query history order unexpected: %+v", obs.queried.History)
	}
}
