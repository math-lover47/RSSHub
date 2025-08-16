package rss

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"net"
	"sync"

	"RSSHub/internal/app/port"
	"RSSHub/internal/models"
)

const (
	SW = "SW"
	SI = "SI"
)

type ReaderSocket struct {
	socket net.Listener

	SW chan int
	SI chan string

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
		SW:     make(chan int),
		SI:     make(chan string),
	}, nil
}

func (rs *ReaderSocket) Run() {
	defer rs.wg.Done()
	defer rs.socket.Close()
	slog.Info("fae")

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
	slog.Info("started handle")
	msg := models.Msg{}
	if err := json.NewDecoder(conn).Decode(&msg); err != nil {
		slog.Warn("cannot read from json", "error", err)
		conn.Write([]byte(err.Error()))
		return
	}

	switch msg.Type {
	case SW:
		if msg.SetWorkers <= 0 {
			conn.Write([]byte("didnt understand"))
			return
		}
		rs.SW <- msg.SetWorkers
	case SI:
		rs.SI <- msg.SetInterval
	default:
		slog.Warn("cannot understand type of message", "type", msg.Type)
		conn.Write([]byte("didnt understand"))
		return
	}
	conn.Write([]byte("ok"))
}

func (rs *ReaderSocket) SetWorker() <-chan int {
	return rs.SW
}

func (rs *ReaderSocket) SetInterval() <-chan string {
	return rs.SI
}
