package main

import (
	"RSSHub/internal/adapter/cli"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, close := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer close()

	go func() {
		if err := cli.Execute(ctx); err != nil {
			log.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	log.Println("shutdown complete")
}
