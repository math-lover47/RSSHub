package port

import (
	"context"

	"RSSHub/internal/models"
)

type ArticlesRepoIfc interface {
	Create(ctx context.Context, article *models.Article) error
	CreateBatch(ctx context.Context, articles []*models.Article) error
	GetByLink(ctx context.Context, link string) (*models.Article, error)
	GetByFeedId(ctx context.Context, feedId string, num int) ([]models.Article, error)
}

type ArticlesServiceIfc interface {
	GetArticles(ctx context.Context, idFeed string, num int) ([]models.Article, error)
}
