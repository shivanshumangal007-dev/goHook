package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

// CreateDelivery validates the delivery and inserts it into PostgreSQL.
func (ps *PostgresStore) CreateDelivery(ctx context.Context, delivery *domain.Delivery) error {
	if delivery == nil {
		return fmt.Errorf("delivery cannot be nil")
	}
	if err := delivery.Validate(); err != nil {
		return fmt.Errorf("validate delivery: %w", err)
	}

	const query = `
		INSERT INTO deliveries (
			id, event_id, endpoint_id, status, attempts, next_attempt_at, locked_until
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	var lockedUntil any
	if !delivery.LockedUntil.IsZero() {
		lockedUntil = delivery.LockedUntil
	}

	if _, err := ps.db.ExecContext(ctx, query,
		delivery.Id,
		delivery.EventId,
		delivery.EndpointId,
		delivery.Status,
		delivery.Attempts,
		delivery.NextAttemptAt,
		lockedUntil,
	); err != nil {
		return fmt.Errorf("insert delivery: %w", err)
	}

	return nil
}

// GetDeliveryByID reads one delivery from PostgreSQL.
func (ps *PostgresStore) GetDeliveryByID(ctx context.Context, id string) (*domain.Delivery, error) {
	if id == "" {
		return nil, fmt.Errorf("delivery id cannot be empty")
	}

	const query = `
		SELECT id, event_id, endpoint_id, status, attempts, next_attempt_at, locked_until
		FROM deliveries
		WHERE id = $1
	`

	delivery := &domain.Delivery{}
	var lockedUntil sql.NullTime
	if err := ps.db.QueryRowContext(ctx, query, id).Scan(
		&delivery.Id,
		&delivery.EventId,
		&delivery.EndpointId,
		&delivery.Status,
		&delivery.Attempts,
		&delivery.NextAttemptAt,
		&lockedUntil,
	); err != nil {
		return nil, fmt.Errorf("get delivery by id: %w", err)
	}

	if lockedUntil.Valid {
		delivery.LockedUntil = lockedUntil.Time
	}

	return delivery, nil
}

// UpdateDelivery persists the delivery's current fields. Transition rules belong to the domain.
func (ps *PostgresStore) UpdateDelivery(ctx context.Context, delivery *domain.Delivery) error {
	if delivery == nil {
		return fmt.Errorf("delivery cannot be nil")
	}
	if err := delivery.Validate(); err != nil {
		return fmt.Errorf("validate delivery: %w", err)
	}

	const query = `
		UPDATE deliveries
		SET status = $1, attempts = $2, next_attempt_at = $3, locked_until = $4
		WHERE id = $5
	`

	var lockedUntil any
	if !delivery.LockedUntil.IsZero() {
		lockedUntil = delivery.LockedUntil
	}

	result, err := ps.db.ExecContext(ctx, query,
		delivery.Status,
		delivery.Attempts,
		delivery.NextAttemptAt,
		lockedUntil,
		delivery.Id,
	)
	if err != nil {
		return fmt.Errorf("update delivery: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated delivery: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("delivery %s not found", delivery.Id)
	}

	return nil
}
