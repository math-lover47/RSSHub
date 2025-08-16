package port

import "errors"

var ErrRssIsAlreadyRunning = errors.New("fetch is already running")
var ErrCloseZeroExit = errors.New("exit zero")

type ReaderSocket interface {
	Run()
	SetWorker() <-chan int
	SetInterval() <-chan string
}
