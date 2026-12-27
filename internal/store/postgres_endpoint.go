package store

import (
	"context"
	"fmt"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

// CreateEndpoint validates and inserts an endpoint into PostgreSQL.
func (ps *PostgresStore) CreateEndpoint(ctx context.Context, endpoint *domain.Endpoint) error {
	if err := endpoint.Validate(); err != nil {
		return fmt.Errorf("validate endpoint: %w", err)
	}

	const query = `
		INSERT INTO endpoints (id, url, secret, is_active, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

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

// GetEndpointByID loads one endpoint. The secret is available to internal Go code,
// but Endpoint's JSON tag keeps it out of API responses.
func (ps *PostgresStore) GetEndpointByID(ctx context.Context, id string) (*domain.Endpoint, error) {
	if id == "" {
		return nil, fmt.Errorf("endpoint id cannot be empty")
	}

	const query = `
		SELECT id, url, secret, created_at, is_active
		FROM endpoints
		WHERE id = $1
	`

	endpoint := &domain.Endpoint{}
	if err := ps.db.QueryRowContext(ctx, query, id).Scan(
		&endpoint.Id,
		&endpoint.Url,
		&endpoint.Secret,
		&endpoint.CreatedAt,
		&endpoint.IsActive,
	); err != nil {
		return nil, fmt.Errorf("query endpoint: %w", err)
	}
	return endpoint, nil
}
