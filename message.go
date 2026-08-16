package mailstatus

import "time"

type Message struct {
	ID        string
	Recipient string
	Provider  string
}

type Attempt struct {
	MessageID string    `json:"message_id"`
	Number    int       `json:"number"`
	Status    Status    `json:"status"`
	Code      int       `json:"code"`
	Detail    string    `json:"detail,omitempty"`
	At        time.Time `json:"at"`
}

type Delivery struct {
	Message Message
	Status  Status
	History []Attempt
}

func (d Delivery) Clone() Delivery {
	d.History = append([]Attempt(nil), d.History...)
	return d
}
