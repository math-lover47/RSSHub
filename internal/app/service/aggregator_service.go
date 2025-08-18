package service

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"RSSHub/internal/adapter/rss"
	"RSSHub/internal/app/port"
	"RSSHub/internal/config"
	"RSSHub/internal/models"
)

const (
	urlSocket = "/tmp/rss.sock"
	jobsSize  = 100
)

type AggregatorService struct {
	feedsRepo    port.FeedsRepoIfc
	articlesRepo port.ArticlesRepoIfc
	readerSocket port.ReaderSocket

	wg     *sync.WaitGroup
	mu     *sync.Mutex
	ticker *time.Ticker
	jobs   chan *models.Feed
	close  chan struct{} // to close some goroutine

	ctx    context.Context
	cancel context.CancelFunc

	numWorkers    int32
	timerInterval time.Duration

	parser *rss.Parser
	log    *slog.Logger
}

func NewAggregator(
	feedsRepo port.FeedsRepoIfc,
	articlesRepo port.ArticlesRepoIfc,
	aggCfg *config.Aggregator,
	log *slog.Logger,
) port.AggregatorIfc {
	return &AggregatorService{
		feedsRepo:     feedsRepo,
		articlesRepo:  articlesRepo,
		timerInterval: aggCfg.TimerInterval,
		numWorkers:    int32(aggCfg.NumWorkers),
		parser:        rss.NewParser(),
		mu:            &sync.Mutex{},
		wg:            &sync.WaitGroup{},
		log:           log.With("service", "aggregator"),
	}
}

func (as *AggregatorService) Start(ctx context.Context) error {
	as.mu.Lock()
	defer as.mu.Unlock()

	rs, err := rss.NewReaderSocket(ctx, as.wg, urlSocket)
	if err != nil {
		return err
	}

	as.readerSocket = rs

	as.ctx, as.cancel = context.WithCancel(ctx)
	as.jobs = make(chan *models.Feed, jobsSize)
	as.close = make(chan struct{})
	as.ticker = time.NewTicker(as.timerInterval)

	as.startWorkers()

	as.wg.Add(2)
	go as.runFetchLoop()
	go as.readerSocket.Run()

	fmt.Printf("The background process for fetching feeds has started (interval = %v, workers = %d)\n",
		as.timerInterval, atomic.LoadInt32(&as.numWorkers))

	return nil
}

func (as *AggregatorService) Stop() error {
	as.mu.Lock()
	defer as.mu.Unlock()

	log := as.log.With("op", "Stop")

	as.ticker.Stop()
	as.cancel()
	close(as.jobs)
	as.wg.Wait()

	log.Info("Graceful shutdown: aggregator stopped")
	return nil
}

func (as *AggregatorService) startWorkers() {
	numWorkers := atomic.LoadInt32(&as.numWorkers)
	for i := int32(0); i < numWorkers; i++ {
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
		case <-as.close:
			return
		case <-as.ctx.Done():
			return
		}
	}
}

func (as *AggregatorService) processFeed(feed *models.Feed) {
	log := as.log.With("op", "processFeed")

	// log.Info("Fetching feed:", "name", feed.Name, "url", feed.URL)

	rssFeed, err := as.parser.FetchFeed(feed.URL)
	if err != nil {
		log.Warn("Failed to fetch feed", "feed name", feed.Name, "error", err)
		return
	}

	articles, err := as.parser.ParseArticles(rssFeed, feed.ID)
	if err != nil {
		log.Warn("Failed to parse articles for feed", "feed name", feed.Name, "error", err)
		return
	}

	if err := as.articlesRepo.BulkCreate(articles); err != nil {
		log.Warn("Failed to save articles", "feed name", feed.Name, "error", err)
		return
	}

	if err := as.feedsRepo.Update(feed); err != nil {
		log.Warn("Failed to update feed", "feed name", feed.Name, "error", err)
		return
	}

	// log.Info("Successfully processed", "feed name", feed.Name, "number of articles", len(/* articles */))
}

func (as *AggregatorService) runFetchLoop() {
	defer as.wg.Done()

	log := as.log.With("op", "runFetchLoop")

	as.fetchFeeds()

	for {
		select {
		case <-as.ctx.Done():
			err := os.Remove(urlSocket)
			if err != nil {
				log.Warn("cannot remove url socket", "error", err)
			}
			return
		case <-as.ticker.C:
			as.fetchFeeds()
		case duration, ok := <-as.readerSocket.SetInterval():
			if !ok {
				log.Warn("cannot get timer interval")
			}
			as.SetInterval(duration)
		case n, ok := <-as.readerSocket.SetWorker():
			if !ok {
				log.Warn("cannot get number of worker")
			}
			as.SetWorker(n)
		}
	}
}

func (as *AggregatorService) fetchFeeds() {
	log := as.log.With("op", "fetchFeeds")
	numWorkers := atomic.LoadInt32(&as.numWorkers)

	feeds, err := as.feedsRepo.GetOldestNFeeds(int(numWorkers) * 2)
	if err != nil {
		log.Warn("fetch feeds", "error", err)
		return
	}
	fmt.Printf("fetch feeds: get last %d feeds\n", len(feeds))

	for _, feed := range feeds {
		select {
		case as.jobs <- feed:
		case <-as.ctx.Done():
			return
		}
	}
}

func (as *AggregatorService) SetWorker(numWorkers int) {
	log := as.log.With("op", "SetWorker")
	oldVal := atomic.LoadInt32(&as.numWorkers)

	if numWorkers <= 0 || int(oldVal) == (numWorkers) || numWorkers > 100 {
		log.Warn("number workers: less than zero, equal or more than 100", "numWorkers", numWorkers)
		return
	}
	fmt.Printf("number of workers: set from %d to %d\n", oldVal, numWorkers)

	if err := as.Resize(numWorkers); err != nil {
		log.Warn("number workers: less than zero or equal", "numWorkers", numWorkers)
		return
	}
}

func (as *AggregatorService) Resize(numWorkers int) error {
	if numWorkers < 1 {
		return fmt.Errorf("number of workers must be at least 1")
	}

	log := as.log.With("op", "Resize")

	oldVal := atomic.LoadInt32(&as.numWorkers)
	atomic.StoreInt32(&as.numWorkers, int32(numWorkers))

	if numWorkers > int(oldVal) {
		diff := numWorkers - int(oldVal)
		for i := 0; i < diff; i++ {
			as.wg.Add(1)
			go as.worker()
		}
	} else {
		diff := int(as.numWorkers) - numWorkers
		for i := 0; i < diff; i++ {
			as.close <- struct{}{}
		}
	}

	log.Info("number of workers successfully resized", "from", oldVal, "to", as.numWorkers)

	return nil
}

func (as *AggregatorService) SetInterval(durationStr string) {
	as.mu.Lock()
	defer as.mu.Unlock()

	log := as.log.With("op", "SetInterval")

	d, err := time.ParseDuration(durationStr)
	if err != nil {
		log.Warn("timer interval: invalid duration format", "error", err)
		return
	}

	fmt.Printf("timer interval: set from %d to %d\n", as.timerInterval, d)

	oldVal := as.timerInterval
	as.timerInterval = d

	if as.ticker != nil {
		as.ticker.Stop()
		as.ticker = time.NewTicker(d)
	}

	log.Info("timer interval successfully changed", "from", oldVal, "to", as.timerInterval)
}
