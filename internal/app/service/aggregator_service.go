package service

import (
	"RSSHub/internal/adapter/rss"
	"RSSHub/internal/app/port"
	"RSSHub/internal/config"
	"RSSHub/internal/models"
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

type AggregatorService struct {
	feedsRepo    port.FeedsRepoIfc
	articlesRepo port.ArticlesRepoIfc

	wg      *sync.WaitGroup
	mu      *sync.Mutex
	ticker  *time.Ticker
	jobs    chan *models.Feed
	running bool

	ctx    context.Context
	cancel context.CancelFunc

	workersCount  int32
	timerInterval time.Duration

	parser *rss.Parser
}

func NewAggregator(feedsRepo port.FeedsRepoIfc, articlesRepo port.ArticlesRepoIfc, aggCfg *config.Aggregator) port.AggregatorIfc {
	return &AggregatorService{
		feedsRepo:     feedsRepo,
		articlesRepo:  articlesRepo,
		timerInterval: aggCfg.TimerInterval,
		workersCount:  int32(aggCfg.WorkersCount),
		parser:        rss.NewParser(),
	}
}

func (as *AggregatorService) Start(ctx context.Context) error {
	as.mu.Lock()
	defer as.mu.Unlock()

	if as.running {
		return fmt.Errorf("aggregator is already running")
	}

	as.ctx, as.cancel = context.WithCancel(ctx)
	as.jobs = make(chan *models.Feed, 100)
	as.ticker = time.NewTicker(as.timerInterval)
	as.running = true

	as.startWorkers()

	as.wg.Add(1)
	go as.runFetchLoop()

	log.Printf("The background process for fetching feeds has started (interval = %v, workers = %d)\n",
		as.timerInterval, atomic.LoadInt32(&as.workersCount))

	return nil
}
func (as *AggregatorService) Stop() error                 { return nil }
func (as *AggregatorService) SetInterval(d time.Duration) {}
func (as *AggregatorService) Resize(workers int) error    { return nil }

func (as *AggregatorService) startWorkers() {
	workersCount := atomic.LoadInt32(&as.workersCount)
	for i := int32(0); i < workersCount; i++ {
		as.wg.Add(1)
		go as.worker()
	}
}

func (as *AggregatorService) worker() {
	defer as.wg.Done()

	for {
		select {
		case feed, ok := <-as.jobs:
			if !ok {
				return
			}
			as.processFeed(feed)
		case <-as.ctx.Done():
			return
		}
	}
}

func (as *AggregatorService) processFeed(feed *models.Feed) {
	log.Printf("Fetching feed: %s from %s\n", feed.Name, feed.URL)

	rssFeed, err := as.parser.FetchFeed(feed.URL)
	if err != nil {
		log.Printf("Failed to fetch feed %s: %v\n", feed.Name, err)
		return
	}

	articles, err := as.parser.ParseArticles(rssFeed, feed.ID)
	if err != nil {
		log.Printf("Failed to parse articles for feed %s: %v\n", feed.Name, err)
		return
	}

	if err := as.articlesRepo.BulkCreate(articles); err != nil {
		log.Printf("Failed to save articles for feed %s: %v\n", feed.Name, err)
		return
	}

	if err := as.feedsRepo.Update(feed); err != nil {
		log.Printf("Failed to update feed %s: %v\n", feed.Name, err)
		return
	}

	log.Printf("Successfully processed feed %s, found %d articles\n", feed.Name, len(articles))
}

func (as *AggregatorService) runFetchLoop() {
	defer as.wg.Done()

	as.fetchFeeds()

	for {
		select {
		case <-as.ctx.Done():
			return
		case <-as.ticker.C:
			as.fetchFeeds()
		}
	}
}

func (as *AggregatorService) fetchFeeds() {
	workersCount := atomic.LoadInt32(&as.workersCount)
	feeds, err := as.feedsRepo.GetOldestNFeeds(int(workersCount) * 2)
	if err != nil {
		log.Printf("Failed to get feeds: %v\n", err)
		return
	}

	for _, feed := range feeds {
		select {
		case as.jobs <- feed:
		case <-as.ctx.Done():
			return
		}
	}
}
