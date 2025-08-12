package rsshub

import (
	"context"
	"log"
	"os/signal"
	"syscall"
)

func main() {
	ctx, close := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer close()

	deps, err := bootstrap.Build(ctx)
	if err != nil {
		log.Fatalf("failed to bootstrap dependencies: %v", err)
	}
	cfg := config.LoadCfg(configPath, port)
}
