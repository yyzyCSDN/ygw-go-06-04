package mailstatus

import (
	"context"
	"time"
)

type Service struct {
	tracker *Tracker
	queue   *RetryQueue
	policy  RetryPolicy
	secret  []byte
	now     func() time.Time
}

func NewService(observer Observer, policy RetryPolicy, secret []byte, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{tracker: NewTracker(observer), queue: &RetryQueue{}, policy: policy, secret: append([]byte(nil), secret...), now: now}
}

func (s *Service) Register(message Message) error { return s.tracker.Register(message) }

func (s *Service) HandleWebhook(ctx context.Context, body []byte, signature string) error {
	event, err := ParseWebhook(s.secret, body, signature)
	if err != nil {
		return err
	}
	delivery, err := s.tracker.Get(ctx, event.MessageID)
	if err != nil {
		return err
	}
	status, providerErr := Interpret(ProviderResponse{Provider: delivery.Message.Provider, Code: event.Code, Detail: event.Detail})
	attempt := Attempt{MessageID: event.MessageID, Number: event.Attempt, Status: status, Code: event.Code, Detail: event.Detail, At: time.Unix(event.UnixTime, 0).UTC()}
	if err := s.tracker.Record(ctx, attempt); err != nil {
		return err
	}
	if typed, ok := providerErr.(*ProviderError); ok {
		decision := s.policy.Decide(attempt, typed)
		if decision.Retry {
			s.queue.Schedule(RetryJob{MessageID: event.MessageID, Attempt: event.Attempt + 1, DueAt: s.now().Add(decision.After)})
		}
	}
	return nil
}

func (s *Service) Delivery(ctx context.Context, id string) (Delivery, error) {
	return s.tracker.Get(ctx, id)
}

func (s *Service) DueRetries(now time.Time) []RetryJob { return s.queue.Due(now) }
