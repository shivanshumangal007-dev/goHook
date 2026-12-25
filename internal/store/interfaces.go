package store

import (
	"context"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

type EventStore interface {
	Create(ctx context.Context, event *domain.Event) error
	GetByID(ctx context.Context, id string) (*domain.Event, error)
}

type DeliveryStore interface {
	Create(ctx context.Context, delivery *domain.Delivery) error
	GetByID(ctx context.Context, id string) (*domain.Delivery, error)
	Update(ctx context.Context, delivery *domain.Delivery) error
}
