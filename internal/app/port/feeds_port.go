package port

import (
	"context"
	"errors"

	"RSSHub/internal/models"
)

var ErrNoFeed = errors.New("feed doesn't exist")

type FeedsRepoIfc interface {
	Create(ctx context.Context, feed *models.Feed) error
	GetByName(ctx context.Context, name string) (*models.Feed, error)
	GetAll(ctx context.Context) ([]*models.Feed, error)
	GetN(ctx context.Context, limit int) ([]*models.Feed, error)
	GetNOldest(ctx context.Context, n int) ([]*models.Feed, error)
	Update(ctx context.Context, feed *models.Feed) error
	Delete(ctx context.Context, name string) error
}

type FeedsServiceIfc interface {
	AddFeed(ctx context.Context, name, url string) error
	ListFeeds(ctx context.Context, limit int) ([]*models.Feed, error)
	DeleteFeed(ctx context.Context, name string) error
}
