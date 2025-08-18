package main

import (
	"RSSHub/internal/adapter/cli"
	"RSSHub/internal/app/port"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, close := signal.NotifyContext(context.Background(), syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	defer close()
	if err := cli.Execute(ctx); err != nil {
		if errors.Is(err, port.ErrHelp) {
			os.Exit(1)
		} else if !errors.Is(err, port.ErrCloseZeroExit) {
			log.Fatalf("Error: %v\n", err)
		} else {
			close()
			// <-ctx.Done()
			os.Exit(0)
		}
	}
	<-ctx.Done()
	fmt.Println("Graceful shutdown: aggregator stopped")
}
