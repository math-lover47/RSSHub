package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	DB  *Postgres
	Agg *Aggregator
}

type Postgres struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type Aggregator struct {
	TimerInterval  time.Duration
	NumWorkers     int32
	MigrationsPath string
}

func LoadConfig() *Config {
	return &Config{
		DB: &Postgres{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "5432"),
			User:     getEnv("POSTGRES_USER", "admin"),
			Password: getEnv("POSTGRES_PASSWORD", "admin"),
			Name:     getEnv("POSTGRES_DBNAME", "rsshub"),
		},
		Agg: &Aggregator{
			TimerInterval:  parseDuration(getEnv("CLI_APP_TIMER_INTERVAL", "3m"), 3*time.Minute),
			NumWorkers:     int32(parseInt(getEnv("CLI_APP_WORKERS_COUNT", "3"), 3)),
			MigrationsPath: getEnv("MIGRATIONS_PATH", "./migrations"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseDuration(s string, defaultValue time.Duration) time.Duration {
	duration, err := time.ParseDuration(s)
	if err != nil {
		return defaultValue
	}
	return duration
}

func parseInt(s string, defaultValue int) int {
	var num int
	if _, err := fmt.Sscanf(s, "%d", &num); err != nil {
		return defaultValue
	}
	return num
}
