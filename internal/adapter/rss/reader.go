package rss

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"net"
	"sync"
	"time"

	"RSSHub/internal/app/port"
	"RSSHub/internal/models"
)

const (
	SW   = "SW"
	SI   = "SI"
	SERR = "SERR"
)

type ReaderSocket struct {
	socket net.Listener

	SW   chan int32
	SI   chan time.Duration
	SERR chan models.ErrorMessage

	wg  *sync.WaitGroup
	ctx context.Context
}

func NewReaderSocket(ctx context.Context, wg *sync.WaitGroup, url string) (*ReaderSocket, error) {
	socket, err := net.Listen("unix", url)
	if err != nil {
		return nil, port.ErrRssIsAlreadyRunning
	}
	return &ReaderSocket{
		wg:     wg,
		ctx:    ctx,
		socket: socket,
		SW:     make(chan int32),
		SI:     make(chan time.Duration),
		SERR:   make(chan models.ErrorMessage),
	}, nil
}

func (rs *ReaderSocket) Run() {
	defer rs.wg.Done()
	defer rs.socket.Close()

	for {
		conn, err := rs.socket.Accept()
		if err != nil {
			select {
			case <-rs.ctx.Done():
				log.Println("stopped accepting new connections")
				return
			default:
				log.Printf("accept error: %v", err)
				continue
			}
		}

		rs.wg.Add(1)
		go rs.Handle(rs.wg, conn)
	}
}

func (rs *ReaderSocket) Handle(wg *sync.WaitGroup, conn net.Conn) {
	defer wg.Done()
	defer conn.Close()

	msg := models.Msg{}
	if err := json.NewDecoder(conn).Decode(&msg); err != nil {
		conn.Close() // Close the connection after error
		// if err == io.EOF {
		// 	return
		// }
		slog.Warn("cannot read from json", "error", err)
		return
	}

	switch msg.Type {
	case SW:
		rs.SW <- msg.SetWorkers
	case SI:
		rs.SI <- msg.SetInterval
	case SERR:
		rs.SERR <- msg.Errors
	default:
		slog.Warn("cannot understand type of message", "type", msg.Type)
		return
	}
}

func (rs *ReaderSocket) SetWorker() <-chan int32 {
	return rs.SW
}

func (rs *ReaderSocket) SetInterval() <-chan time.Duration {
	return rs.SI
}

func (rs *ReaderSocket) Errors() <-chan models.ErrorMessage {
	return rs.SERR
}
