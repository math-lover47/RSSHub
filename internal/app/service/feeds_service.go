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

	existing, err := fs.feedsRepo.GetByName(ctx, name)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			// Dev message
			log.Warn("failed to check existing of feed", "error", err)
			return fmt.Errorf("failed to check existing feed: %w", err)
		}
	}

	if errors.Is(err, pgx.ErrNoRows) && existing != nil {
		log.Warn("feed already in db", "name", name, "url", url)
		return fmt.Errorf("feed with name '%s' already exists", name)
	}

	// gets rssFeed from given url in xml format
	_, err = rss.NewParser().FetchFeed(url)
	if err != nil {
		return err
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

	feed, err := fs.feedsRepo.GetByName(ctx, name)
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
