package rss

import (
	"encoding/json"
	"net"

	"RSSHub/internal/models"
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

func (ws *WriterSocket) WriteSetInterval(d string) error {
	msg := models.Msg{
		Type:        "SI",
		SetInterval: d,
	}
	if err := json.NewEncoder(ws.conn).Encode(msg); err != nil {
		return err
	}
	ws.conn.Close()
	return nil
}

func (ws *WriterSocket) WriteSetWorkers(n int) error {
	msg := models.Msg{
		Type:       "SW",
		SetWorkers: n,
	}
	if err := json.NewEncoder(ws.conn).Encode(msg); err != nil {
		return err
	}
	ws.conn.Close()
	return nil
}
