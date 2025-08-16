package models

type Msg struct {
	Type        string `json:"type"` // example, sw - set-worker, si - set-interval
	SetWorkers  int    `json:"set-workers,omitempty"`
	SetInterval string `json:"set-interval,omitempty"`
}
