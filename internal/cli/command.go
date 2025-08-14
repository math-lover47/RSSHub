package cli

import (
	"RSSHub/internal/adapter/postgres"
	"RSSHub/internal/config"
	"RSSHub/internal/service/aggregator"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
)

var aggregatorInstance aggregator.Aggregator

// Global flag set for the common flags
var commonFlags = struct {
	cfgFile    string
	configFlag *string
}{}

func Execute(ctx context.Context) error {
	// Centralized command parsing
	if len(os.Args) < 2 {
		printHelp()
		return nil
	}

	command := strings.ToLower(os.Args[1])

	// Command-specific flag sets
	commandFlags := map[string]*flag.FlagSet{
		"fetch":        flag.NewFlagSet("fetch", flag.ExitOnError),
		"add":          flag.NewFlagSet("add", flag.ExitOnError),
		"set-interval": flag.NewFlagSet("set-interval", flag.ExitOnError),
		"set-workers":  flag.NewFlagSet("set-workers", flag.ExitOnError),
		"list":         flag.NewFlagSet("list", flag.ExitOnError),
		"delete":       flag.NewFlagSet("delete", flag.ExitOnError),
		"articles":     flag.NewFlagSet("articles", flag.ExitOnError),
	}

	if command == "--help" || command == "-h" || command == "help" {
		printHelp()
		return nil
	}

	cfg := config.LoadConfig()

	// Establish database connection
	db, err := postgres.NewDB(ctx, cfg.DB)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Run database migrations
	if err := db.RunMigrations(cfg.MigrationsPath); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// Repositories and services
	feedRepo := postgres.NewFeedsRepo(db)
	articleRepo := postgres.NewArticlesRepo(db)
	feedService := aggregator.NewFeedService(feedRepo)
	articleService := aggregator.NewArticleService(articleRepo)

	// Switch on the command and invoke the corresponding handler
	switch command {
	case "fetch":
		return handleFetch(aggregatorInstance)
	case "add":
		return handleAdd(commandFlags["add"], feedService)
	case "set-interval":
		return handleSetInterval(commandFlags["set-interval"], aggregatorInstance)
	case "set-workers":
		return handleSetWorkers(commandFlags["set-workers"], aggregatorInstance)
	case "list":
		return handleList(commandFlags["list"], feedService)
	case "delete":
		return handleDelete(commandFlags["delete"], feedService)
	case "articles":
		return handleArticles(commandFlags["articles"], articleService)
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}

func handleFetch(aggregator aggregator.Aggregator) error {
	// Fetch logic...
	return nil
}

func handleAdd(flagSet *flag.FlagSet, service *aggregator.FeedService) error {
	// Add feed logic...
	return nil
}

func handleSetInterval(flagSet *flag.FlagSet, aggregator aggregator.Aggregator) error {
	// Set interval logic...
	return nil
}

func handleSetWorkers(flagSet *flag.FlagSet, aggregator aggregator.Aggregator) error {
	// Set workers logic...
	return nil
}

func handleList(flagSet *flag.FlagSet, service *aggregator.FeedService) error {
	// List feeds logic...
	return nil
}

func handleDelete(flagSet *flag.FlagSet, service *aggregator.FeedService) error {
	// Delete feed logic...
	return nil
}

func handleArticles(flagSet *flag.FlagSet, service *aggregator.ArticleService) error {
	// Articles logic...
	return nil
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
