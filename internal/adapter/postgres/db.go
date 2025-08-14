package postgres

import (
	"RSSHub/internal/config"
	"context"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
	Ctx  context.Context
}

// NewDB initializes and returns a new DB instance with a connection pool.
func NewDB(ctx context.Context, p config.Postgres) (*DB, error) {
	var pool *pgxpool.Pool

	// Initialize the connection pool
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", p.User, p.Password, p.Host, p.Port, p.Name)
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

// RunMigrations applies all `.up.sql` migration files found in the provided path.
func (db *DB) RunMigrations(migrationsPath string) error {
	files, err := ioutil.ReadDir(migrationsPath)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	for _, file := range files {
		// Only process files with `.up.sql` suffix
		if !strings.HasSuffix(file.Name(), ".up.sql") {
			continue
		}

		// Read the migration file content
		content, err := ioutil.ReadFile(filepath.Join(migrationsPath, file.Name()))
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file.Name(), err)
		}

		// Execute the migration query
		_, err = db.Pool.Exec(db.Ctx, string(content))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", file.Name(), err)
		}

		fmt.Printf("Successfully executed migration: %s\n", file.Name())
	}

	return nil
}
