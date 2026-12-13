package scanner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/model"
)

// Attestations are separate fictional inputs. A single RSS item cannot
// establish actor counts or complete windows in a real scan.
func syntheticProbe() *captureProbe {
	p := &captureProbe{
		generation: "fiction-01",
		cutoff:     time.Date(2026, 9, 12, 20, 1, 0, 0, time.UTC),
		deadline:   time.Now().Add(time.Minute),
		byteLimit:  12 * 1024,
		windows:    make(map[string]fixtureWindow),
	}
	at := p.cutoff.Unix()
	for i := 1; i <= 25; i++ {
		newest := at - 60
		p.windows[fmt.Sprintf("tr_%016x", i)] = fixtureWindow{
			owner: p, signalID: fmt.Sprintf("rss:fixture-%02d", i), topic: "paper",
			data: captureWindow{Generation: p.generation, Cutoff: at, Complete: true,
				Start: at - 1200, Split: at - 600, Prior: 1, Recent: 3, Platforms: 2, Newest: &newest},
		}
	}
	return p
}

func TestCaptureProbeParity(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	control := runProbeFixture(t, logger, 25, nil, "")
	p := syntheticProbe()
	if !bytes.Equal(control, runProbeFixture(t, logger, 25, p, "")) {
		t.Fatal("published chart or scanner result changed")
	}
	var batch captureBatch
	if p.reason != "" || len(p.packet) > 12288 || json.Unmarshal([]byte(p.packet), &batch) != nil ||
		len(batch.Rows) != 25 || len(batch.Published) != 20 {
		t.Fatalf("invalid synthetic capture: %s", p.reason)
	}
	for i, row := range batch.Rows {
		if i < 20 {
			if row.Outcome != "published" || row.ID != batch.Published[i] {
				t.Fatal("winner mismatch")
			}
		} else if row.Outcome != "reserve" {
			t.Fatal("reserve mismatch")
		}
	}
	for _, forbidden := range []string{"Quasar", "Publisher", "rss:", "example", "Author"} {
		if strings.Contains(p.packet, forbidden) {
			t.Fatal("raw fixture material in packet")
		}
	}
	// This synthetic packet alone is consumed by the opt-in Node contract test.
	if testing.Verbose() && os.Getenv("RUN_SCANNER_FIXTURE") == "1" {
		fmt.Println("synthetic-capture", p.packet)
	}
	failID := batch.Published[0]
	control = runProbeFixture(t, logger, 25, nil, failID)
	p = syntheticProbe()
	if !bytes.Equal(control, runProbeFixture(t, logger, 25, p, failID)) {
		t.Fatal("snapshot failure changed chart parity")
	}
	if json.Unmarshal([]byte(p.packet), &batch) != nil || len(batch.Rows) != 25 ||
		batch.Rows[0].ID != failID || batch.Rows[0].Outcome != "snapshot-failure" ||
		len(batch.Published) != 20 || batch.Rows[20].Outcome != "published" ||
		batch.Rows[21].Outcome != "reserve" {
		t.Fatalf("failed candidate or reserve misattributed: %s", p.reason)
	}
}

func TestCaptureProbeSkips(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	control := runProbeFixture(t, logger, 25, nil, "")
	const first = "tr_0000000000000001"
	for _, tc := range []struct {
		name, reason string
		edit         func(*captureProbe)
	}{
		{"ordinary inputs", "windows-unavailable", func(p *captureProbe) { p.windows = nil }},
		{"packet bytes", "packet-budget", func(p *captureProbe) { p.byteLimit = 1 }},
		{"expired", "deadline", func(p *captureProbe) { p.deadline = time.Time{} }},
		{"cutoff", "generation", func(p *captureProbe) { p.cutoff = p.cutoff.Add(time.Second) }},
		{"other invocation", "windows-unavailable", func(p *captureProbe) { p.windows[first] = syntheticProbe().windows[first] }},
		{"missing timestamp", "windows-unavailable", func(p *captureProbe) {
			w := p.windows[first]
			w.data.Newest = nil
			p.windows[first] = w
		}},
		{"incomplete", "windows-unavailable", func(p *captureProbe) {
			w := p.windows[first]
			w.data.Complete = false
			p.windows[first] = w
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := syntheticProbe()
			tc.edit(p)
			if !bytes.Equal(control, runProbeFixture(t, logger, 25, p, "")) ||
				p.packet != "" || p.reason != tc.reason {
				t.Fatalf("expected isolated skip, got %q", p.reason)
			}
		})
	}
}

func TestCaptureProbeBounds(t *testing.T) {
	p := syntheticProbe()
	chart := make([]model.Trend, 20)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p.finish(ctx, p.cutoff, nil, chart, 0, 0, 0, 20)
	if p.packet != "" || p.reason != "deadline" {
		t.Fatal("cancelled context accepted")
	}
	for _, n := range []int{25, 26} {
		p.finish(context.Background(), p.cutoff, make([]v2ScoredCandidate, n), chart, 0, 26-n, n, 20)
		if p.packet != "" || p.reason != "partial" {
			t.Fatal("warning or oversized roster accepted")
		}
	}
}
