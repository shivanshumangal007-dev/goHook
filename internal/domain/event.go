package domain

import (
	"fmt"
	"time"
)

type Event struct {
	Id        string    `json:"id"`
	EventType string    `json:"eventType"`
	Payload   any       `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}

func NewEvent(et string, payload any) *Event {
	return &Event{
		EventType: et,
		Payload:   payload,
		CreatedAt: time.Now(),
		Id:        fmt.Sprintf("Evt-%d", time.Now().UnixNano()),
	}
}

func (e *Event) Validate() error {
	if e.Id == "" {
		return fmt.Errorf("event id cant be empty")
	} else if e.CreatedAt.IsZero() {
		return fmt.Errorf("event created at time is zero")
	} else if e.EventType == "" {
		return fmt.Errorf("event type cant be empty")
	}
	return nil
}
