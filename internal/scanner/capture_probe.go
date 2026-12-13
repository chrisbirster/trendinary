package scanner

import (
	"context"
	"encoding/json"
	"math/bits"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/history"
	"github.com/chrisbirster/trendinary/internal/model"
)

type v2ScoredCandidate struct {
	trend    model.Trend
	snapshot history.Snapshot
	entity   history.Entity
	current  engine.Cluster
	evidence engine.Cluster
}

// Single-use, synchronous test seam. No operational constructor, callback,
// configuration, destination or background work. Read results after return.
type captureProbe struct {
	used       atomic.Bool
	generation string
	cutoff     time.Time
	deadline   time.Time
	byteLimit  int
	windows    map[string]fixtureWindow
	reason     string
	packet     string
}

// Only synthetic tests can attest both windows. None of the existing
// participation summaries establishes coverage of both intervals.
type fixtureWindow struct {
	owner    *captureProbe
	signalID string
	topic    string
	data     captureWindow
}

type captureWindow struct {
	Generation string `json:"generation"`
	Cutoff     int64  `json:"cutoff"`
	Complete   bool   `json:"complete"`
	Start      int64  `json:"start"`
	Split      int64  `json:"split"`
	Prior      int    `json:"prior"`
	Recent     int    `json:"recent"`
	Platforms  int    `json:"platforms"`
	Newest     *int64 `json:"newest"`
}

type captureRow struct {
	Generation string        `json:"generation"`
	Cutoff     int64         `json:"cutoff"`
	ID         string        `json:"id"`
	Score      int           `json:"score"`
	Peep       int           `json:"peep"`
	Status     string        `json:"status"`
	Outcome    string        `json:"outcome"`
	Topic      *string       `json:"topic"`
	Evidence   captureWindow `json:"evidence"`
}

type captureBatch struct {
	Generation string       `json:"generation"`
	Cutoff     int64        `json:"cutoff"`
	Complete   bool         `json:"complete"`
	Successful bool         `json:"successful"`
	Scored     int          `json:"scored"`
	Published  []string     `json:"published"`
	Rows       []captureRow `json:"rows"`
}

func captureToken(s, alphabet string) bool {
	if len(s) == 0 || len(s) > 48 {
		return false
	}
	for _, c := range s {
		if !strings.ContainsRune(alphabet, c) {
			return false
		}
	}
	return true
}

func (e captureWindow) valid(generation string, cutoff int64) bool {
	if !e.Complete || e.Generation != generation || e.Cutoff != cutoff ||
		e.Start != cutoff-1200 || e.Split != cutoff-600 ||
		e.Prior < 0 || e.Prior > 250 || e.Recent < 0 || e.Recent > 250 {
		return false
	}
	if e.Recent == 0 {
		return e.Platforms == 0 && e.Newest == nil
	}
	return e.Platforms > 0 && e.Platforms <= 250 && e.Newest != nil &&
		*e.Newest > e.Split && *e.Newest <= cutoff
}

func (p *captureProbe) finish(ctx context.Context, now time.Time, scored []v2ScoredCandidate,
	chart []model.Trend, failures uint32, warnings, shortlisted, limit int) {
	p.packet = ""
	defer func() {
		if recover() != nil {
			p.packet, p.reason = "", "adapter-failure"
		}
	}()
	until := time.Now().Add(25 * time.Millisecond)
	if p.deadline.Before(until) {
		until = p.deadline
	}
	expired := func() bool { return ctx.Err() != nil || !time.Now().Before(until) }
	p.reason = "deadline"
	if expired() {
		return
	}
	p.reason = "partial"
	if limit != 20 || len(chart) == 0 || len(chart) > limit || len(scored) != shortlisted ||
		len(scored) > 25 || failures>>len(scored) != 0 || warnings != bits.OnesCount32(failures) {
		return
	}
	p.reason = "generation"
	cutoff := now.Unix()
	if !p.cutoff.Equal(now) || cutoff < 1200 || cutoff > 4102444800 ||
		!captureToken(p.generation, "abcdefghijklmnopqrstuvwxyz0123456789-") {
		return
	}
	p.reason = "windows-unavailable"
	if len(p.windows) != len(scored) {
		return
	}
	b := captureBatch{Generation: p.generation, Cutoff: cutoff, Complete: true,
		Successful: true, Scored: len(scored)}
	seen := make(map[string]bool, len(scored))
	for i := range scored {
		if expired() {
			p.reason = "deadline"
			return
		}
		c := &scored[i]
		t := &c.trend
		p.reason = "invalid-roster"
		if !c.snapshot.ObservedAt.Equal(now) || c.snapshot.TrendKey != t.ID || c.entity.ID != t.ID ||
			len(t.ID) != 19 || !strings.HasPrefix(t.ID, "tr_") ||
			!captureToken(t.ID[3:], "0123456789abcdef") || seen[t.ID] ||
			t.Score < 0 || t.Score > 100 || t.Quality.PeepScore < 0 || t.Quality.PeepScore > 100 ||
			(i > 0 && t.Score > scored[i-1].trend.Score) {
			return
		}
		switch t.Status {
		case "BREAKING", "PEAKING", "COOLING", "RESURFACING", "RISING", "EMERGING":
		default:
			return
		}
		seen[t.ID] = true
		w, ok := p.windows[t.ID]
		p.reason = "windows-unavailable"
		if !ok || w.owner != p || !w.data.valid(p.generation, cutoff) ||
			len(c.current.Signals) != 1 || len(w.signalID) > 64 ||
			!strings.HasPrefix(w.signalID, "rss:fixture-") || c.current.Signals[0].ID != w.signalID {
			return
		}
		row := captureRow{Generation: p.generation, Cutoff: cutoff, ID: t.ID,
			Score: t.Score, Peep: t.Quality.PeepScore, Status: t.Status, Evidence: w.data}
		switch w.topic {
		case "paper", "lights", "rhythm":
			row.Topic = &w.topic
		}
		p.reason = "finalization"
		rank := len(b.Published)
		switch {
		case failures&(1<<i) != 0:
			if rank == limit {
				return
			}
			row.Outcome = "snapshot-failure"
		case rank == limit:
			row.Outcome = "reserve"
		default:
			if rank >= len(chart) {
				return
			}
			winner := &chart[rank]
			if winner.Rank != rank+1 || winner.ID != t.ID || winner.Score != t.Score ||
				winner.Status != t.Status || winner.Quality.PeepScore != t.Quality.PeepScore {
				return
			}
			row.Outcome = "published"
			b.Published = append(b.Published, t.ID)
		}
		b.Rows = append(b.Rows, row)
	}
	if len(b.Published) != len(chart) {
		return
	}
	data, err := json.Marshal(b)
	if err != nil || len(data) > 12*1024 || len(data) > p.byteLimit {
		p.reason = "packet-budget"
		return
	}
	if expired() {
		p.reason = "deadline"
		return
	}
	p.packet, p.reason = string(data), ""
}
