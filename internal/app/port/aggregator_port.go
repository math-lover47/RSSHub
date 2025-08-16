package port

import (
	"context"
	"time"
)

type AggregatorIfc interface {
	Start(ctx context.Context) error
	Stop() error
	SetInterval(d time.Duration)
	Resize(workers int) error
}
