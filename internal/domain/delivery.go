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

var transitions = map[StatusEnum]map[StatusEnum]bool{
	StatusPending:   {StatusInFlight: true, StatusCancelled: true},
	StatusRetrying:  {StatusInFlight: true, StatusCancelled: true},
	StatusInFlight:  {StatusDelivered: true, StatusRetrying: true, StatusDead: true, StatusCancelled: true},
	StatusDead:      {StatusPending: true}, // replay
	StatusDelivered: {StatusPending: true}, // replay
}

// RetryPolicy decides how many attempts a delivery gets and how long to wait.
type RetryPolicy interface {
	MaxAttempts() int
	Delay(attempt int, retryAfter time.Duration) time.Duration
}

type Delivery struct {
	ID            string     `json:"id"`
	EventID       string     `json:"event_id"`
	EndpointID    string     `json:"endpoint_id"`
	Status        StatusEnum `json:"status"`
	Attempts      int        `json:"attempts"`
	NextAttemptAt time.Time  `json:"next_attempt_at"`
	LockedUntil   *time.Time `json:"locked_until,omitempty"`
	LastError     string     `json:"last_error,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
}

func NewDelivery(eventID, endpointID string, now time.Time) (*Delivery, error) {
	d := &Delivery{
		ID:            uuid.NewString(),
		EventID:       eventID,
		EndpointID:    endpointID,
		Status:        StatusPending,
		NextAttemptAt: now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := d.Validate(); err != nil {
		return nil, err
	}
	return d, nil
}

func (d *Delivery) CanTransitionTo(next StatusEnum) bool {
	return transitions[d.Status][next]
}

func (d *Delivery) transition(next StatusEnum, now time.Time) error {
	if !d.CanTransitionTo(next) {
		return fmt.Errorf("cannot transition delivery from %s to %s", d.Status, next)
	}
	d.Status = next
	d.UpdatedAt = now
	return nil
}

// Claim is called when a worker takes the delivery (PENDING or RETRYING -> IN_FLIGHT).
func (d *Delivery) Claim(now time.Time, lease time.Duration) error {
	if err := d.transition(StatusInFlight, now); err != nil {
		return err
	}
	until := now.Add(lease)
	d.LockedUntil = &until
	return nil
}

func (d *Delivery) MarkDelivered(now time.Time) error {
	if err := d.transition(StatusDelivered, now); err != nil {
		return err
	}
	d.Attempts++
	d.LockedUntil = nil
	d.LastError = ""
	d.CompletedAt = &now
	return nil
}

// MarkFailed picks RETRYING or DEAD based on the policy.
func (d *Delivery) MarkFailed(now time.Time, p RetryPolicy, reason string, retryAfter time.Duration) error {
	next := StatusRetrying
	if d.Attempts+1 >= p.MaxAttempts() {
		next = StatusDead
	}
	if err := d.transition(next, now); err != nil {
		return err
	}
	d.Attempts++
	d.LastError = reason
	d.LockedUntil = nil
	if next == StatusDead {
		d.CompletedAt = &now
	} else {
		d.NextAttemptAt = now.Add(p.Delay(d.Attempts, retryAfter))
	}
	return nil
}

// Replay resets a DEAD or DELIVERED delivery so it runs again.
func (d *Delivery) Replay(now time.Time) error {
	if err := d.transition(StatusPending, now); err != nil {
		return err
	}
	d.Attempts = 0
	d.NextAttemptAt = now
	d.LastError = ""
	d.CompletedAt = nil
	return nil
}

func (d *Delivery) Validate() error {
	switch {
	case d == nil:
		return fmt.Errorf("delivery cannot be nil")
	case d.ID == "":
		return fmt.Errorf("delivery id cannot be empty")
	case d.EventID == "":
		return fmt.Errorf("delivery event id cannot be empty")
	case d.EndpointID == "":
		return fmt.Errorf("delivery endpoint id cannot be empty")
	case d.Attempts < 0:
		return fmt.Errorf("delivery attempts cannot be negative")
	}
	if _, ok := transitions[d.Status]; !ok && d.Status != StatusCancelled {
		return fmt.Errorf("unknown delivery status: %s", d.Status)
	}
	return nil
}
