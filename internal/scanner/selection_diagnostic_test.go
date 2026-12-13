package scanner

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/history"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/store"
)

// Do not parallelize. Only this test temporarily redirects the default logger.
// No second selector, production hook, external client or additional scoring.
func TestSelectionDiagnosticParity(t *testing.T) {
	var events bytes.Buffer
	off := runSelectionFixture(t, slog.New(slog.DiscardHandler))
	on := runSelectionFixture(t, slog.New(slog.NewJSONHandler(&events, nil)))
	if !bytes.Equal(off, on) {
		t.Fatal("full chart or scanner result changed with observation enabled")
	}
	if os.Getenv("RUN_SCANNER_FIXTURE") != "1" {
		return
	}

	// Only pass the fixture's stage fields to the parent test process.
	// Discard timings, warning text, identifiers and arbitrary attributes.
	for _, line := range bytes.Split(bytes.TrimSpace(events.Bytes()), []byte("\n")) {
		var record map[string]any
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatal(err)
		}
		switch record["msg"] {
		case "scanner stage started", "scanner stage finished", "scanner pipeline returned":
		default:
			continue
		}
		safe := make(map[string]any)
		for _, key := range []string{"msg", "stage", "clusters", "eligible_candidates", "shortlist", "success", "candidates", "trends", "context_error"} {
			if v, ok := record[key]; ok {
				safe[key] = v
			}
		}
		data, err := json.Marshal(safe)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("fixture-stage %s\n", data)
	}
}

func runSelectionFixture(t *testing.T, logger *slog.Logger) []byte {
	return runProbeFixture(t, logger, 30, nil, "")
}

func runProbeFixture(t *testing.T, logger *slog.Logger, count int, probe *captureProbe, failID string) []byte {
	t.Helper()
	ctx := context.Background()
	const dsn = "file:selection_diagnostic?mode=memory&cache=shared"
	h, err := history.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	// Initialize the existing entity schema in memory. Preseed deterministic
	// identities so the comparison includes IDs and every nested reference.
	if _, err := h.EntityByID(ctx, "absent"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unexpected fixture initialization result: %v", err)
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 9, 12, 20, 1, 0, 0, time.UTC)
	at := now.Add(-time.Minute).Format(time.RFC3339)
	values := make([]model.Signal, 0, count)
	for i := 1; i <= count; i++ {
		name := fmt.Sprintf("Quasar%02d Zephyr%02d Nebula%02d Flux%02d", i, i, i, i)
		id := fmt.Sprintf("tr_%016x", i)
		alias := strings.ToLower(name)
		slug := strings.ReplaceAll(alias, " ", "-")
		if _, err := db.ExecContext(ctx, "INSERT INTO trend_entities (id, slug, canonical_name, first_seen, last_seen) VALUES (?, ?, ?, ?, ?)", id, slug, name, at, at); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, "INSERT INTO trend_entity_aliases (entity_id, alias_key, display_alias) VALUES (?, ?, ?)", id, alias, name); err != nil {
			t.Fatal(err)
		}
		values = append(values, model.Signal{
			ID:               fmt.Sprintf("rss:fixture-%02d", i),
			Source:           model.Source{Name: fmt.Sprintf("Publisher %02d", i), Domain: fmt.Sprintf("publisher-%02d.example", i)},
			DiscoveryChannel: "rss",
			Title:            name,
			PublishedAt:      at,
		})
	}

	if failID != "" {
		// Both connections share only this synthetic in-memory database.
		if len(failID) != 19 || !strings.HasPrefix(failID, "tr_") ||
			!captureToken(failID[3:], "0123456789abcdef") {
			t.Fatal("bad fixture ID")
		}
		if _, err := db.ExecContext(ctx, `CREATE TRIGGER fixture_failure BEFORE INSERT ON trend_snapshots
			WHEN NEW.trend_key = '`+failID+`' BEGIN SELECT RAISE(ABORT, 'fixture failure'); END`); err != nil {
			t.Fatal(err)
		}
	}
	memory := store.NewMemory()
	s := New(nil, nil, h, memory, Config{PublishedTrendLimit: 20, ClusterThreshold: 0.95, SourceUniverse: 8})
	s.now = func() time.Time { return now }
	previous := slog.Default()
	defer slog.SetDefault(previous)
	slog.SetDefault(logger)
	sources := []DiscoverySource{top20FixtureSource{values: values}}
	var result Result
	if probe == nil {
		result, err = s.RunWithSourcesV2(ctx, nil, sources)
	} else {
		result, err = s.runWithSourcesV2(ctx, nil, sources, probe)
	}
	if err != nil {
		t.Fatal(err)
	}
	chart := memory.Trends()
	if result.Clusters != 25 || result.Trends != 20 || len(chart) != 20 {
		t.Fatalf("unexpected fixture result: %+v, chart length %d", result, len(chart))
	}
	for i, trend := range chart {
		if trend.Rank != i+1 {
			t.Fatalf("unexpected rank at position %d", i+1)
		}
	}
	data, err := json.Marshal([]any{result, chart})
	if err != nil {
		t.Fatal(err)
	}
	return data
}
