package mailstatus

import "testing"

func TestAllowedTransitionFromPending(t *testing.T) {
	cases := map[Status]bool{
		StatusDelivered: true,
		StatusDeferred:  true,
		StatusBounced:   true,
		StatusFailed:    true,
		StatusPending:   false,
	}
	for to, want := range cases {
		if got := AllowedTransition(StatusPending, to); got != want {
			t.Fatalf("AllowedTransition(pending, %s) = %v, want %v", to, got, want)
		}
	}
}

func TestAllowedTransitionFromDeferred(t *testing.T) {
	cases := map[Status]bool{
		StatusDelivered: true,
		StatusDeferred:  true,
		StatusBounced:   true,
		StatusFailed:    true,
		StatusPending:   false,
	}
	for to, want := range cases {
		if got := AllowedTransition(StatusDeferred, to); got != want {
			t.Fatalf("AllowedTransition(deferred, %s) = %v, want %v", to, got, want)
		}
	}
}

// 终态（已送达/被退回/失败）必须封闭：任何回执都不能重新打开它。
// 这是迟到临时失败回执把已送达邮件改回待重试这一缺陷的根因，需单独守住。
func TestAllowedTransitionFromTerminalIsClosed(t *testing.T) {
	terminals := []Status{StatusDelivered, StatusBounced, StatusFailed}
	targets := []Status{StatusPending, StatusDelivered, StatusDeferred, StatusBounced, StatusFailed}
	for _, from := range terminals {
		for _, to := range targets {
			if AllowedTransition(from, to) {
				t.Fatalf("AllowedTransition(%s, %s) = true, want false: terminal state must not reopen", from, to)
			}
		}
	}
}

func TestAllowedTransitionRejectsInvalidStatus(t *testing.T) {
	if AllowedTransition(Status("bogus"), StatusDelivered) {
		t.Fatal("expected invalid from status to be rejected")
	}
	if AllowedTransition(StatusPending, Status("bogus")) {
		t.Fatal("expected invalid to status to be rejected")
	}
}
