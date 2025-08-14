package postges

import (
	"RSSHub/internal/models"

	"github.com/jackc/pgx/v4"
)

type Repositories struct {
	Feed    FeedRepo
	Article ArticleRepo
}

type DB interface {
	Begin() (*pgx.Tx, error)
	Close() error
}

type FeedRepo interface {
	Create(feed *models.Feed) error
	// GetByName(name string) (*models.Feed, error)
	// GetAll() ([]*models.Feed, error)
	// GetN(limit int) ([]*models.Feed, error)
	// GetOldestNFeeds(n int) ([]*models.Feed, error)
	// Update(feed *models.Feed) error
	// Delete(name string) error
}

type ArticleRepo interface {
	Create(article *models.Article) error
	// GetByLink(link string) (*models.Article, error)
	// GetByFeedName(feedName string, limit int) ([]*models.Article, error)
	// BulkCreate(articles []*models.Article) error
}
