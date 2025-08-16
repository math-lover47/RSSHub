package port

import "RSSHub/internal/models"

type FeedsRepoIfc interface {
	Create(feed *models.Feed) error
	GetByName(name string) (*models.Feed, error)
	GetAll() ([]*models.Feed, error)
	GetN(limit int) ([]*models.Feed, error)
	GetOldestNFeeds(n int) ([]*models.Feed, error)
	Update(feed *models.Feed) error
	Delete(name string) error
}

type FeedsServiceIfc interface {
	AddFeed(name, url string) error
	ListFeeds(limit int) ([]*models.Feed, error)
}
