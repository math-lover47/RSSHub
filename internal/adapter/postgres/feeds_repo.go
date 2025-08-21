package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"RSSHub/internal/models"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type FeedsRepo struct {
	Pool *pgxpool.Pool
	log  *slog.Logger
}

func NewFeedsRepo(log *slog.Logger, db *DB) *FeedsRepo {
	return &FeedsRepo{
		Pool: db.Pool,
		log:  log.With("repo", "ArticlesRepo"),
	}
}

// Create save feed in db
func (fr *FeedsRepo) Create(ctx context.Context, feed *models.Feed) error {
	query := `
		INSERT INTO feeds (created_at, updated_at, name, url)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	feed.CreatedAt = time.Now()
	feed.UpdatedAt = time.Now()

	err := fr.Pool.QueryRow(ctx, query,
		feed.CreatedAt,
		feed.UpdatedAt,
		feed.Name,
		feed.URL,
	).Scan(&feed.ID)
	if err != nil {
		return fmt.Errorf("failed to create feed: %w", err)
	}

	return nil
}

// GetByName returns feed for given name
func (fr *FeedsRepo) Get(ctx context.Context, name, url string) (*models.Feed, error) {
	query := `
		SELECT 
			id, 
			created_at, 
			updated_at, 
			name, 
			url, 
			last_fetched_at
		FROM 
			feeds
		WHERE 
			name = $1 OR url = $2`

	feed := &models.Feed{}

	err := fr.Pool.QueryRow(ctx, query, name, url).Scan(
		&feed.ID,
		&feed.CreatedAt,
		&feed.UpdatedAt,
		&feed.Name,
		&feed.URL,
		&feed.LastFetchedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, fmt.Errorf("failed to get article by name or url: %w", err)
	}

	return feed, nil
}

// GetAll returns all feeds
func (fr *FeedsRepo) GetAll(ctx context.Context) ([]*models.Feed, error) {
	query := `
		SELECT
			id, 
			created_at, 
			updated_at, 
			name, 
			url, 
			last_fetched_at
		FROM 
			feeds
		ORDER BY 
			created_at DESC`

	rows, err := fr.Pool.Query(ctx, query)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, fmt.Errorf("failed to get feeds by feed name: %w", err)
	}
	defer rows.Close()
	var feeds []*models.Feed

	for rows.Next() {
		feed := &models.Feed{}
		if err := rows.Scan(
			&feed.ID,
			&feed.CreatedAt,
			&feed.UpdatedAt,
			&feed.Name,
			&feed.URL,
			&feed.LastFetchedAt,
		); err != nil {
			return nil, err
		}
		feeds = append(feeds, feed)
	}

	return feeds, nil
}

// GetN returns last n newest(by creation date) feeds
func (fr *FeedsRepo) GetN(ctx context.Context, limit int) ([]*models.Feed, error) {
	query := `
		SELECT
			id, 
			created_at, 
			updated_at, 
			name, 
			url, 
			last_fetched_at
		FROM 
			feeds
		ORDER BY 
			created_at DESC
		LIMIT $1`

	rows, err := fr.Pool.Query(ctx, query, limit)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, fmt.Errorf("failed to get feeds by feed name: %w", err)
	}
	defer rows.Close()
	var feeds []*models.Feed

	for rows.Next() {
		feed := &models.Feed{}
		if err := rows.Scan(
			&feed.ID,
			&feed.CreatedAt,
			&feed.UpdatedAt,
			&feed.Name,
			&feed.URL,
			&feed.LastFetchedAt,
		); err != nil {
			return nil, err
		}
		feeds = append(feeds, feed)
	}

	return feeds, nil
}

// GetNOldest returns last n oldest(by audit data) feeds
func (fr *FeedsRepo) GetNOldest(ctx context.Context, limit int) ([]*models.Feed, error) {
	query := `
		SELECT
			id, 
			created_at, 
			updated_at, 
			name, 
			url, 
			last_fetched_at
		FROM 
			feeds
		ORDER BY
			last_fetched_at ASC NULLS FIRST, 
			updated_at ASC
		LIMIT $1`

	rows, err := fr.Pool.Query(ctx, query, limit)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, fmt.Errorf("failed to get feeds by feed name: %w", err)
	}
	defer rows.Close()

	var feeds []*models.Feed

	for rows.Next() {
		feed := &models.Feed{}
		if err := rows.Scan(
			&feed.ID,
			&feed.CreatedAt,
			&feed.UpdatedAt,
			&feed.Name,
			&feed.URL,
			&feed.LastFetchedAt,
		); err != nil {
			return nil, err
		}
		feeds = append(feeds, feed)
	}

	return feeds, nil
}

// Update updates audit data
func (fr *FeedsRepo) Update(ctx context.Context, feed *models.Feed) error {
	query := `
		UPDATE feeds 
		SET 
			updated_at = $1,
			last_fetched_at = $2
		WHERE 
			id = $3`

	feed.UpdatedAt = time.Now()
	now := time.Now()
	feed.LastFetchedAt = &now

	res, err := fr.Pool.Exec(ctx, query,
		feed.UpdatedAt,
		feed.LastFetchedAt,
		feed.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update feed: %w", err)
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("feed not found")
	}

	return nil
}

// Delete deletes feed from db
func (fr *FeedsRepo) Delete(ctx context.Context, name string) error {
	query := `
		DELETE FROM feeds WHERE name = $1`

	res, err := fr.Pool.Exec(ctx, query, name)
	if err != nil {
		return fmt.Errorf("failed to delete feed: %w", err)
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("feed not found")
	}

	return nil
}
