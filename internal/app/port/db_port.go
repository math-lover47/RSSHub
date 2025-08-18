package port

import (
	"RSSHub/internal/adapter/postgres"
	"RSSHub/internal/config"
	"context"
)

type DBIfc interface {
	Start(ctx context.Context, dbCfg *config.Postgres) (*postgres.DB, error)
	Stop() error
	IsAlive() (bool, error)
}
