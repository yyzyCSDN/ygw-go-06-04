package mailstatus

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type WebhookEvent struct {
	MessageID string `json:"message_id"`
	Attempt   int    `json:"attempt"`
	Code      int    `json:"code"`
	Detail    string `json:"detail"`
	UnixTime  int64  `json:"unix_time"`
}

func SignWebhook(secret, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func ParseWebhook(secret, body []byte, signature string) (WebhookEvent, error) {
	want, err := hex.DecodeString(signature)
	if err != nil {
		return WebhookEvent{}, ErrInvalidSignature
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(body)
	if !hmac.Equal(mac.Sum(nil), want) {
		return WebhookEvent{}, ErrInvalidSignature
	}
	var event WebhookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return WebhookEvent{}, fmt.Errorf("decode webhook: %w", err)
	}
	if event.MessageID == "" || event.Attempt < 1 {
		return WebhookEvent{}, ErrInvalidAttempt
	}
	return event, nil
}
