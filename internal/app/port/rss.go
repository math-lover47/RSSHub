package port

import (
	"RSSHub/internal/models"
	"errors"
	"time"
)

var (
	ErrRssIsAlreadyRunning = errors.New("fetch is already running")
	ErrHelp                = errors.New("error only from help")
	ErrCloseZeroExit       = errors.New("exit zero")
)

type ReaderSocket interface {
	Run()
	SetWorker() <-chan int32
	SetInterval() <-chan time.Duration
	Errors() <-chan models.ErrorMessage
}
