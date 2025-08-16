package postgres

import (
	"context"
	"fmt"

	"RSSHub/internal/config"

	"github.com/jackc/pgx/v4/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
	Ctx  context.Context
}

// NewDB initializes and returns a new DB instance with a connection pool.
func NewDB(ctx context.Context, dbCfg *config.Postgres) (*DB, error) {
	var pool *pgxpool.Pool

	// Initialize the connection pool
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbCfg.User, dbCfg.Password, dbCfg.Host, dbCfg.Port, dbCfg.Name)
	var err error
	pool, err = pgxpool.Connect(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Verify the connection
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	fmt.Println("Connected to PostgreSQL database!")

	return &DB{Ctx: ctx, Pool: pool}, nil
}

// Close closes the connection pool.
func (db *DB) Close() error {
	// Close the connection poolNewFeedRepository
	if db.Pool != nil {
		db.Pool.Close()
	}
	return nil
}

// IsAlive pings the DB to verify it's responsive.
func (db *DB) IsAlive() (bool, error) {
	if db.Pool == nil {
		return false, fmt.Errorf("DB not initialized")
	}
	if err := db.Pool.Ping(db.Ctx); err != nil {
		return false, fmt.Errorf("ping failed: %w", err)
	}
	return true, nil
}
