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
