package store

import (
	"context"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

// EventStore describes the database operations needed for events.
type EventStore interface {
	CreateEvent(ctx context.Context, event *domain.Event) error
	GetEventByID(ctx context.Context, id string) (*domain.Event, error)
}

// DeliveryStore describes the database operations needed for deliveries.
type DeliveryStore interface {
	CreateDelivery(ctx context.Context, delivery *domain.Delivery) error
	GetDeliveryByID(ctx context.Context, id string) (*domain.Delivery, error)
	UpdateDelivery(ctx context.Context, delivery *domain.Delivery) error
}
type EndpointStore interface {
	CreateEndpoint(ctx context.Context, endpoint *domain.Endpoint) error
	GetEndpointByID(ctx context.Context, id string) (*domain.Endpoint, error)
}
