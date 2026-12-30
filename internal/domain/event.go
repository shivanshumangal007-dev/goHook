package domain

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	Id        string          `json:"id"`
	EventType string          `json:"eventType"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}

func NewEvent(et string, payload json.RawMessage) *Event {
	return &Event{
		EventType: et,
		Payload:   payload,
		CreatedAt: time.Now(),
		Id:        uuid.NewString(),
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
