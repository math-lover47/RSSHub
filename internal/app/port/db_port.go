package port

import (
	"github.com/jackc/pgx/v4"
)

type DBIfc interface {
	Begin() (*pgx.Tx, error)
	Close() error
}
