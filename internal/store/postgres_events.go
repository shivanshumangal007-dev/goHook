package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

// CreateEvent validates the event and inserts it into PostgreSQL.
func (ps *PostgresStore) CreateEvent(ctx context.Context, event *domain.Event) error {
	if event == nil {
		return fmt.Errorf("event cannot be nil")
	}
	if err := event.Validate(); err != nil {
		return fmt.Errorf("validate event: %w", err)
	}

	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("encode event payload: %w", err)
	}

	const query = `
		INSERT INTO events (id, event_type, payload, created_at)
		VALUES ($1, $2, $3, $4)
	`

	if _, err := ps.db.ExecContext(ctx, query,
		event.Id,
		event.EventType,
		string(payload),
		event.CreatedAt,
	); err != nil {
		return fmt.Errorf("insert event: %w", err)
	}

	return nil
}

// GetEventByID reads one event and decodes its JSONB payload.
func (ps *PostgresStore) GetEventByID(ctx context.Context, id string) (*domain.Event, error) {
	if id == "" {
		return nil, fmt.Errorf("event id cannot be empty")
	}

	const query = `
		SELECT id, event_type, payload, created_at
		FROM events
		WHERE id = $1
	`

	event := &domain.Event{}
	var payload []byte
	if err := ps.db.QueryRowContext(ctx, query, id).Scan(
		&event.Id,
		&event.EventType,
		&payload,
		&event.CreatedAt,
	); err != nil {
		return nil, fmt.Errorf("get event by id: %w", err)
	}

	if err := json.Unmarshal(payload, &event.Payload); err != nil {
		return nil, fmt.Errorf("decode event payload: %w", err)
	}

	return event, nil
}
