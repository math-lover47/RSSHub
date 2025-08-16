package port

import "RSSHub/internal/models"

type ArticlesRepoIfc interface {
	Create(article *models.Article) error
	GetByLink(link string) (*models.Article, error)
	GetArticlesByFeedName(feedName string, limit int) ([]*models.Article, error)
	BulkCreate(articles []*models.Article) error
}

type ArticlesServiceIfc interface{}
