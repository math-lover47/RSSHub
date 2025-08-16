package rss

import (
	"RSSHub/internal/models"
	"encoding/json"
	"net"
)

type WriterSocket struct {
	conn net.Conn
}

func NewWriterSocket(url string) (*WriterSocket, error) {
	conn, err := net.Dial("unix", url)
	if err != nil {
		return nil, err
	}
	return &WriterSocket{
		conn: conn,
	}, nil
}

func (ws *WriterSocket) WriteSetWorker(n int) error {
	msg := models.Msg{
		Type:       "SW",
		SetWorkers: n,
	}
	if err := json.NewEncoder(ws.conn).Encode(msg); err != nil {
		return err
	}
	return nil
}
