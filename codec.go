package mailstatus

import (
	"encoding/json"
	"fmt"
)

func EncodeHistory(delivery Delivery) ([]byte, error) {
	data, err := json.MarshalIndent(delivery, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode delivery history: %w", err)
	}
	return data, nil
}

func DecodeHistory(data []byte) (Delivery, error) {
	var delivery Delivery
	if err := json.Unmarshal(data, &delivery); err != nil {
		return Delivery{}, fmt.Errorf("decode delivery history: %w", err)
	}
	if delivery.Message.ID == "" || !validStatus(delivery.Status) {
		return Delivery{}, ErrInvalidMessage
	}
	return delivery, nil
}
