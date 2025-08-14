package postgres

import (
	"RSSHub/internal/models"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

type ArticlesRepo struct {
	Pool *pgxpool.Pool
	Ctx  context.Context
}

func NewArticlesRepo(db *DB) *ArticlesRepo {
	return &ArticlesRepo{Pool: db.Pool, Ctx: db.Ctx}
}

func (fr *ArticlesRepo) Create(article *models.Article) error {
	query := `
		INSERT INTO articles (created_at, updated_at, title, link, published_at, description, feed_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (link) DO NOTHING
		RETURNING id`

	article.CreatedAt = time.Now()
	article.UpdatedAt = time.Now()

	err := fr.Pool.QueryRow(fr.Ctx, query,
		article.CreatedAt,
		article.UpdatedAt,
		article.Title,
		article.Link,
		article.PublishedAt,
		article.Description,
		article.FeedID,
	).Scan(&article.ID)
	if err != nil {
		return fmt.Errorf("failed to create feed: %w", err)
	}

	return nil
}
