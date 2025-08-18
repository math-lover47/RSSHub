package port

import (
	"context"

	"RSSHub/internal/models"
)

type ArticlesRepoIfc interface {
	Create(ctx context.Context, article *models.Article) error
	CreateBatch(ctx context.Context, articles []*models.Article) error
	GetByLink(ctx context.Context, link string) (*models.Article, error)
	GetByFeedName(ctx context.Context, feedName string, limit int) ([]*models.Article, error)
}

type ArticlesServiceIfc interface{}
