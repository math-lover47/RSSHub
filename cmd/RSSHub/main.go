package main

import (
	"RSSHub/internal/adapter/cli"
	"RSSHub/internal/app/port"
	"context"
	"errors"
	"log"
	"os/signal"
	"syscall"
)

func main() {
	ctx, close := signal.NotifyContext(context.Background(), syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	defer close()
	if err := cli.Execute(ctx); err != nil {
		if errors.Is(err, port.ErrCloseZeroExit) {
			close()
		} else {
			log.Fatalf("Error: %v\n", err)
		}
	}

	<-ctx.Done()
	log.Println("shutdown complete")

}
