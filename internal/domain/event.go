package domain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

const MaxPayloadBytes = 256 * 1024 // 256 KB

// Letters, digits, and . _ : - ; must start with a letter or digit.
// "*" is deliberately not allowed: it is reserved for endpoint filters.
var eventTypePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:-]*$`)

type Event struct {
	ID        string          `json:"id"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}

// NewEventInput is what the caller controls. ID and CreatedAt are server-owned.
type NewEventInput struct {
	EventType string
	Payload   json.RawMessage
}

func NewEvent(in NewEventInput, now time.Time) (*Event, error) {
	e := &Event{
		ID:        uuid.NewString(),
		EventType: strings.TrimSpace(in.EventType),
		Payload:   in.Payload,
		CreatedAt: now.UTC(),
	}
	if err := e.Validate(); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Event) Validate() error {
	if e == nil {
		return fmt.Errorf("event cannot be nil")
	}
	if e.ID == "" {
		return fmt.Errorf("event id cannot be empty")
	}
	if e.CreatedAt.IsZero() {
		return fmt.Errorf("event created_at cannot be zero")
	}
	if err := validateEventType(e.EventType); err != nil {
		return err
	}
	return validatePayload(e.Payload)
}

func validateEventType(t string) error {
	if t == "" {
		return fmt.Errorf("event type cannot be empty")
	}
	if len(t) > maxEventTypeLen {
		return fmt.Errorf("event type is too long (max %d characters)", maxEventTypeLen)
	}
	if !eventTypePattern.MatchString(t) {
		return fmt.Errorf("event type %q is invalid: use letters, digits and . _ : - only", t)
	}
	return nil
}

func validatePayload(p json.RawMessage) error {
	trimmed := bytes.TrimSpace(p)
	if len(trimmed) == 0 {
		return fmt.Errorf("payload cannot be empty")
	}
	if len(p) > MaxPayloadBytes {
		return fmt.Errorf("payload is too large (max %d bytes)", MaxPayloadBytes)
	}
	if !json.Valid(trimmed) {
		return fmt.Errorf("payload must be valid JSON")
	}
	if trimmed[0] != '{' {
		return fmt.Errorf("payload must be a JSON object")
	}
	return nil
}
