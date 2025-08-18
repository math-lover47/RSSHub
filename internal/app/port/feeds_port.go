package port

import (
	"context"
	"errors"

	"RSSHub/internal/models"
)

var ErrNoFeed = errors.New("feed doesn't exist")

type FeedsRepoIfc interface {
	Create(feed *models.Feed) error
	GetByName(ctx context.Context, name string) (*models.Feed, error)
	GetAll() ([]*models.Feed, error)
	GetN(limit int) ([]*models.Feed, error)
	GetOldestNFeeds(n int) ([]*models.Feed, error)
	Update(feed *models.Feed) error
	Delete(ctx context.Context, name string) error
}

type FeedsServiceIfc interface {
	AddFeed(name, url string) error
	ListFeeds(limit int) ([]*models.Feed, error)
	DeleteFeed(ctx context.Context, name string) error
}
