package mailstatus

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

type Observer interface {
	Changed(context.Context, Delivery)
}

type Tracker struct {
	mu         sync.RWMutex
	deliveries map[string]Delivery
	observer   Observer
}

func NewTracker(observer Observer) *Tracker {
	return &Tracker{deliveries: make(map[string]Delivery), observer: observer}
}

func (t *Tracker) Register(message Message) error {
	if strings.TrimSpace(message.ID) == "" || strings.TrimSpace(message.Recipient) == "" || strings.TrimSpace(message.Provider) == "" {
		return ErrInvalidMessage
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.deliveries[message.ID] = Delivery{Message: message, Status: StatusPending}
	return nil
}

func (t *Tracker) Record(ctx context.Context, attempt Attempt) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if attempt.MessageID == "" || attempt.Number < 1 || !validStatus(attempt.Status) {
		return ErrInvalidAttempt
	}
	t.mu.Lock()
	delivery, exists := t.deliveries[attempt.MessageID]
	if !exists {
		t.mu.Unlock()
		return ErrMessageNotFound
	}
	if !AllowedTransition(delivery.Status, attempt.Status) {
		t.mu.Unlock()
		return fmt.Errorf("%w: %s to %s", ErrInvalidTransition, delivery.Status, attempt.Status)
	}
	if attempt.Number != len(delivery.History)+1 {
		t.mu.Unlock()
		return fmt.Errorf("%w: attempt number %d", ErrInvalidAttempt, attempt.Number)
	}
	delivery.Status = attempt.Status
	delivery.History = append(delivery.History, attempt)
	// Commit the updated state before notifying observers. The notification may
	// re-query this delivery (e.g. to build a downstream event with the full
	// attempt history), so the persisted state must already reflect this attempt
	// when the callback runs. Notifying first leaves a window where Get returns
	// the pre-update (pending, empty-history) state until the callback returns.
	t.deliveries[attempt.MessageID] = delivery
	t.mu.Unlock()
	if t.observer != nil {
		t.observer.Changed(ctx, delivery.Clone())
	}
	return nil
}

func (t *Tracker) Get(ctx context.Context, id string) (Delivery, error) {
	if err := ctx.Err(); err != nil {
		return Delivery{}, err
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	delivery, exists := t.deliveries[id]
	if !exists {
		return Delivery{}, ErrMessageNotFound
	}
	return delivery.Clone(), nil
}

func (t *Tracker) Snapshot() []Delivery {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]Delivery, 0, len(t.deliveries))
	for _, delivery := range t.deliveries {
		out = append(out, delivery.Clone())
	}
	return out
}
