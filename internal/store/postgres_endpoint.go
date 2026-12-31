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
		INSERT INTO endpoints (id, url, secret, is_active, created_at, description, event_types, rate_limit_rps)
		VALUES ($1, $2, $3, $4, $5)
	`

	if _, err := ps.db.ExecContext(ctx, query,
		endpoint.ID,
		endpoint.URL,
		endpoint.Secret,
		endpoint.IsActive,
		endpoint.CreatedAt,
		endpoint.Description,
		endpoint.EventTypes,
		endpoint.RateLimitRPS,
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
		SELECT id, url, secret, is_active, created_at, description, event_types, rate_limit_rps
		FROM endpoints
		WHERE id = $1
	`

	endpoint := &domain.Endpoint{}
	if err := ps.db.QueryRowContext(ctx, query, id).Scan(
		&endpoint.ID,
		&endpoint.URL,
		&endpoint.Secret,
		&endpoint.CreatedAt,
		&endpoint.IsActive,
		&endpoint.Description,
		&endpoint.EventTypes,
		&endpoint.RateLimitRPS,
	); err != nil {
		return nil, fmt.Errorf("query endpoint: %w", err)
	}
	return endpoint, nil
}

func (ps *PostgresStore) GetEndpoints(ctx context.Context) ([]*domain.Endpoint, error) {
	const query = `SELECT  id, url, secret, is_active, created_at, description, event_types, rate_limit_rps FROM endpoints`
	rows, err := ps.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query endpoints: %w", err)
	}

	defer rows.Close()
	var endpoints []*domain.Endpoint
	for rows.Next() {
		var endpoint domain.Endpoint

		if err := rows.Scan(&endpoint.ID, &endpoint.URL, &endpoint.Secret, &endpoint.IsActive, &endpoint.CreatedAt, &endpoint.Description, &endpoint.EventTypes, &endpoint.RateLimitRPS); err != nil {
			return nil, fmt.Errorf("scan endpoints: %w", err)
		}

		endpoints = append(endpoints, &endpoint)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}
	return endpoints, nil
}
func (ps *PostgresStore) UpdateEndpoint(ctx context.Context, endpoint *domain.Endpoint) error {
	if err := endpoint.Validate(); err != nil {
		return fmt.Errorf("validate endpoint: %w", err)
	}

	id := endpoint.ID

	const query = `UPDATE endpoints
	SET url = $1, is_active = $2, description = $3, event_types = $4, 
	WHERE id = $5
`
	result, err := ps.db.ExecContext(ctx, query, endpoint.URL, endpoint.IsActive, endpoint.Description, endpoint.EventTypes, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("no endpoint with id %s found", id)
	}
	return nil
}
