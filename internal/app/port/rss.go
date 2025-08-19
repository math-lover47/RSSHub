package port

import (
	"errors"
	"time"
)

var (
	ErrRssIsNotRunning     = errors.New("background process is is not running right now")
	ErrRssIsAlreadyRunning = errors.New("background process is already running")
	ErrHelp                = errors.New("error only from help")
	ErrCloseZeroExit       = errors.New("exit zero")
)

type ReaderSocket interface {
	Run()
	Stop()
	SetWorker() <-chan int32
	SetInterval() <-chan time.Duration
}
