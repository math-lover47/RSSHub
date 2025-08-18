package models

import "time"

type Msg struct {
	Type        string        `json:"type"` // example, sw - set-worker, si - set-interval
	SetWorkers  int32         `json:"set-workers,omitempty"`
	SetInterval time.Duration `json:"set-interval,omitempty"`
	Errors      ErrorMessage  `json:"error,omitempty"`
}

type ErrorMessage struct {
	Message   string        `json:"message"`
	Arguments []interface{} `json:"arguments,omitempty"`
}
