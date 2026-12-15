package scanner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/history"
	"github.com/chrisbirster/trendinary/internal/ingest/bluesky"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/recent"
	"github.com/chrisbirster/trendinary/internal/store"
)

// Existing stage events are emitted by the scanner goroutine. Keep only
// aggregate timings, boundary counts and the bounded stream input size.
type editionBudgetLog struct {
	slog.Handler
	times   map[string][]time.Duration
	history int
	stream  int
}

func (*editionBudgetLog) Enabled(context.Context, slog.Level) bool { return true }

func (l *editionBudgetLog) Handle(_ context.Context, record slog.Record) error {
	if record.Message != "scanner stage finished" {
		return nil
	}
	var stage string
	var elapsed time.Duration
	var signals int
	record.Attrs(func(a slog.Attr) bool {
		switch a.Key {
		case "stage":
			stage = a.Value.String()
		case "duration":
			elapsed = a.Value.Duration()
		case "signals":
			signals = int(a.Value.Int64())
		}
		return true
	})
	l.times[stage] = append(l.times[stage], elapsed)
	switch stage {
	case "recent-stream-window":
		l.stream = signals
	case "calibration", "identity-resolution", "rolling-evidence", "signal-persistence",
		"membership-persistence", "snapshot-persistence", "chart-persistence":
		// Each completed stage above brackets one direct history.Store
		// operation in v2.go. Nested calls and SQL statements are excluded.
		l.history++
	}
	return nil
}

type editionSlowSource struct{ timedOut atomic.Bool }

func (*editionSlowSource) Name() string                    { return "fixture-delay" }
func (*editionSlowSource) DiscoveryTimeout() time.Duration { return 30 * time.Millisecond }
func (s *editionSlowSource) Discover(ctx context.Context) ([]model.Signal, error) {
	<-ctx.Done()
	s.timedOut.Store(errors.Is(ctx.Err(), context.DeadlineExceeded))
	return nil, ctx.Err()
}

type editionEnrichment struct {
	entered chan struct{}
	release chan struct{}
}

func (e *editionEnrichment) Search(ctx context.Context, _ string, _ int) (bluesky.SearchResponse, error) {
	select {
	case e.entered <- struct{}{}:
	case <-ctx.Done():
		return bluesky.SearchResponse{}, ctx.Err()
	}
	select {
	case <-e.release:
		return bluesky.SearchResponse{}, errors.New("fictional optional outage")
	case <-ctx.Done():
		return bluesky.SearchResponse{}, ctx.Err()
	}
}

func editionBudgetLimits(t *testing.T) {
	t.Helper()
	read := func(key string) string {
		b, err := os.ReadFile("/sys/fs/cgroup/" + key)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(b))
	}
	var quota, period int64
	cpu := read("cpu.max")
	if _, err := fmt.Sscan(cpu, &quota, &period); err != nil || quota != period || quota <= 0 {
		t.Fatalf("expected one CPU, got %q", cpu)
	}
	if read("memory.max") != "268435456" || read("memory.swap.max") != "0" ||
		runtime.GOMAXPROCS(0) != 1 || debug.SetMemoryLimit(-1) != 192<<20 {
		t.Fatal("require 256 MiB, no swap, GOMAXPROCS=1, GOMEMLIMIT=192MiB")
	}
}

func editionRSS(t *testing.T) (int, int) {
	t.Helper()
	raw, err := os.ReadFile("/proc/self/status")
	if err != nil {
		t.Fatal(err)
	}
	var rss, peak int
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			fmt.Sscanf(line, "VmRSS: %d kB", &rss)
		}
		if strings.HasPrefix(line, "VmHWM:") {
			fmt.Sscanf(line, "VmHWM: %d kB", &peak)
		}
	}
	if rss <= 0 || peak <= 0 {
		t.Fatal("missing resident memory counters")
	}
	return rss, peak
}

func editionP95(values []time.Duration) time.Duration {
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	return values[(95*len(values)-1)/100]
}

// TestEditionBudget runs exclusively in the opt-in, networkless test container.
// Never run in parallel with another test that redirects the default logger.
func TestEditionBudget(t *testing.T) {
	if os.Getenv("RUN_EDITION_BUDGET") != "1" {
		t.Skip("requires scripts/edition-budget.sh")
	}
	editionBudgetLimits(t)
	h, err := history.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if h.DB().Stats().MaxOpenConnections != 1 {
		t.Fatal("the stall fixture needs the single-connection pool")
	}
	memory := store.NewMemory()
	s := New(nil, nil, h, memory, Config{
		PublishedTrendLimit: 20,
		ClusterThreshold:    0.95,
		SourceUniverse:      8,
		EnrichClusters:      1,
	})
	now := time.Date(2026, 9, 12, 20, 1, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	log := &editionBudgetLog{Handler: slog.DiscardHandler, times: make(map[string][]time.Duration)}
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(log))

	const deadline = 15 * time.Second
	const wait = 2 * time.Minute
	workers := runtime.NumGoroutine()
	var durations []time.Duration
	var heapSample, warmHeap uint64
	var peakRSS int
	var active atomic.Int32
	for scan := 1; scan <= 30; scan++ {
		values := make([]model.Signal, 0, 30)
		for i := 1; i <= 30; i++ {
			values = append(values, model.Signal{
				ID:               fmt.Sprintf("rss:budget-%02d", i),
				Source:           model.Source{Name: "Fixture", Domain: fmt.Sprintf("fixture-%02d.example", i)},
				DiscoveryChannel: "rss",
				Title:            fmt.Sprintf("Quasar%02d Zephyr%02d Nebula%02d Flux%02d", i, i, i, i),
				PublishedAt:      now.Add(-time.Minute).Format(time.RFC3339),
			})
		}
		sources := []DiscoverySource{top20FixtureSource{values: values}}
		s.bluesky = nil
		slow := &editionSlowSource{}
		optional := &editionEnrichment{entered: make(chan struct{}), release: make(chan struct{})}
		var live *recent.Store
		probe := "ordinary"
		waits := h.DB().Stats().WaitCount
		var unlock func() error
		switch scan {
		case 6:
			probe = "source-timeout"
			sources = append(sources, slow)
		case 12:
			probe = "database-stall"
			conn, err := h.DB().Conn(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			unlock = conn.Close
		case 18:
			probe = "oversized-stream"
			live = recent.New(maxStreamingDiscoverySignals+1, time.Hour)
			overflow := make([]model.Signal, 2*maxStreamingDiscoverySignals)
			for i := range overflow {
				overflow[i] = model.Signal{
					ID:               fmt.Sprintf("newsdata:overflow-%04d", i),
					DiscoveryChannel: "newsdata",
					Source:           model.Source{Name: "Overflow", Domain: "overflow.example"},
					Title:            "Fictional overflow exercise for the stream window",
					PublishedAt:      now.Format(time.RFC3339),
				}
			}
			live.UpsertMany(overflow, time.Now())
			if live.Len() != maxStreamingDiscoverySignals+1 {
				t.Fatal("oversized batch did not reach the bounded window")
			}
		case 24:
			probe = "enrichment-error"
			s.bluesky = optional
		}
		before, err := json.Marshal(memory.Trends())
		if err != nil {
			t.Fatal(err)
		}
		calls := log.history
		ctx, cancel := context.WithTimeout(t.Context(), deadline)
		start := time.Now()
		done := make(chan struct{})
		var result Result
		var scanErr error
		if active.Add(1) != 1 {
			cancel()
			t.Fatal("overlapping scanner invocations")
		}
		go func() {
			result, scanErr = s.RunWithSourcesV2(ctx, live, sources)
			active.Add(-1)
			close(done)
		}()

		// Keep the old chart readable while a dependency remains blocked.
		if unlock != nil || s.bluesky != nil {
			blocked := false
			if unlock != nil {
				for h.DB().Stats().WaitCount == waits && time.Since(start) < 2*time.Second {
					time.Sleep(time.Millisecond)
				}
				blocked = h.DB().Stats().WaitCount > waits
			} else {
				select {
				case <-optional.entered:
					blocked = true
				case <-time.After(2 * time.Second):
				}
			}
			at := time.Now()
			during, readErr := json.Marshal(memory.Trends())
			readTime := time.Since(at)
			if unlock != nil {
				if err := unlock(); err != nil {
					cancel()
					t.Fatal(err)
				}
			} else {
				close(optional.release)
			}
			if !blocked || readErr != nil || !bytes.Equal(during, before) || readTime > time.Second {
				cancel()
				t.Fatalf("scan %d failed blocked-dependency read check", scan)
			}
			t.Logf("probe=%s blocked_read=%s", probe, readTime)
		}
		select {
		case <-done:
		case <-ctx.Done():
			cancel()
			t.Fatalf("scan %d exceeded deadline", scan)
		}
		elapsed := time.Since(start)
		cancel()
		if scanErr != nil || elapsed >= deadline || result.Trends != 20 || result.Clusters != 25 ||
			len(memory.Trends()) != 20 || active.Load() != 0 {
			t.Fatalf("scan %d failed duration=%s clusters=%d trends=%d err=%v", scan, elapsed, result.Clusters, result.Trends, scanErr)
		}
		// Compare only the ten frozen public chart fields. Store-generated
		// entity IDs are random across independent test databases.
		var fields [20][10]any
		for i, row := range memory.Trends() {
			if row.Rank != i+1 || row.Slug == "" {
				t.Fatalf("scan %d invalid position %d", scan, i)
			}
			fields[i] = [10]any{row.Slug, row.Name, row.Category, row.Rank, row.Score,
				row.Change, row.Status, row.ConfidenceTier, row.Reason, row.Started}
		}
		projected, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("EDITION_TRACE %02d %s %s %x %d %d", scan, now.Format(time.RFC3339), probe,
			sha256.Sum256(projected), log.history-calls, len(result.Warnings))
		if scan == 6 && (!slow.timedOut.Load() || len(result.Warnings) == 0) {
			t.Fatal("slow source did not time out independently")
		}
		if scan == 18 && log.stream != maxStreamingDiscoverySignals {
			t.Fatalf("stream retained %d entries", log.stream)
		}
		if scan == 24 && !strings.Contains(strings.Join(result.Warnings, " "), "fictional optional outage") {
			t.Fatal("optional failure was not surfaced")
		}
		limit := time.Now().Add(time.Second)
		for time.Now().Before(limit) && (runtime.NumGoroutine() > workers || len(discoverySlots) != 0) {
			time.Sleep(time.Millisecond)
		}
		if runtime.NumGoroutine() > workers || len(discoverySlots) != 0 {
			t.Fatalf("scan %d retained workers or discovery slots", scan)
		}
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		heapSample = max(heapSample, stats.HeapAlloc)
		rss, peak := editionRSS(t)
		peakRSS = max(peakRSS, peak)
		runtime.GC()
		runtime.ReadMemStats(&stats)
		if scan <= 5 {
			warmHeap = max(warmHeap, stats.HeapAlloc)
		} else if stats.HeapAlloc > warmHeap+(32<<20) {
			t.Fatalf("scan %d exceeded retained heap growth allowance", scan)
		}
		durations = append(durations, elapsed)
		t.Logf("scan=%d probe=%s duration=%s history_calls=%d rss_kib=%d retained_heap_bytes=%d goroutines=%d warnings=%d",
			scan, probe, elapsed, log.history-calls, rss, stats.HeapAlloc, runtime.NumGoroutine(), len(result.Warnings))
		now = now.Add(wait)
	}
	if len(log.times["publish-chart"]) != 30 || log.history == 0 {
		t.Fatal("stage measurements incomplete")
	}
	names := make([]string, 0, len(log.times))
	for name := range log.times {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Logf("stage=%s completed=%d p95=%s", name, len(log.times[name]), editionP95(log.times[name]))
	}
	p95 := editionP95(durations)
	t.Logf("budget scans=30 p95=%s modeled_start_interval_p95=%s peak_rss_kib=%d max_sampled_heap_bytes=%d history_calls=%d",
		p95, p95+wait, peakRSS, heapSample, log.history)
}
