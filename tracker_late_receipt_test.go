package mailstatus

import (
	"context"
	"errors"
	"testing"
	"time"
)

// 迟到回执不能重新打开已送达的终态：状态与历史都必须原样保留，
// 后续流程也不会因此重复发送。
func TestTrackerRejectsLateReceiptAfterDelivered(t *testing.T) {
	tracker := NewTracker(nil)
	message := Message{ID: "late-1", Recipient: "a@example.com", Provider: "mailgun"}
	if err := tracker.Register(message); err != nil {
		t.Fatal(err)
	}
	delivered := Attempt{MessageID: message.ID, Number: 1, Status: StatusDelivered, Code: 250, Detail: "ok", At: time.Unix(1, 0)}
	if err := tracker.Record(context.Background(), delivered); err != nil {
		t.Fatalf("record delivered: %v", err)
	}

	// 供应商迟到的临时失败回执（attempt 号顺延，模拟同一次投递后补发的回执）。
	lateDeferred := Attempt{MessageID: message.ID, Number: 2, Status: StatusDeferred, Code: 429, Detail: "slow down", At: time.Unix(2, 0)}
	err := tracker.Record(context.Background(), lateDeferred)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition for late deferred receipt, got %v", err)
	}

	loaded, err := tracker.Get(context.Background(), message.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Status != StatusDelivered {
		t.Fatalf("status reopened to %s, want delivered", loaded.Status)
	}
	if len(loaded.History) != 1 {
		t.Fatalf("history grew to %d entries, want 1 (late receipt must not be appended)", len(loaded.History))
	}
	if loaded.History[0].Number != 1 || loaded.History[0].Status != StatusDelivered {
		t.Fatalf("history entry changed to %+v, want the original delivered attempt", loaded.History[0])
	}
}

// 其它终态（被退回/失败）同样封闭：任何迟到的回执都无法重新打开。
func TestTrackerRejectsLateReceiptAfterOtherTerminals(t *testing.T) {
	for _, terminal := range []Status{StatusBounced, StatusFailed} {
		t.Run(string(terminal), func(t *testing.T) {
			tracker := NewTracker(nil)
			message := Message{ID: "late-" + string(terminal), Recipient: "a@example.com", Provider: "mailgun"}
			if err := tracker.Register(message); err != nil {
				t.Fatal(err)
			}
			first := Attempt{MessageID: message.ID, Number: 1, Status: terminal, Code: 550, Detail: "no", At: time.Unix(1, 0)}
			if err := tracker.Record(context.Background(), first); err != nil {
				t.Fatalf("record %s: %v", terminal, err)
			}
			for _, late := range []Status{StatusDelivered, StatusDeferred, StatusBounced, StatusFailed} {
				attempt := Attempt{MessageID: message.ID, Number: 2, Status: late, Code: 250, At: time.Unix(2, 0)}
				if err := tracker.Record(context.Background(), attempt); !errors.Is(err, ErrInvalidTransition) {
					t.Fatalf("AllowedTransition(%s, %s) should be closed, got err=%v", terminal, late, err)
				}
			}
			loaded, err := tracker.Get(context.Background(), message.ID)
			if err != nil {
				t.Fatal(err)
			}
			if loaded.Status != terminal {
				t.Fatalf("status reopened to %s, want %s", loaded.Status, terminal)
			}
			if len(loaded.History) != 1 {
				t.Fatalf("history grew to %d, want 1", len(loaded.History))
			}
		})
	}
}

// 正常流转仍须可用：待处理与延迟可以推进到送达/延迟/被退回/失败。
func TestTrackerAllowsNormalNonTerminalFlow(t *testing.T) {
	tracker := NewTracker(nil)
	message := Message{ID: "flow-1", Recipient: "a@example.com", Provider: "mailgun"}
	if err := tracker.Register(message); err != nil {
		t.Fatal(err)
	}
	// 待处理 -> 延迟（一次临时失败，可重试）
	if err := tracker.Record(context.Background(), Attempt{MessageID: message.ID, Number: 1, Status: StatusDeferred, Code: 429, At: time.Unix(1, 0)}); err != nil {
		t.Fatalf("pending->deferred: %v", err)
	}
	// 延迟 -> 延迟（再次临时失败，仍可重试）
	if err := tracker.Record(context.Background(), Attempt{MessageID: message.ID, Number: 2, Status: StatusDeferred, Code: 429, At: time.Unix(2, 0)}); err != nil {
		t.Fatalf("deferred->deferred: %v", err)
	}
	// 延迟 -> 送达（重试成功）
	if err := tracker.Record(context.Background(), Attempt{MessageID: message.ID, Number: 3, Status: StatusDelivered, Code: 250, At: time.Unix(3, 0)}); err != nil {
		t.Fatalf("deferred->delivered: %v", err)
	}
	loaded, err := tracker.Get(context.Background(), message.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Status != StatusDelivered {
		t.Fatalf("status = %s, want delivered", loaded.Status)
	}
	if len(loaded.History) != 3 {
		t.Fatalf("history length = %d, want 3", len(loaded.History))
	}
}
