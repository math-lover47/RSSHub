package port

import (
	"context"
	"time"

	"RSSHub/internal/models"
)

type AggregatorServiceIfc interface {
	Run(ctx context.Context) error
	Stop() error
	SetWorkers(numWorkers int32)
	GetWorkers() int32
	SetInterval(timerInteval time.Duration)
	GetInterval() time.Duration
	LogError(err models.ErrorMessage)
}
