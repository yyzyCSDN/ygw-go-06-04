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
