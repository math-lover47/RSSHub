package postgres

import (
	"RSSHub/internal/models"
	"context"
	"fmt"
	"time"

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
