package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"RSSHub/internal/adapter/rss"
	"RSSHub/internal/app/port"
	"RSSHub/internal/models"

	"github.com/jackc/pgx/v4"
)

type FeedsService struct {
	log       *slog.Logger
	feedsRepo port.FeedsRepoIfc
}

func NewFeedsService(log *slog.Logger, feedsRepo port.FeedsRepoIfc) port.FeedsServiceIfc {
	return &FeedsService{
		log:       log.With("service", "feeds"),
		feedsRepo: feedsRepo,
	}
}

func (fs *FeedsService) AddFeed(ctx context.Context, name, url string) error {
	log := fs.log.With("op", "AddFeed")

	existingFeed, err := fs.feedsRepo.Get(ctx, name, url)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		// Dev message
		log.Warn("failed to check existing of feed", "error", err)
		// User message
		return fmt.Errorf("failed to check existing feed: %w", err)
	}
	if existingFeed != nil {
		// Dev message
		log.Warn("feed already in db", "name", name, "url", url)
		// User message
		return fmt.Errorf("feed with name '%s' and url '%s' already exists: \nexistingFeedName '%s', existingFeedURL '%s'", name, url, existingFeed.Name, existingFeed.URL)
	}

	// validate url of feed
	_, err = rss.NewParser().FetchFeed(url)
	if err != nil {
		// Dev message
		log.Warn("invalid url", "name", name, "url", url)
		// User message
		return fmt.Errorf("cannot parse feed with invalid url '%s'", url)
	}

	feed := &models.Feed{
		Name: name,
		URL:  url,
	}

	if err := fs.feedsRepo.Create(ctx, feed); err != nil {
		return fmt.Errorf("failed to create feed: %w", err)
	}

	return nil
}

func (fs *FeedsService) ListFeeds(ctx context.Context, limit int) ([]*models.Feed, error) {
	if limit == 0 {
		return fs.feedsRepo.GetAll(ctx)
	} else if limit < 0 {
		return nil, fmt.Errorf("cannot show negative number of feeds: %d", limit)
	}
	return fs.feedsRepo.GetN(ctx, limit)
}

func (fs *FeedsService) DeleteFeed(ctx context.Context, name string) error {
	log := fs.log.With("op", "DeleteFeed")

	feed, err := fs.feedsRepo.Get(ctx, name, "")
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return port.ErrNoFeed
		}
		log.Warn("error to get feed", "error", err)
		return err
	}

	err = fs.feedsRepo.Delete(ctx, feed.Name)
	if err != nil {
		log.Warn("error to delete feed", "error", err)
		return err
	}

	return nil
}
