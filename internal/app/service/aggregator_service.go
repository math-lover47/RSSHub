package service

import (
	"RSSHub/internal/adapter/rss"
	"RSSHub/internal/app/port"
	"RSSHub/internal/config"
	"RSSHub/internal/models"
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"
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
) port.AggregatorServiceIfc {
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

// Run runs aggregator logic in background to read commands from other terminals
// and get data from active feeds.
func (as *AggregatorService) Run(ctx context.Context) error {
	as.mu.Lock()
	defer as.mu.Unlock()

	log := as.log.With("op", "Run")

	// creates local unix socket for terminal readings
	rs, err := rss.NewReaderSocket(ctx, as.wg, urlSocket)
	if err != nil {
		// if socket already exist return error
		return err
	}

	as.readerSocket = rs
	// initialize Aggregator params for worker pool
	as.ctx, as.cancel = context.WithCancel(ctx)
	as.jobs = make(chan *models.Feed, jobsSize)
	as.close = make(chan struct{})
	as.ticker = time.NewTicker(as.timerInterval)

	// run worker pool
	as.startWorkers()

	as.wg.Add(2)
	go as.runFetchLoop()
	go as.readerSocket.Run()

	// User message
	fmt.Printf("The background process for fetching feeds has started (interval = %v, workers = %d)\n",
		as.timerInterval, as.numWorkers)

	// Dev message
	log.Info("Start aggregator", "interval", as.timerInterval, "workers", as.numWorkers)
	return nil
}

// Stop aggregator logic in background
func (as *AggregatorService) Stop() error {
	as.mu.Lock()
	defer as.mu.Unlock()

	log := as.log.With("op", "Stop")

	as.ticker.Stop()
	as.cancel()
	close(as.jobs)
	as.wg.Wait()

	// User message
	fmt.Print("Graceful shutdown: aggregator stopped")

	// Dev message
	log.Info("Graceful shutdown: aggregator stopped")
	return nil
}

// startWorkers is worker pool that runs numWorkers concurrent goroutines to get information from feeds
func (as *AggregatorService) startWorkers() {
	numWorkers := atomic.LoadInt32(&as.numWorkers)
	for i := int32(0); i < numWorkers; i++ {
		as.wg.Add(1)
		go as.worker()
	}
}

// worker goroutine that process task from incoming job channel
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

// processFeed gets information from feeds
func (as *AggregatorService) processFeed(feed *models.Feed) {
	log := as.log.With("op", "processFeed")

	// log.Info("Fetching feed:", "name", feed.Name, "url", feed.URL)

	// gets rssFeed from given url in xml format
	rssFeed, err := as.parser.FetchFeed(feed.URL)
	if err != nil {
		log.Warn("Failed to fetch feed", "feed name", feed.Name, "error", err)
		return
	}

	// gets articles from given rssFeed and corresponding id
	articles, err := as.parser.ParseArticles(rssFeed, feed.ID)
	if err != nil {
		log.Warn("Failed to parse articles for feed", "feed name", feed.Name, "error", err)
		return
	}

	ctx, cancel1 := context.WithTimeout(as.ctx, time.Second*5)
	defer cancel1()
	// save those articles in db
	if err := as.articlesRepo.CreateBatch(ctx, articles); err != nil {
		log.Warn("Failed to save articles", "feed name", feed.Name, "error", err)
		return
	}

	ctx, cancel2 := context.WithTimeout(as.ctx, time.Second*5)
	defer cancel2()
	// update feed audition data
	if err := as.feedsRepo.Update(ctx, feed); err != nil {
		log.Warn("Failed to update feed", "feed name", feed.Name, "error", err)
		return
	}

	// log.Info("Successfully processed", "feed name", feed.Name, "number of articles", len(/* articles */))
}

// runFetchLoop sends tasks for worker pool and handles configuration changes
func (as *AggregatorService) runFetchLoop() {
	defer as.wg.Done()

	log := as.log.With("op", "runFetchLoop")

	as.fetchFeeds()

	for {
		select {
		// ensures that Unix socket are cleaned up on graceful shutdown
		case <-as.ctx.Done():
			err := os.Remove(urlSocket)
			if err != nil {
				log.Warn("cannot remove url socket", "error", err)
			}
			return
		// send task to jobs by certain interval
		case <-as.ticker.C:
			as.fetchFeeds()
		// change timerInterval
		case timerIntevalStr, ok := <-as.readerSocket.SetInterval():
			if !ok {
				log.Warn("cannot get timer interval")
			}
			as.SetInterval(timerIntevalStr)
		// change numWorkers
		case numWorkersStr, ok := <-as.readerSocket.SetWorker():
			if !ok {
				log.Warn("cannot get number of worker")
			}
			as.SetWorkers(numWorkersStr)
		// log error
		case errorMessage, ok := <-as.readerSocket.Errors():
			if !ok {
				log.Warn("cannot get error")
			}
			as.LogError(errorMessage)
		}
	}
}

// fetchFeeds pulls a batch of feeds and places them into the jobs channel for workers to process
func (as *AggregatorService) fetchFeeds() {
	log := as.log.With("op", "fetchFeeds")
	numWorkers := atomic.LoadInt32(&as.numWorkers)

	feeds, err := as.feedsRepo.GetNOldest(as.ctx, int(numWorkers)*2)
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

// SetWorker validates numWorkers and updates its value
func (as *AggregatorService) SetWorkers(numWorkers int32) {
	log := as.log.With("op", "SetWorker")

	oldVal := atomic.LoadInt32(&as.numWorkers)
	atomic.StoreInt32(&as.numWorkers, int32(numWorkers))

	// update
	if numWorkers > oldVal {
		diff := numWorkers - oldVal
		for i := 0; i < int(diff); i++ {
			as.wg.Add(1)
			go as.worker()
		}
	} else {
		diff := as.numWorkers - numWorkers
		for i := 0; i < int(diff); i++ {
			as.close <- struct{}{}
		}
	}

	// User message
	fmt.Printf("Number of workers changed from %d to %d\n", oldVal, as.numWorkers)

	// Dev message
	log.Info("Number of workers changed", "from", oldVal, "to", as.numWorkers)
}

func (as *AggregatorService) GetWorkers() int32 {
	as.mu.Lock()
	defer as.mu.Unlock()
	return as.numWorkers
}

// SetInterval validates durationStr and updates its value
func (as *AggregatorService) SetInterval(timerInteval time.Duration) {
	as.mu.Lock()
	defer as.mu.Unlock()

	log := as.log.With("op", "SetInterval")

	// validate
	oldVal := as.timerInterval.Minutes()
	as.timerInterval = timerInteval
	newVal := timerInteval.Minutes()

	// update
	if as.ticker != nil {
		as.ticker.Stop()
		as.ticker = time.NewTicker(as.timerInterval)
	}

	// User message
	fmt.Printf("Interval of fetching feeds changed from %f minutes to %f minutes\n", oldVal, newVal)

	// Dev message
	log.Info("Interval of fetching feeds changed", "from", oldVal, "to", newVal, "")
}

func (as *AggregatorService) GetInterval() time.Duration {
	as.mu.Lock()
	defer as.mu.Unlock()
	return as.timerInterval
}

func (as *AggregatorService) LogError(err models.ErrorMessage) {
	as.mu.Lock()
	defer as.mu.Unlock()

	// Convert arguments to a single comma-separated string
	argStr := ""
	for i := 0; i < len(err.Arguments); i += 2 {
		argStr += fmt.Sprintf("%v=[%v], ", err.Arguments[i], err.Arguments[i+1])
	}

	// Log the message with formatted arguments
	as.log.Info(err.Message, "args", argStr)
}
