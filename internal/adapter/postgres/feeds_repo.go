package postgres

import (
	"context"
	"fmt"
	"time"

	"RSSHub/internal/models"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type FeedsRepo struct {
	Pool *pgxpool.Pool
	Ctx  context.Context
}

func NewFeedsRepo(db *DB) *FeedsRepo {
	return &FeedsRepo{Pool: db.Pool, Ctx: db.Ctx}
}

func (fr *FeedsRepo) Create(feed *models.Feed) error {
	query := `
		INSERT INTO feeds (created_at, updated_at, name, url)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	feed.CreatedAt = time.Now()
	feed.UpdatedAt = time.Now()

	err := fr.Pool.QueryRow(fr.Ctx, query,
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

func (fr *FeedsRepo) GetByName(ctx context.Context, name string) (*models.Feed, error) {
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
			name = $1`

	feed := &models.Feed{}

	err := fr.Pool.QueryRow(ctx, query, name).Scan(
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
		return nil, fmt.Errorf("failed to get article by link: %w", err)
	}
	return feed, nil
}

func (fr *FeedsRepo) GetAll() ([]*models.Feed, error) {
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

	rows, err := fr.Pool.Query(fr.Ctx, query)
	if err != nil {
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

func (fr *FeedsRepo) GetN(limit int) ([]*models.Feed, error) {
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

	rows, err := fr.Pool.Query(fr.Ctx, query, limit)
	if err != nil {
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

func (fr *FeedsRepo) GetOldestNFeeds(limit int) ([]*models.Feed, error) {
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

	rows, err := fr.Pool.Query(fr.Ctx, query, limit)
	if err != nil {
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

func (fr *FeedsRepo) Update(feed *models.Feed) error {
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

	res, err := fr.Pool.Exec(fr.Ctx, query,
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
