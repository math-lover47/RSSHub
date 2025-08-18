package cli

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"RSSHub/internal/adapter/postgres"
	"RSSHub/internal/adapter/rss"
	"RSSHub/internal/app/port"
	"RSSHub/internal/app/service"
	"RSSHub/internal/config"
)

const urlSocket = "/tmp/rss.sock"

var aggregatorInstance port.AggregatorIfc

type commandID int

const (
	cmdFetch commandID = iota
	cmdAdd
	cmdSetInterval
	cmdSetWorkers
	cmdList
	cmdDelete
	cmdArticles
)

func validateCommand(command string) (commandID, *flag.FlagSet, error) {
	commands := []*flag.FlagSet{
		flag.NewFlagSet("fetch", flag.ExitOnError),
		flag.NewFlagSet("add", flag.ExitOnError),
		flag.NewFlagSet("set-interval", flag.ExitOnError),
		flag.NewFlagSet("set-workers", flag.ExitOnError),
		flag.NewFlagSet("list", flag.ExitOnError),
		flag.NewFlagSet("delete", flag.ExitOnError),
		flag.NewFlagSet("articles", flag.ExitOnError),
	}

	var cmdIdx commandID = -1
	var fs *flag.FlagSet
	for i := range commands {
		if commands[i].Name() == command {
			cmdIdx = commandID(i)
			fs = commands[i]
			break
		}
	}
	if cmdIdx == -1 {
		return 0, nil, fmt.Errorf("unknown command: %s", command)
	}
	return cmdIdx, fs, nil
}

func Execute(ctx context.Context) error {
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
	db, err := postgres.NewDB(ctx, cfg.DB)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	// Repositories and services
	feedsRepo := postgres.NewFeedsRepo(db)
	articlesRepo := postgres.NewArticlesRepo(db)
	feedsService := service.NewFeedsService(log, feedsRepo)
	articlesService := service.NewArticlesService(articlesRepo)

	if aggregatorInstance == nil {
		aggregatorInstance = service.NewAggregator(feedsRepo, articlesRepo, cfg.Agg, log)
	}

	// Dispatch based on command ID
	switch cmdIdx {
	case cmdFetch:
		return handleFetch(ctx, aggregatorInstance)
	case cmdAdd:
		return handleAdd(ctx, fs, os.Args[2:], feedsService)
	case cmdSetInterval:
		return handleSetInterval(ctx, fs, os.Args[2:], aggregatorInstance)
	case cmdSetWorkers:
		return handleSetWorkers(os.Args[2:])
	case cmdList:
		return handleList(ctx, fs, os.Args[2:], feedsService)
	case cmdDelete:
		return handleDelete(ctx, fs, os.Args[2:], feedsService)
	case cmdArticles:
		return handleArticles(ctx, fs, os.Args[2:], articlesService)
	default:
		return fmt.Errorf("unknown command ID: %d", cmdIdx)
	}
}

func handleFetch(ctx context.Context, aggregator port.AggregatorIfc) error {
	if err := aggregator.Start(ctx); err != nil {
		return err
	}
	return nil
}

func handleSetInterval(ctx context.Context, fs *flag.FlagSet, args []string, aggregator port.AggregatorIfc) error {
	if len(args) < 1 {
		return fmt.Errorf("duration is required")
	}

	writer, err := rss.NewWriterSocket(urlSocket)
	if err != nil {
		slog.Warn("error with writer", "error", err)
		return fmt.Errorf("rss is not fetching or socket doesn't listening")
	}

	if err := writer.WriteSetInterval(args[0]); err != nil {
		slog.Warn("error with writer", "error", err)
		return err
	}

	fmt.Println("new value set")

	return port.ErrCloseZeroExit
}

func handleSetWorkers(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("number of workers is required")
	}

	n, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("input an integer")
	}

	writer, err := rss.NewWriterSocket(urlSocket)
	if err != nil {
		slog.Warn("error with writer", "error", err)
		return fmt.Errorf("rss is not fetching or socket doesn't listening")
	}

	if err := writer.WriteSetWorkers(n); err != nil {
		slog.Warn("error with writer", "error", err)
		return err
	}
	fmt.Println("new value set")
	return port.ErrCloseZeroExit
}

func handleAdd(ctx context.Context, fs *flag.FlagSet, args []string, service port.FeedsServiceIfc) error {
	name := fs.String("name", "", "Feed name")
	url := fs.String("url", "", "RSS feed URL to add")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *name == "" || *url == "" {
		return fmt.Errorf("both name and url are required")
	}

	if err := service.AddFeed(*name, *url); err != nil {
		return err
	}
	return port.ErrCloseZeroExit
}

func handleList(ctx context.Context, fs *flag.FlagSet, args []string, service port.FeedsServiceIfc) error {
	nStr := fs.String("num", "0", "Number of feeds to show")
	if err := fs.Parse(args); err != nil {
		return err
	}
	n, err := strconv.Atoi(*nStr)
	if err != nil {
		return fmt.Errorf("input an integer")
	}
	feeds, err := service.ListFeeds(n)
	if err != nil {
		return err
	}

	for i, feed := range feeds {
		fmt.Printf("%d. Name: %s\n", i+1, feed.Name)
		fmt.Printf("   URL: %s\n", feed.URL)
		fmt.Printf("   Added: %s\n\n", feed.CreatedAt)
	}
	return port.ErrCloseZeroExit
}

func handleDelete(ctx context.Context, fs *flag.FlagSet, args []string, service port.FeedsServiceIfc) error {
	name := fs.String("name", "", "Feed name")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *name == "" {
		return fmt.Errorf("name of feed is required, type --help")
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	err := service.DeleteFeed(ctx, *name)
	if err != nil {
		return err
	}

	fmt.Printf("%s successfully deleted\n", *name)
	return port.ErrCloseZeroExit
}

func handleArticles(ctx context.Context, fs *flag.FlagSet, args []string, service port.ArticlesServiceIfc) error {
	// Articles logic...
	return port.ErrCloseZeroExit
}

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
