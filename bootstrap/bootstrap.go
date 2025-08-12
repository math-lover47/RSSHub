package bootstrap

import (
	"context"
	"fmt"
	"sync"
)

// Deps holds initialized dependencies wired for the application.
type Deps struct {
	DB port.DB

	wg sync.WaitGroup
}

// Close attempts a graceful shutdown of all dependencies.
func (d *Deps) Close(ctx context.Context) error {
	if d.DB != nil {
		d.DB.Stop()
	}

	d.wg.Wait()
	return nil
}

func Build(ctx context.Context, cfg *config.Cfg) (*Deps, error) {
	var err error
	d := &Deps{}

	db, err := db.NewPostgresDB(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("[Postgres] Failed to connect postgres: %w", err)
	}
	d.DB = store
}
