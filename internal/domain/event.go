package domain

import "time"

type Event struct {
	id        string
	EventType string
	payload   any
	createdAt time.Time
}
