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

type ArticlesService struct {
	ArticlesRepo port.ArticlesRepoIfc
	feedsRepo    port.FeedsRepoIfc
	log          *slog.Logger
}

func NewArticlesService(articlesRepo port.ArticlesRepoIfc, feedrepo port.FeedsRepoIfc, log *slog.Logger) port.ArticlesServiceIfc {
	return &ArticlesService{
		ArticlesRepo: articlesRepo,
		log:          log.With("service", "articles"),
		feedsRepo:    feedrepo,
	}
}

// GetArticles implements port.ArticlesServiceIfc.
func (as *ArticlesService) GetArticles(ctx context.Context, name string, limit int) ([]*models.Article, error) {
	log := as.log.With("op", "GetArticles")

	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()
	m, err := as.feedsRepo.Get(ctx, name, "")
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%s such a feed doesn't exist", name)
		}
		log.Warn("error with databe", "error", err)
		return nil, fmt.Errorf("unkown error")
	}

	var articles []*models.Article
	if limit == 0 {
		articles, err = as.ArticlesRepo.GetAllByFeedId(ctx, m.ID)
	} else {
		articles, err = as.ArticlesRepo.GetNByFeedId(ctx, m.ID, limit)
	}
	if err != nil || len(articles) == 0 {
		if errors.Is(err, pgx.ErrNoRows) || len(articles) == 0 {
			return nil, fmt.Errorf("%s such a feed doesn't have articles", name)
		}
		log.Warn("error with databe", "error", err)
		return nil, fmt.Errorf("unkown error")
	}
	return articles, nil
}
