package port

import (
	"context"

	"RSSHub/internal/adapter/postgres"
	"RSSHub/internal/config"
)

type DBIfc interface {
	Start(ctx context.Context, dbCfg *config.Postgres) (*postgres.DB, error)
	Stop() error
	IsAlive() (bool, error)
}
