package models

import "time"

type Article struct {
	ID          string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Title       string
	Link        string
	PublishedAt time.Time
	Description string
	FeedID      string
}
