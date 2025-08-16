package service

import "RSSHub/internal/app/port"

type ArticlesService struct {
	ArticlesRepo port.ArticlesRepoIfc
}

func NewArticlesService(articlesRepo port.ArticlesRepoIfc) port.ArticlesServiceIfc {
	return &ArticlesService{ArticlesRepo: articlesRepo}
}
