package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"RSSHub/internal/models"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type ArticlesRepo struct {
	Pool *pgxpool.Pool
	log  *slog.Logger
}

func NewArticlesRepo(log *slog.Logger, db *DB) *ArticlesRepo {
	return &ArticlesRepo{
		Pool: db.Pool,
		log:  log.With("repo", "ArticlesRepo"),
	}
}

// Create save article in db
func (fr *ArticlesRepo) Create(ctx context.Context, article *models.Article) error {
	query := `
		INSERT INTO articles (created_at, updated_at, title, link, published_at, description, feed_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (link) DO NOTHING
		RETURNING id`

	article.CreatedAt = time.Now()
	article.UpdatedAt = time.Now()

	err := fr.Pool.QueryRow(ctx, query,
		article.CreatedAt,
		article.UpdatedAt,
		article.Title,
		article.Link,
		article.PublishedAt,
		article.Description,
		article.FeedID,
	).Scan(&article.ID)
	if err != nil {
		return fmt.Errorf("failed to create article: %w", err)
	}

	return nil
}

// CreateBatch saves batch of articles in db
func (fr *ArticlesRepo) CreateBatch(ctx context.Context, articles []*models.Article) error {
	if len(articles) == 0 {
		return nil
	}

	valueStrings := make([]string, 0, len(articles))
	valueArgs := make([]interface{}, 0, len(articles)*7)

	for i, article := range articles {
		article.CreatedAt = time.Now()
		article.UpdatedAt = time.Now()

		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			i*7+1, i*7+2, i*7+3, i*7+4, i*7+5, i*7+6, i*7+7))

		valueArgs = append(valueArgs,
			article.Title,
			article.Link,
			article.PublishedAt,
			article.Description,
			article.FeedID,
			article.CreatedAt,
			article.UpdatedAt,
		)
	}

	query := fmt.Sprintf(`
		INSERT INTO articles (title, link, published_at, description, feed_id, created_at, updated_at)
		VALUES %s
		ON CONFLICT (link) DO NOTHING`,
		strings.Join(valueStrings, ","))

	_, err := fr.Pool.Query(ctx, query, valueArgs...)
	if err != nil {
		return fmt.Errorf("failed to bulk create articles: %w", err)
	}

	return nil
}

// GetAllByFeedId return all articles for given feed id
func (fr *ArticlesRepo) GetAllByFeedId(ctx context.Context, feedId string) ([]*models.Article, error) {
	log := fr.log.With("op", "GetAllByFeedId")

	query := `
		SELECT 
			id, 
			created_at, 
			updated_at, 
			title, 
			link, 
			published_at, 
			description, 
			feed_id
		FROM 
			articles
		WHERE 
			feed_id = $1
		ORDER BY 
			created_at DESC`

	rows, err := fr.Pool.Query(ctx, query, feedId)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, fmt.Errorf("failed to get article by link: %w", err)
	}

	defer rows.Close()
	var articles []*models.Article

	for rows.Next() {
		article := &models.Article{}
		if err := rows.Scan(
			&article.ID,
			&article.CreatedAt,
			&article.UpdatedAt,
			&article.Title,
			&article.Link,
			&article.PublishedAt,
			&article.Description,
			&article.FeedID,
		); err != nil {
			log.Warn("cannot scan", "error", err)
			return nil, err
		}
		articles = append(articles, article)
	}

	return articles, nil
}

func (fr *ArticlesRepo) GetNByFeedId(ctx context.Context, feedId string, limit int) ([]*models.Article, error) {
	log := fr.log.With("op", "GetNByFeedId")
	q := `SELECT
			id,
			created_at,
			updated_at,
			title,
			link,
			published_at,
			description
			FROM articles
		WHERE 
			feed_id = $1
		ORDER BY 
			created_at DESC 
		LIMIT $2`

	articles := make([]*models.Article, 0)
	row, err := fr.Pool.Query(ctx, q, feedId, limit)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, err
	}
	for row.Next() {
		article := &models.Article{}
		err := row.Scan(&article.ID,
			&article.CreatedAt,
			&article.UpdatedAt,
			&article.Title,
			&article.Link,
			&article.PublishedAt,
			&article.Description)
		if err != nil {
			log.Warn("cannot scan", "error", err)
			continue
		}
		articles = append(articles, article)

	}
	return articles, nil
}
