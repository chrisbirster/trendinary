package scanner

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/history"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/store"
)

// This characterizes the existing scanner, including its ability to publish a
// new chart using a cached batch. Neither a nil error nor a new chart time
// establishes the age of the underlying evidence.
func TestEditionBaseline(t *testing.T) {
	ctx := context.Background()
	const dsn = "file:edition_baseline?mode=memory&cache=shared"
	h, err := history.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()

	// Inspect only this fixture's in-memory history, independently of the
	// result returned by the scan and the public rows in memory.
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	assertHistory := func(count int, at time.Time) {
		t.Helper()
		var rows int
		var latest string
		if err := db.QueryRowContext(ctx,
			"SELECT COUNT(*), MAX(scan_at) FROM trend_chart_entries",
		).Scan(&rows, &latest); err != nil {
			t.Fatal(err)
		}
		if rows != count || latest != at.Format(time.RFC3339Nano) {
			t.Fatalf("got %d chart rows through %q, want %d through %v", rows, latest, count, at)
		}
	}

	memory := store.NewMemory()
	chart := func() []byte {
		t.Helper()
		b, err := json.Marshal(memory.Trends())
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	s := New(nil, nil, h, memory, Config{
		PublishedTrendLimit: 20,
		ClusterThreshold:    0.95,
		SourceUniverse:      8,
	})
	firstPoll := time.Date(2026, 9, 12, 20, 1, 0, 0, time.UTC)
	now := firstPoll
	s.now = func() time.Time { return now }
	item := model.Signal{
		ID:               "rss:edition-fixture",
		Source:           model.Source{Name: "Fixture", Domain: "fixture.example"},
		DiscoveryChannel: "rss",
		Title:            "Quasar01 Zephyr01 Nebula01 Flux01",
		PublishedAt:      firstPoll.Add(-time.Minute).Format(time.RFC3339),
	}
	source := NewScheduledSource(
		top20FixtureSource{values: []model.Signal{item}},
		SourceMetadata{ID: "fixture", Kind: "rss", Cadence: time.Hour, StartImmediately: true},
	)
	source.now = s.now
	sources := []DiscoverySource{source}

	// An all-newsdata cluster survives discovery but fails chartCandidateCluster.
	// No discovery signals at all would exercise a different, error-returning path.
	noShortlist := func() {
		t.Helper()
		only := item
		only.ID = "newsdata:edition-fixture"
		only.DiscoveryChannel = "newsdata"
		input := top20FixtureSource{values: []model.Signal{only}}
		got, err := s.RunWithSourcesV2(ctx, nil, []DiscoverySource{input})
		if err != nil || got.Signals != 1 || got.Clusters != 0 || got.Trends != 0 || len(got.Warnings) == 0 {
			t.Fatalf("expected a warning-only attempt without candidates, got %+v, %v", got, err)
		}
	}
	noShortlist()
	if len(memory.Trends()) != 0 {
		t.Fatal("cold scan without candidates manufactured a chart")
	}

	// A publishes one scanner row from the fictional poll.
	got, err := s.RunWithSourcesV2(ctx, nil, sources)
	if err != nil || got.Trends != 1 || len(memory.Trends()) != 1 {
		t.Fatalf("first publication: %+v, %v", got, err)
	}
	a := chart()
	assertHistory(1, firstPoll)

	// B succeeds without publishing. The previous row and timestamp survive.
	now = firstPoll.Add(2 * time.Minute)
	noShortlist()
	assertHistory(1, firstPoll)
	if !bytes.Equal(a, chart()) {
		t.Fatal("a zero-shortlist attempt changed the visible chart")
	}
	now = firstPoll.Add(3 * time.Minute)
	if _, err := s.RunWithSourcesV2(ctx, nil, nil); err == nil || !bytes.Equal(a, chart()) {
		t.Fatalf("empty discovery should error and retain the previous chart, got %v", err)
	}
	assertHistory(1, firstPoll)

	// C publishes again before another source poll is due.
	now = firstPoll.Add(4 * time.Minute)
	got, err = s.RunWithSourcesV2(ctx, nil, sources)
	if err != nil || got.Trends != 1 || len(memory.Trends()) != 1 {
		t.Fatalf("cached publication: %+v, %v", got, err)
	}
	assertHistory(2, now)
	if memory.Trends()[0].Chart.TotalScans != 2 {
		t.Fatal("second publication did not reach the visible chart")
	}
	status := source.SourceStatus()
	if status.Attempts != 1 || status.Successes != 1 || !status.LastSuccessAt.Equal(firstPoll) {
		t.Fatalf("cached scan advanced the source clock: %+v", status)
	}
	var published string
	if err := db.QueryRowContext(ctx, "SELECT published_at FROM signals WHERE id = ?", item.ID).Scan(&published); err != nil {
		t.Fatal(err)
	}
	if published != item.PublishedAt {
		t.Fatalf("cached evidence timestamp = %q, want %q", published, item.PublishedAt)
	}
	c := chart()
	lastPublication := now

	// D cancels at the scanner clock read after discovery, before scoring.
	now = firstPoll.Add(6 * time.Minute)
	cancelled, cancel := context.WithCancel(ctx)
	defer cancel()
	s.now = func() time.Time {
		cancel()
		return now
	}
	if _, err := s.RunWithSourcesV2(cancelled, nil, sources); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	assertHistory(2, lastPublication)
	if !bytes.Equal(c, chart()) {
		t.Fatal("cancelled attempt changed the visible chart")
	}
}
