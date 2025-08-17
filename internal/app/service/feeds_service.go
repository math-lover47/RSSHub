package service

import (
	"RSSHub/internal/app/port"
	"RSSHub/internal/models"
	"fmt"
)

type FeedsService struct {
	feedsRepo port.FeedsRepoIfc
}

func NewFeedsService(feedsRepo port.FeedsRepoIfc) port.FeedsServiceIfc {
	return &FeedsService{feedsRepo: feedsRepo}
}

func (fs *FeedsService) AddFeed(name, url string) error {
	existing, err := fs.feedsRepo.GetByName(name)
	if err != nil {
		return fmt.Errorf("failed to check existing feed: %w", err)
	}

	if existing != nil {
		return fmt.Errorf("feed with name '%s' already exists", name)
	}

	feed := &models.Feed{
		Name: name,
		URL:  url,
	}

	if err := fs.feedsRepo.Create(feed); err != nil {
		return fmt.Errorf("failed to create feed: %w", err)
	}

	return nil
}

func (fs *FeedsService) ListFeeds(limit int) ([]*models.Feed, error) {
	if limit == 0 {
		return fs.feedsRepo.GetAll()
	} else if limit < 0 {
		return nil, fmt.Errorf("Cannot show negative number of feeds: %d", limit)
	}
	return fs.feedsRepo.GetN(limit)
}

func (fs *FeedsService) DeleteFeed(name string) error {
	return fs.feedsRepo.Delete(name)
}
