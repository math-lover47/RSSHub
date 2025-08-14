package models

import "time"

type Feed struct {
	ID            string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Name          string
	URL           string
	LastFetchedAt *time.Time
}
