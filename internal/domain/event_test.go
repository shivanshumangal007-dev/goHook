package domain

import (
	"testing"
	"time"
)

func TestEventValidate(t *testing.T) {
	tests := []struct {
		name    string
		event   Event
		wantErr bool
	}{
		{
			name: "valid event",
			event: Event{
				Id:        "evt-1",
				EventType: "payment.created",
				Payload:   map[string]any{"amount": 100},
				CreatedAt: testTime(),
			},
			wantErr: false,
		},
		{
			name: "empty event id",
			event: Event{
				EventType: "payment.created",
				Payload:   map[string]any{"amount": 100},
				CreatedAt: testTime(),
			},
			wantErr: true,
		},
		{
			name: "empty event type",
			event: Event{
				Id:        "evt-1",
				Payload:   map[string]any{"amount": 100},
				CreatedAt: testTime(),
			},
			wantErr: true,
		},
		{
			name: "zero created at",
			event: Event{
				Id:        "evt-1",
				EventType: "payment.created",
				Payload:   map[string]any{"amount": 100},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.event.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewEvent(t *testing.T) {
	payload := map[string]any{"amount": 100}

	e := NewEvent("payment.created", payload)

	if e.Id == "" {
		t.Error("expected generated event ID")
	}

	if e.EventType != "payment.created" {
		t.Errorf("unexpected event type: %s", e.EventType)
	}

	if e.Payload == nil {
		t.Error("expected payload to be assigned")
	}

	if e.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be initialized")
	}
}

func testTime() time.Time {
	return time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
}
