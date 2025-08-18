package main

import (
	"RSSHub/internal/adapter/cli"
	"RSSHub/internal/app/port"
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, close := signal.NotifyContext(context.Background(), syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	defer close()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	
	if err := cli.Execute(ctx, logger); err != nil {
		if errors.Is(err, port.ErrHelp) {
			os.Exit(1)
		} else if !errors.Is(err, port.ErrCloseZeroExit) {
			log.Fatalf("Error: %v\n", err)
		} else {
			close()
		}
	}
	<-ctx.Done()
	fmt.Println("Graceful shutdown: aggregator stopped")
}
