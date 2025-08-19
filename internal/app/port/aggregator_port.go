package port

import (
	"context"
	"time"
)

type AggregatorServiceIfc interface {
	Run(ctx context.Context) error
	Stop() error
	SetWorkers(numWorkers int32)
	SetInterval(timerInteval time.Duration)
}
