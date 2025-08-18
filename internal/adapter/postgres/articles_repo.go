package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"RSSHub/internal/models"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type ArticlesRepo struct {
	Pool *pgxpool.Pool
	Ctx  context.Context
}

func NewArticlesRepo(db *DB) *ArticlesRepo {
	return &ArticlesRepo{Pool: db.Pool, Ctx: db.Ctx}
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

// GetByLink return article for given link
func (fr *ArticlesRepo) GetByLink(ctx context.Context, link string) (*models.Article, error) {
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
			link = $1`

	article := &models.Article{}

	err := fr.Pool.QueryRow(ctx, query, link).Scan(
		&article.ID,
		&article.CreatedAt,
		&article.UpdatedAt,
		&article.Title,
		&article.Link,
		&article.PublishedAt,
		&article.Description,
		&article.FeedID,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get article by link: %w", err)
	}
	return article, nil
}

// GetByFeedName return last n articles for given feed name
func (fr *ArticlesRepo) GetByFeedName(ctx context.Context, feedName string, limit int) ([]*models.Article, error) {
	query := `SELECT 
				a.created_at, 
				a.updated_at, 
				a.title, 
				a.link, 
				a.published_at, 
				a.description, 
				a.feed_id
			  FROM 
			  	articles a
			  JOIN feeds f ON a.feed_id = f.id 
			  WHERE 
			  	f.name = $1
			  ORDER BY 
			  	a.published_at DESC
			  LIMIT $2`

	rows, err := fr.Pool.Query(ctx, query, feedName, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get articles by feed name: %w", err)
	}
	defer rows.Close()
	var articles []*models.Article

	for rows.Next() {
		article := &models.Article{}
		if err := rows.Scan(
			&article.CreatedAt,
			&article.UpdatedAt,
			&article.Title,
			&article.Link,
			&article.PublishedAt,
			&article.Description,
			&article.FeedID,
		); err != nil {
			return nil, err
		}
		articles = append(articles, article)
	}

	return articles, nil
}
