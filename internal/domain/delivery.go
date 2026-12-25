package domain

import (
	"fmt"
	"time"
)

type StatusEnum string

const (
	statusPending   StatusEnum = "Pending"
	statusDelivered StatusEnum = "Delivered"
	statusCancelled StatusEnum = "Cancelled"
	statusInFlight  StatusEnum = "InFlight"
	statusDead      StatusEnum = "Dead"
	StatusRetrying  StatusEnum = "Retrying"
)

type Delivery struct {
	Id            string     `json:"id"`
	EventId       string     `json:"event_id"`
	EndpointId    string     `json:"endpoint_id"`
	Status        StatusEnum `json:"status"`
	Attempts      int        `json:"attempts"`
	NextAttemptAt time.Time  `json:"next_attempt_at"`
	LockedUntil   bool       `json:"locked_until"`
}

func (d *Delivery) CanTransitionTo(next StatusEnum) bool {
	switch d.Status {
	case statusPending:
		return next == statusInFlight || next == statusCancelled
	case statusInFlight:
		return next == statusDelivered || next == statusCancelled || next == StatusRetrying
	case StatusRetrying:
		return next == statusPending || next == statusCancelled || next == statusDead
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
