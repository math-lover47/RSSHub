package cli

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"RSSHub/internal/adapter/postgres"
	"RSSHub/internal/adapter/rss"
	"RSSHub/internal/app/port"
	"RSSHub/internal/app/service"
	"RSSHub/internal/config"
)

type CliHandler struct {
	ctx  context.Context
	fs   *flag.FlagSet
	args []string

	log *slog.Logger

	aggrService     port.AggregatorServiceIfc
	feedsService    port.FeedsServiceIfc
	articlesService port.ArticlesServiceIfc
	writer          *rss.WriterSocket
}

const waitTime = 5

// Execute run CLI application
func Execute(ctx context.Context, log *slog.Logger) error {
	// Centralized command parsing
	if len(os.Args) < 2 {
		printHelp()
		return port.ErrHelp
	}

	command := strings.ToLower(os.Args[1])

	if command == "--help" || command == "-h" || command == "help" {
		printHelp()
		return port.ErrHelp
	}

	cmdIdx, fs, err := validateCommand(command)
	if err != nil {
		return err
	}

	cfg := config.LoadConfig()

	// Establish database connection
	db, err := postgres.Start(ctx, cfg.DB)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Repositories and services
	feedsRepo := postgres.NewFeedsRepo(log, db)
	feedsService := service.NewFeedsService(log, feedsRepo)
	articlesRepo := postgres.NewArticlesRepo(log, db)
	articlesService := service.NewArticlesService(articlesRepo, feedsRepo, log)

	cliHandler := &CliHandler{
		articlesService: articlesService,
		feedsService:    feedsService,

		args: os.Args[2:],
		fs:   fs,

		ctx: ctx,
		log: log.With("handler", "cli"),
	}

	if cliHandler.aggrService == nil {
		cliHandler.aggrService = service.NewAggregator(feedsRepo, articlesRepo, cfg.Agg, log)
	}

	// Dispatch based on command ID
	switch cmdIdx {
	case cmdFetch:
		return cliHandler.Fetch()
	case cmdAdd:
		return cliHandler.Add()
	case cmdSetInterval:
		return cliHandler.SetInterval()
	case cmdSetWorkers:
		return cliHandler.SetWorkers()
	case cmdList:
		return cliHandler.List()
	case cmdDelete:
		return cliHandler.Delete()
	case cmdArticles:
		return cliHandler.Articles()
	default:
		return fmt.Errorf("unknown command ID: %d", cmdIdx)
	}
}

// Fetch handles "fetch" command
func (cli *CliHandler) Fetch() error {
	if err := cli.aggrService.Run(cli.ctx); err != nil {
		return err
	}
	<-cli.ctx.Done() // wait for signal
	return cli.aggrService.Stop()
}

// SetInterval handles "set-interval" command
func (cli *CliHandler) SetInterval() error {
	// send command to socket
	writer, err := rss.NewWriterSocket(urlSocket, cli.log)
	if err != nil {
		// User message
		return err
	}
	cli.writer = writer

	timerInterval, err := cli.validateSetInterval()
	if err != nil {
		return err
	}

	if err := cli.writer.WriteSetInterval(timerInterval); err != nil {
		// User message
		return err
	}

	// User message
	fmt.Printf("Interval of fetching feeds changed from to %.2f minutes\n", timerInterval.Minutes())

	return port.ErrCloseZeroExit
}

// SetWorkers handles "set-workers" command
func (cli *CliHandler) SetWorkers() error {
	numWorkers, err := cli.validateSetWorkers()
	if err != nil {
		// User message
		return err
	}
	writer, err := rss.NewWriterSocket(urlSocket, cli.log)
	if err != nil {
		// User message
		return err
	}
	cli.writer = writer

	if err := cli.writer.WriteSetWorkers(numWorkers); err != nil {
		// User message
		return errWriterSocket
	}
	// User message
	fmt.Printf("Number of workers changed to %d\n", numWorkers)
	return port.ErrCloseZeroExit
}

// Add handles "add --name _ --url _" command
func (cli *CliHandler) Add() error {
	name, url, err := cli.validateAdd()
	if err != nil {
		// User message
		return err
	}

	ctx, cancel := context.WithTimeout(cli.ctx, waitTime*time.Second)
	defer cancel()

	if err := cli.feedsService.AddFeed(ctx, name, url); err != nil {
		// User message
		return err
	}

	fmt.Printf("Feed [%s] was added...\n", name)
	return port.ErrCloseZeroExit
}

// List handles "list --num _" command
func (cli *CliHandler) List() error {
	n, err := cli.validateList()
	if err != nil {
		// User message
		return err
	}

	ctx, cancel := context.WithTimeout(cli.ctx, waitTime*time.Second)
	defer cancel()

	feeds, err := cli.feedsService.ListFeeds(ctx, n)
	if err != nil {
		// User message
		return err
	}

	fmt.Printf("# Available RSS Feeds\n\n")

	for i, feed := range feeds {
		fmt.Printf("%d. Name: %s\n", i+1, feed.Name)
		fmt.Printf("   URL: %s\n", feed.URL)
		fmt.Printf("   Added: %s\n\n", feed.CreatedAt)
	}
	return port.ErrCloseZeroExit
}

// Delete handles "delete --name _" command
func (cli *CliHandler) Delete() error {
	name, err := cli.validateDelete()
	if err != nil {
		// User message
		return err
	}

	ctx, cancel := context.WithTimeout(cli.ctx, waitTime*time.Second)
	defer cancel()

	if err := cli.feedsService.DeleteFeed(ctx, name); err != nil {
		// User message
		return err
	}

	// User message
	fmt.Printf("Feed [%s] was deleted...\n", name)
	return port.ErrCloseZeroExit
}

// Articles handles "articles --feed-name feed --num n" command
func (cli *CliHandler) Articles() error {
	// Articles logic...
	log := cli.log.With("op", "Articles")
	name, num, err := cli.validateArticles()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(cli.ctx, waitTime*time.Second)
	defer cancel()

	articles, err := cli.articlesService.GetArticles(ctx, name, num)
	if err != nil {
		log.Warn("error to get articles", "error", err)
		return err
	}

	fmt.Printf("Feed: %s\n\n", name)
	for i, article := range articles {
		spaces := strings.Repeat(" ", len(fmt.Sprintf("%d. ", i+1)))
		fmt.Printf("%d. [%s] %s\n%s%s\n\n", i+1, article.CreatedAt.Format("2006-01-02"), article.Title, spaces, article.Link)
	}

	return port.ErrCloseZeroExit
}

// printHelp prints help message
func printHelp() {
	fmt.Println(`Usage:
  rsshub COMMAND [OPTIONS]

Common Commands:
  add             add new RSS feed
  set-interval    set RSS fetch interval
  set-workers     set number of workers
  list            list available RSS feeds
  delete          delete RSS feed
  articles        show latest articles
  fetch           starts the background process that periodically fetches and processes RSS feeds using a worker pool`)
}
