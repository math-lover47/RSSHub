package rss

import (
	"RSSHub/internal/models"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"time"
)

type WriterSocket struct {
	conn net.Conn
	log  *slog.Logger
}

func NewWriterSocket(url string, log *slog.Logger) (*WriterSocket, error) {
	conn, err := net.Dial("unix", url)
	if err != nil {
		return nil, err
	}
	return &WriterSocket{
		conn: conn,
		log:  log.With("adapter", "rss-writer"),
	}, nil
}

func (ws *WriterSocket) WriteSetInterval(timerInterval time.Duration) error {
	log := ws.log.With("op", "WriteSetInterval")

	msg := models.Msg{
		Type:        "SI",
		SetInterval: timerInterval,
	}
	if err := json.NewEncoder(ws.conn).Encode(msg); err != nil {
		// Dev message
		log.Warn("error with rss-writer", "error", err)
		// User message
		return err
	}
	return nil
}

func (ws *WriterSocket) WriteSetWorkers(numWorkers int32) error {
	log := ws.log.With("op", "WriteSetWorkers")

	msg := models.Msg{
		Type:       "SW",
		SetWorkers: numWorkers,
	}
	if err := json.NewEncoder(ws.conn).Encode(msg); err != nil {
		// Dev message
		log.Warn("error with rss-writer", "error", err)
		// User message
		return err
	}
	return nil
}

func (ws *WriterSocket) WriteError(message string, args ...interface{}) error {
	log := ws.log.With("op", "WriteError")

	if len(args)%2 != 0 {
		return errors.New("incorrect arguments")
	}
	msg := models.Msg{
		Type: "SERR",
		Errors: models.ErrorMessage{
			Message:   message,
			Arguments: args,
		},
	}
	if err := json.NewEncoder(ws.conn).Encode(msg); err != nil {
		// Dev message
		log.Warn("error with rss-error", "error", err)
		// User message
		return err
	}
	// ws.conn.Close()
	return nil
}
