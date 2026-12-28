package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type StatusEnum string

const (
	StatusPending   StatusEnum = "PENDING"
	StatusInFlight  StatusEnum = "IN_FLIGHT"
	StatusDelivered StatusEnum = "DELIVERED"
	StatusRetrying  StatusEnum = "RETRYING"
	StatusDead      StatusEnum = "DEAD"
	StatusCancelled StatusEnum = "CANCELLED"
)

type Delivery struct {
	Id            string     `json:"id"`
	EventId       string     `json:"event_id"`
	EndpointId    string     `json:"endpoint_id"`
	Status        StatusEnum `json:"status"`
	Attempts      int        `json:"attempts"`
	NextAttemptAt time.Time  `json:"next_attempt_at"`
	LockedUntil   time.Time  `json:"locked_until"`
}

// NewDelivery creates a pending delivery with zero attempts.
func NewDelivery(eventID string, endpointID string) (*Delivery, error) {
	delivery := &Delivery{
		Id:            uuid.NewString(),
		EventId:       eventID,
		EndpointId:    endpointID,
		Status:        StatusPending,
		Attempts:      0,
		NextAttemptAt: time.Now().UTC().Add(10 * time.Second),
	}
	if err := delivery.Validate(); err != nil {
		return nil, err
	}
	return delivery, nil
}

func (d *Delivery) CanTransitionTo(next StatusEnum) bool {
	switch d.Status {
	case StatusPending:
		return next == StatusInFlight || next == StatusCancelled
	case StatusInFlight:
		return next == StatusDelivered || next == StatusCancelled || next == StatusRetrying
	case StatusRetrying:
		return next == StatusPending || next == StatusCancelled || next == StatusDead
	default:
		return false
	}
}

func (d *Delivery) TransitionTo(next StatusEnum) (bool, error) {
	if !d.CanTransitionTo(next) {
		return false, fmt.Errorf("cannot make transition from %s to %s", d.Status, next)
	}
	d.Status = next
	return true, nil
}

func (d *Delivery) Validate() error {
	if d == nil {
		return fmt.Errorf("delivery cannot be nil")
	}
	if d.Id == "" {
		return fmt.Errorf("delivery id cannot be empty")
	}
	if d.EventId == "" {
		return fmt.Errorf("delivery event id cannot be empty")
	}
	if d.EndpointId == "" {
		return fmt.Errorf("delivery endpoint id cannot be empty")
	}
	if d.Attempts < 0 || d.Attempts > 5 {
		return fmt.Errorf("delivery attempts must be between 0 and 5")
	}
	switch d.Status {
	case StatusPending, StatusInFlight, StatusDelivered, StatusRetrying, StatusDead, StatusCancelled:
		return nil
	default:
		return fmt.Errorf("unknown delivery status: %s", d.Status)
	}
}
