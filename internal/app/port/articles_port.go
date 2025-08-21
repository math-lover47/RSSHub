package port

import (
	"context"

	"RSSHub/internal/models"
)

type ArticlesRepoIfc interface {
	Create(ctx context.Context, article *models.Article) error
	CreateBatch(ctx context.Context, articles []*models.Article) error
	GetAllByFeedId(ctx context.Context, link string) ([]*models.Article, error)
	GetNByFeedId(ctx context.Context, feedId string, limit int) ([]*models.Article, error)
}

type ArticlesServiceIfc interface {
	GetArticles(ctx context.Context, idFeed string, limit int) ([]*models.Article, error)
}
