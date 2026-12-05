package hackernews

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/chrisbirster/trendinary/internal/ingest/httpbudget"
)

const (
	defaultBaseURL = "https://hacker-news.firebaseio.com/v0"
	maxTopDuration = 12 * time.Second
)

type Item struct {
	ID          int    `json:"id"`
	By          string `json:"by,omitempty"`
	Score       int    `json:"score,omitempty"`
	Time        int64  `json:"time,omitempty"`
	Title       string `json:"title,omitempty"`
	Type        string `json:"type,omitempty"`
	URL         string `json:"url,omitempty"`
	Descendants int    `json:"descendants,omitempty"`
}

// Stats describes actual adapter activity, not scanner completion.
// An attempt is counted when Top starts, and a success only when Top
// completes without an error.
type Stats struct {
	LastAttemptAt   time.Time
	LastSuccessAt   time.Time
	LastError       string
	Attempts        int64
	Successes       int64
	Failures        int
	ItemsProduced   int64
	HTTPRequests    int64
	LastDuration    time.Duration
	AverageDuration time.Duration
}

type Client struct {
	http    *http.Client
	baseURL string

	mu            sync.Mutex
	stats         Stats
	totalDuration time.Duration
	completed     int64
}

func NewClient(client *http.Client) *Client {
	return NewClientWithBaseURL(
		client,
		defaultBaseURL,
	)
}

func NewClientWithBaseURL(
	client *http.Client,
	baseURL string,
) *Client {
	if client == nil {
		client = httpbudget.NewClient(
			8 * time.Second,
		)
	}

	return &Client{
		http:    client,
		baseURL: baseURL,
	}
}

func (c *Client) Stats() Stats {
	if c == nil {
		return Stats{}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	return c.stats
}

func (c *Client) recordAttempt(
	started time.Time,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.stats.Attempts++
	c.stats.LastAttemptAt = started.UTC()
}

func (c *Client) recordCompletion(
	started time.Time,
	items int,
	err error,
) {
	duration := time.Since(started)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.completed++
	c.totalDuration += duration

	c.stats.LastDuration = duration

	c.stats.AverageDuration = time.Duration(
		int64(c.totalDuration) / c.completed,
	)

	c.stats.ItemsProduced += int64(items)

	if err != nil {
		c.stats.Failures++
		c.stats.LastError = err.Error()
		return
	}

	c.stats.Successes++
	c.stats.LastSuccessAt = time.Now().UTC()
	c.stats.LastError = ""
	c.stats.Failures = 0
}

func (c *Client) Top(
	ctx context.Context,
	limit int,
) (items []Item, err error) {
	started := time.Now()

	c.recordAttempt(started)

	defer func() {
		c.recordCompletion(
			started,
			len(items),
			err,
		)
	}()

	ctx, cancel := context.WithTimeout(
		ctx,
		maxTopDuration,
	)
	defer cancel()

	if limit <= 0 {
		limit = 20
	}

	if limit > 50 {
		limit = 50
	}

	var ids []int

	if err = c.get(
		ctx,
		c.baseURL+"/topstories.json",
		&ids,
	); err != nil {
		return nil, fmt.Errorf(
			"top stories: %w",
			err,
		)
	}

	if len(ids) < limit {
		limit = len(ids)
	}

	items = make([]Item, 0, limit)

	for _, id := range ids[:limit] {
		if err = ctx.Err(); err != nil {
			return items, fmt.Errorf(
				"top stories deadline: %w",
				err,
			)
		}

		var item Item

		if err = c.get(
			ctx,
			fmt.Sprintf(
				"%s/item/%d.json",
				c.baseURL,
				id,
			),
			&item,
		); err != nil {
			// Preserve the real items already retrieved, while retaining
			// the error so telemetry does not report a complete success.
			return items, fmt.Errorf(
				"item %d: %w",
				id,
				err,
			)
		}

		items = append(items, item)
	}

	return items, nil
}

func (c *Client) get(
	ctx context.Context,
	url string,
	target any,
) error {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)

	if err != nil {
		return err
	}

	req.Header.Set(
		"Accept",
		"application/json",
	)

	req.Header.Set(
		"User-Agent",
		"trendinary/0.6.8 (+https://trendinary.com)",
	)

	c.mu.Lock()
	c.stats.HTTPRequests++
	c.mu.Unlock()

	res, err := c.http.Do(req)

	if err != nil {
		return err
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"unexpected status %d",
			res.StatusCode,
		)
	}

	return httpbudget.DecodeJSON(
		res.Body,
		target,
	)
}
