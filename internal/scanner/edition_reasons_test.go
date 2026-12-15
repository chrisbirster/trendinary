package scanner

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/history"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/store"
)

// A test-only explanation of a published row. Random database entity IDs
// never join separate replays. The fixture slugs are unique within a scan.
type editionReason struct {
	slug, movement, lifecycle, tier string
	cutoff, polled, rollingSince    time.Time
	rank, score, selected           int
	current, rolling, publishers    int
	displayed, platforms            int
	reason                          string
}

// Compare a single observed snapshot with exactly one known earlier sample.
// Never interpret a missing window as a zero or extrapolate platform growth.
func editionAttentionChange(current, prior history.Snapshot, polled time.Time) string {
	at := current.ObservedAt
	if polled.IsZero() || polled.After(at) || at.Sub(polled) > 5*time.Minute {
		return "Source coverage is stale or unknown. Change withheld."
	}
	if prior.ObservedAt.IsZero() || !prior.ObservedAt.Before(at) ||
		prior.TrendKey != current.TrendKey || prior.Raw.RawAttention <= 0 {
		return "Insufficient comparison history."
	}
	return fmt.Sprintf("Retained attention changed %s from %.0f to %.0f points between %s and %s (one prior scan).",
		changeLabel(current.Raw.RawAttention, prior.Raw.RawAttention, 1),
		prior.Raw.RawAttention, current.Raw.RawAttention,
		prior.ObservedAt.Format(time.RFC3339), at.Format(time.RFC3339))
}

func TestEditionReasons(t *testing.T) {
	// Five separate histories with six publications each. Repeat from an
	// empty store to catch non-determinism without scoring extra candidates
	// within any invocation.
	rows := 0
	for run := 0; run < 5; run++ {
		a := editionReasonTimeline(t, run)
		b := editionReasonTimeline(t, run)
		if !slices.Equal(a, b) || len(a) != 7 {
			t.Fatalf("timeline %d: publication explanations diverged or a row is missing", run)
		}
		rows += len(a)
	}
	t.Logf("30 fictional scans, %d explained rows, identical on independent replay", rows)
}

func editionReasonTimeline(t *testing.T, run int) []editionReason {
	t.Helper()
	ctx := context.Background()
	h, err := history.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	memory := store.NewMemory()
	s := New(nil, nil, h, memory, Config{
		PublishedTrendLimit: 20,
		ClusterThreshold:    0.95,
		SourceUniverse:      8,
	})
	start := time.Date(2026, 9, 12+run, 12, 0, 0, 0, time.UTC)
	now := start
	s.now = func() time.Time { return now }
	signal := func(topic, item, publisher int) model.Signal {
		n := run*10 + topic
		domain := fmt.Sprintf("publisher-%02d.invalid", publisher)
		return model.Signal{
			ID:               fmt.Sprintf("rss:reason-%02d-%02d", n, item),
			Source:           model.Source{Name: domain, Domain: domain},
			DiscoveryChannel: "rss",
			Title:            fmt.Sprintf("Quasar%02d Zephyr%02d Nebula%02d Flux%02d", n, n, n, n),
			PublishedAt:      now.Add(-time.Minute).Format(time.RFC3339),
		}
	}

	var out []editionReason
	var mirrors []model.Signal
	for step := 0; step < 6; step++ {
		now = start.Add(time.Duration(step) * 10 * time.Minute)
		polled := now
		var batch []model.Signal
		// Expectations come from the scripted membership, independently of
		// the scanner's summary and its formatted reason.
		wantRows, kept, current, rolling, publishers, displayed := 1, 1, 1, 1, 1, 1
		switch step {
		case 0: // Cold start.
			batch = []model.Signal{signal(1, 1, 1)}
		case 1: // Two domains, one copied long body.
			mirrors = []model.Signal{signal(2, 1, 1), signal(2, 2, 2)}
			for i := range mirrors {
				mirrors[i].Text = strings.Repeat(mirrors[i].Title+" ", 4)
			}
			batch = mirrors
			kept, displayed = 2, 2
		case 2: // Re-entry. The first observation contributes breadth only.
			current = 2 + run%3
			for i := 2; i < current+2; i++ {
				batch = append(batch, signal(1, i, i))
			}
			kept, rolling, publishers, displayed = current, current+1, current+1, current+1
		case 3: // Replay the identical earlier source batch without a new poll.
			batch = mirrors
			polled = start.Add(10 * time.Minute)
			kept, displayed = 2, 2
		case 4: // Equal scores must preserve slug order.
			batch = []model.Signal{signal(4, 1, 2), signal(3, 1, 1)}
			wantRows, kept = 2, 2
		case 5: // Repeated title on one domain. Noise control retains three.
			for i := 1; i <= 4+run; i++ {
				batch = append(batch, signal(5, i, 1))
			}
			kept, current, rolling, displayed = 3, 3, 3, 3
		}

		result, err := s.RunWithSourcesV2(ctx, nil, []DiscoverySource{top20FixtureSource{values: batch}})
		trends := memory.Trends()
		if err != nil || result.Signals != kept || result.Clusters != wantRows ||
			result.Trends != wantRows || len(trends) != wantRows {
			t.Fatalf("step %d: unexpected scan %+v, %v", step, result, err)
		}
		if step == 4 && (trends[0].Score != trends[1].Score || trends[0].Slug >= trends[1].Slug) {
			t.Fatal("tie lost score equality or deterministic order")
		}
		for index, trend := range trends {
			snapshots, err := h.RecentSnapshots(ctx, trend.ID, 3)
			returning := step == 2 || step == 3
			if err != nil || len(snapshots) == 0 || len(snapshots) > 2 || (len(snapshots) == 2) != returning {
				t.Fatalf("step %d: unexpected snapshot history, %v", step, err)
			}
			snapshot := snapshots[0]
			if !snapshot.ObservedAt.Equal(now) || snapshot.Lifecycle != trend.Status ||
				snapshot.Score.Score != trend.Score || trend.Rank != index+1 ||
				snapshot.Raw.SignalCount != current || snapshot.Raw.RawAttention != float64(current*8) ||
				snapshot.Raw.SourceCount != publishers || snapshot.Raw.CommunityCount != 1 {
				t.Fatalf("step %d: published fields disagree with expected scoring snapshot %+v", step, snapshot)
			}
			since := now.Add(-rollingEvidenceWindow)
			all, err := h.TrendSignals(ctx, trend.ID, since, maxRollingEvidenceSignals)
			independent := independentEvidenceSignals(all)
			breadth := scoringProvenance(provenanceSummary(independent))
			if err != nil || len(all) != displayed || trend.Provenance.SignalCount != displayed ||
				len(independent) != rolling || breadth.PublisherCount != publishers || breadth.PlatformCount != 1 ||
				trend.ConfidenceTier != confidenceTier(breadth, trend.Quality.Confidence) {
				t.Fatalf("step %d: inconsistent rolling or display evidence, %v", step, err)
			}
			var inputs []model.Signal
			for _, v := range batch {
				if v.Title == trend.Name {
					inputs = append(inputs, v)
				}
			}
			if !chartCandidateCluster(engine.Cluster{Signals: inputs}) {
				t.Fatalf("step %d: no qualifying current input", step)
			}

			var prior history.Snapshot
			movement, change := "NEW", "NEW"
			if returning {
				prior = snapshots[1]
				earlierAt := start.Add(time.Duration(step-2) * 10 * time.Minute)
				if !prior.ObservedAt.Equal(earlierAt) || prior.Raw.RawAttention != 8 {
					t.Fatalf("step %d: missing denominator", step)
				}
				movement, change = "RE", fmt.Sprintf("+%d%%", (current-1)*100)
			}
			lead := fmt.Sprintf("%d current signal(s); %d publisher identity/identities across 1 platform(s) in the rolling scoring evidence.", current, publishers)
			if trend.Chart.Movement != movement || trend.Change != change || !strings.Contains(trend.Reason, lead) {
				t.Fatalf("step %d: legacy control differs, got %s %s %q", step, trend.Chart.Movement, trend.Change, trend.Reason)
			}
			comparison := editionAttentionChange(snapshot, prior, polled)
			if (step == 2) != strings.Contains(comparison, "%") || (step == 2 && !strings.Contains(comparison, change)) ||
				(step == 3 && !strings.Contains(comparison, "withheld")) {
				t.Fatalf("step %d: unsupported or missing comparison %q", step, comparison)
			}
			out = append(out, editionReason{
				slug: trend.Slug, cutoff: now, polled: polled, rollingSince: since,
				rank: trend.Rank, score: trend.Score, selected: result.Clusters,
				current: current, rolling: rolling, displayed: displayed,
				publishers: publishers, platforms: breadth.PlatformCount,
				movement: trend.Chart.Movement, lifecycle: trend.Status, tier: trend.ConfidenceTier,
				reason: fmt.Sprintf("Eligible RSS evidence. Score %d placed this topic at rank %d. %s", trend.Score, trend.Rank, comparison),
			})
		}
	}
	return out
}
