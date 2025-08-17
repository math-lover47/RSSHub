package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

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

func (fs *FeedsService) AddFeed(name, url string) error {
	log := fs.log.With("op", "AddFeed")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	existing, err := fs.feedsRepo.GetByName(ctx, name)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Warn("failed to check existing of feed", "error", err)
			return fmt.Errorf("failed to check existing feed: %w", err)
		}
	}

	if errors.Is(err, pgx.ErrNoRows) && existing != nil {
		log.Warn("something is wrong")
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
		return nil, fmt.Errorf("cannot show negative number of feeds: %d", limit)
	}
	return fs.feedsRepo.GetN(limit)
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
