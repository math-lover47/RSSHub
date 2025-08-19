package rss

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"time"

	"RSSHub/internal/models"
)

type Parser struct {
	client *http.Client
}

func NewParser() *Parser {
	return &Parser{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// FetchFeed get information from url and returns corresponding xml
func (p *Parser) FetchFeed(url string) (*models.RSSFeed, error) {
	resp, err := p.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch RSS feed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var feed models.RSSFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("failed to parse RSS feed: %w", err)
	}

	return &feed, nil
}

// ParseArticles get information from rssFeed and returns corresponding articles
func (p *Parser) ParseArticles(rssFeed *models.RSSFeed, feedID string) ([]*models.Article, error) {
	articles := make([]*models.Article, 0, len(rssFeed.Channel.Item))

	for _, item := range rssFeed.Channel.Item {
		pubDate, err := p.parseDate(item.PubDate)
		if err != nil {
			pubDate = time.Now()
		}

		article := &models.Article{
			Title:       item.Title,
			Link:        item.Link,
			Description: item.Description,
			PublishedAt: pubDate,
			FeedID:      feedID,
		}

		articles = append(articles, article)
	}

	return articles, nil
}

// parseDate tries to identify feed date format to get time value it represents
func (p *Parser) parseDate(dateStr string) (time.Time, error) {
	formats := []string{
		time.RFC1123,
		time.RFC1123Z,
		"Mon, 2 Jan 2006 15:04:05 MST",
		"Mon, 02 Jan 2006 15:04:05 -0700",
		"Mon, 02 Jan 2006 15:04:05 GMT",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05-07:00",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}
