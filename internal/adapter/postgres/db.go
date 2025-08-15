package postgres

import (
	"RSSHub/internal/config"
	"context"
	"fmt"

	"github.com/jackc/pgx/v4"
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

	return &DB{Pool: pool}, nil
}

// Begin starts a new database transaction.
func (db *DB) Begin() (*pgx.Tx, error) {
	// Begin a new transaction and return the transaction object
	tx, err := db.Pool.BeginTx(db.Ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	return &tx, nil
}

// Close closes the connection pool.
func (db *DB) Close() error {
	// Close the connection poolNewFeedRepository
	if db.Pool != nil {
		db.Pool.Close()
	}
	return nil
}
