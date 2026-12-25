package domain

import (
	"fmt"
	"time"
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
	Status        StatusEnum `json:"Status"`
	Attempts      int        `json:"attempts"`
	NextAttemptAt time.Time  `json:"next_attempt_at"`
	LockedUntil   time.Time  `json:"locked_until"`
}

func NewDelivery(eventId string, endpointId string, status StatusEnum, attempts int) *Delivery {
	if attempts > 5 {
		fmt.Println("attempts cannot be greater than 5")
		attempts = 5
	}
	del := &Delivery{
		Id:            fmt.Sprintf("dlv-%d", time.Now().UnixNano()),
		EventId:       eventId,
		EndpointId:    endpointId,
		Status:        status,
		Attempts:      attempts,
		NextAttemptAt: time.Now().Add(10 * time.Second),
	}
	err := del.Validate()
	if err != nil {
		return nil
	}
	return del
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
		err := fmt.Errorf("cannot make transition from %s to %s", d.Status, next)
		return false, err
	}
	d.Status = next
	return true, nil
}
func (d *Delivery) Validate() error {
	if d.Id == "" {
		return fmt.Errorf("delivery id cant be empty")
	} else if d.Attempts < 0 {
		return fmt.Errorf("delivery attempts cannot be less than 0")
	} else if d.EndpointId == "" {
		return fmt.Errorf("delivery endpoint id cant be empty")
	} else if d.EventId == "" {
		return fmt.Errorf("delivery event id cant be empty")
	} else if d.Status == "" {
		return fmt.Errorf("delivery status cant be empty")
	}

	return nil
}
