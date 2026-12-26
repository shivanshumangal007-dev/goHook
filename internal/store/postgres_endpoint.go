package store

import (
	"context"
	"fmt"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

func (ps *PostgresStore) createEndpoint(ctx context.Context, endpoint *domain.Endpoint) error {
	if endpoint == nil {
		return fmt.Errorf("endpoint cant be  nil")
	}

	if err := endpoint.Validate(); err != nil {
		return fmt.Errorf("validate endpoint: %w", err)
	}

	const query = `INSERT INTO endpoints(id, url, secret, is_active, created_at) 
VALUES ($1, $2, $3, $4, $5)`

	if _, err := ps.db.ExecContext(ctx, query,
		endpoint.Id,
		endpoint.Url,
		endpoint.Secret,
		endpoint.IsActive,
		endpoint.CreatedAt,
	); err != nil {
		return fmt.Errorf("insert endpoint: %w", err)
	}

	return nil
}

func (ps *PostgresStore) GetEndpointByID(ctx context.Context, id string) (*domain.Endpoint, error) {
	if id == "" {
		return nil, fmt.Errorf("id can not be empty")
	}
	const query = `
		SELECT id, ulr, secret, created_at,is_active
		FROM endpoints
		WHERE id = $1
	`
	var endpoint *domain.Endpoint
	err := ps.db.QueryRowContext(ctx, query, id).Scan(
		&endpoint.Id,
		&endpoint.Url,
		&endpoint.Secret,
		&endpoint.CreatedAt,
		&endpoint.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("query endpoint: %w", err)
	}

	return endpoint, nil
}
