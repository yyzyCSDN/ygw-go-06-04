package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"example.com/ygw-go-06-04"
)

func main() {
	secret := []byte("demo-secret")
	service := mailstatus.NewService(nil, mailstatus.RetryPolicy{MaxAttempts: 3, BaseDelay: time.Minute}, secret, time.Now)
	message := mailstatus.Message{ID: "demo", Recipient: "demo@example.com", Provider: "smtp"}
	if err := service.Register(message); err != nil {
		panic(err)
	}
	event := mailstatus.WebhookEvent{MessageID: message.ID, Attempt: 1, Code: 250, Detail: "accepted", UnixTime: time.Now().Unix()}
	body, _ := json.Marshal(event)
	if err := service.HandleWebhook(context.Background(), body, mailstatus.SignWebhook(secret, body)); err != nil {
		panic(err)
	}
	delivery, _ := service.Delivery(context.Background(), message.ID)
	fmt.Printf("message %s is %s after %d attempt\n", message.ID, delivery.Status, len(delivery.History))
}
