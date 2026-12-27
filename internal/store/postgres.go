package store

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// PostgresStore holds the connection pool used by the PostgreSQL store.
type PostgresStore struct {
	db *sql.DB
}

var (
	_ EventStore    = (*PostgresStore)(nil)
	_ DeliveryStore = (*PostgresStore)(nil)
	_ EndpointStore = (*PostgresStore)(nil)
)

// NewPostgresStore opens the database pool and checks that PostgreSQL is reachable.
func NewPostgresStore(ctx context.Context, dsn string) (*PostgresStore, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL database: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	return &PostgresStore{db: db}, nil
}

// Close releases the database connection pool.
func (s *PostgresStore) Close() error {
	return s.db.Close()
}
