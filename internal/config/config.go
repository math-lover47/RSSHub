package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Cfg struct {
	cli CliAppCfg
	db  PostgresCfg
}

type CliAppCfg struct {
	TimerInterval int `json:"timer_interval"`
	WorkersCount  int `json:"workers_count"`
}

type PostgresCfg struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	UserName string `json:"username"`
	Password string `json:"password"`
	DBName   string `json:"db_name"`
}

// LoadCfg - loads cfg from a file
func LoadCfg(pathconfig string, port int) (*Cfg, error) {
	b, err := os.ReadFile(pathconfig)
	if err != nil {
		return nil, err
	}
	cfg := &Cfg{}

	if err := json.Unmarshal(b, cfg); err != nil {
		return nil, fmt.Errorf("[Config] Cannot unmarshal file: %v", err)
	}

	// The port numbers in the range from 0 to 1023 are the well-known ports or system ports
	if port <= 1023 || port >= 65535 {
		return nil, fmt.Errorf("[Config] Invalid port, port must be in [1, 65534]")
	}

	return cfg, nil
}
