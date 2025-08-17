package port

import (
	"context"
)

type AggregatorIfc interface {
	Start(ctx context.Context) error
	Stop() error
	SetWorker(numWorkers int)
	Resize(numWorkers int) error
	SetInterval(durationStr string)
}
