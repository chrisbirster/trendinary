package scanner

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/recent"
	"github.com/chrisbirster/trendinary/internal/signals"
)

const (
	rollingEvidenceWindow     = 24 * time.Hour
	maxRollingEvidenceSignals = 250
	hackerNewsStageTimeout    = 12 * time.Second
	extraDiscoveryStageBudget = 60 * time.Second
	enrichmentStageBudget     = 15 * time.Second
)

// RunWithSourcesV2 is the calibrated multi-source path. Detection Quality v3
// builds on this pipeline by persisting cluster memberships for human replay
// evaluation and scoring the resulting stable entities with Trendinary Score v4.
func (s *Scanner) RunWithSourcesV2(
	ctx context.Context,
	live *recent.Store,
	extra []DiscoverySource,
) (Result, error) {
	return s.runWithSourcesV2(ctx, live, extra, nil)
}

func (s *Scanner) runWithSourcesV2(
	ctx context.Context,
	live *recent.Store,
	extra []DiscoverySource,
	probe *captureProbe,
) (Result, error) {
	if probe != nil {
		if !probe.used.CompareAndSwap(false, true) {
			probe = nil
		} else {
			probe.reason = "unpublished"
		}
	}
	if s.history == nil || s.memory == nil {
		return Result{}, fmt.Errorf(
			"scanner dependencies are incomplete",
		)
	}

	warnings := []string{}
	discovery := []model.Signal{}

	scanStarted := time.Now()

	stage := "initialization"
	stageStarted := scanStarted

	beginStage := func(name string, attributes ...any) {
		stage = name
		stageStarted = time.Now()

		fields := []any{
			"stage", stage,
			"scan_elapsed", time.Since(scanStarted),
		}

		fields = append(fields, attributes...)

		slog.Info(
			"scanner stage started",
			fields...,
		)
	}

	endStage := func(attributes ...any) {
		fields := []any{
			"stage", stage,
			"duration", time.Since(stageStarted),
			"scan_elapsed", time.Since(scanStarted),
		}

		fields = append(fields, attributes...)

		slog.Info(
			"scanner stage finished",
			fields...,
		)
	}

	defer func() {
		slog.Info(
			"scanner pipeline returned",
			"last_stage", stage,
			"duration", time.Since(scanStarted),
			"context_error", ctx.Err(),
		)
	}()

	var hnErr error

	if s.hn != nil {
		beginStage("hacker-news")

		hnCtx, cancelHN := context.WithTimeout(
			ctx,
			hackerNewsStageTimeout,
		)

		items, err := s.hn.Top(
			hnCtx,
			s.config.HackerNewsLimit,
		)

		cancelHN()

		if err != nil {
			hnErr = err

			warnings = append(
				warnings,
				fmt.Sprintf(
					"hacker news discovery: %v",
					err,
				),
			)
		}

		// Retain genuine partial results even if a later item
		// request failed. All normal quality gates still apply.
		discovery = append(
			discovery,
			signals.HackerNews(items)...,
		)

		endStage(
			"items", len(items),
			"success", err == nil,
			"error", err,
		)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf(
			"scan cancelled after Hacker News: %w",
			err,
		)
	}

	if live != nil {
		beginStage("recent-stream-window")

		stream := live.RecentLimit(
			time.Time{},
			maxStreamingDiscoverySignals,
		)

		discovery = append(
			discovery,
			stream...,
		)

		endStage("signals", len(stream))
	}

	// Preserve time for clustering, enrichment and durable scoring.
	discoveryBudget := extraDiscoveryStageBudget

	if deadline, ok := ctx.Deadline(); ok {
		discoveryBudget = min(
			discoveryBudget,
			time.Until(deadline)/2,
		)
	}

	beginStage(
		"extra-discovery",
		"sources", len(extra),
		"budget", discoveryBudget,
		"occupied_slots", len(discoverySlots),
		"total_slots", cap(discoverySlots),
	)

	discoveryCtx, cancelDiscovery := context.WithTimeout(
		ctx,
		discoveryBudget,
	)

	extraSignals, extraWarnings := discoverExtraSources(
		discoveryCtx,
		extra,
	)

	cancelDiscovery()

	endStage(
		"signals", len(extraSignals),
		"warnings", len(extraWarnings),
		"occupied_slots", len(discoverySlots),
	)

	discovery = append(
		discovery,
		extraSignals...,
	)

	warnings = append(
		warnings,
		extraWarnings...,
	)

	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf(
			"scan cancelled after discovery: %w",
			err,
		)
	}

	beginStage(
		"noise-filtering",
		"input_signals", len(discovery),
	)

	discovery = deduplicateSignals(discovery)

	filtered := filterDiscoveryNoise(discovery)

	discovery = filtered.Signals

	if filtered.Suppressed > 0 {
		warnings = append(
			warnings,
			fmt.Sprintf(
				"noise controls suppressed %d repeated/flood/low-information signals",
				filtered.Suppressed,
			),
		)
	}

	endStage(
		"retained_signals", len(discovery),
		"suppressed", filtered.Suppressed,
	)

	if len(discovery) == 0 {
		if hnErr != nil {
			return Result{}, fmt.Errorf(
				"no discovery signals available: %w",
				hnErr,
			)
		}

		return Result{}, fmt.Errorf(
			"no discovery signals available",
		)
	}

	beginStage(
		"clustering",
		"signals", len(discovery),
	)

	clustered, err := engine.ClusterSignalsV2Context(
		ctx,
		discovery,
		s.config.ClusterThreshold,
	)

	if err != nil {
		return Result{}, fmt.Errorf(
			"cluster discovery signals: %w",
			err,
		)
	}

	endStage("clusters", len(clustered))

	beginStage("candidate-selection")

	candidates := make(
		[]engine.Cluster,
		0,
		len(clustered),
	)

	for _, cluster := range clustered {
		if chartCandidateCluster(cluster) {
			candidates = append(
				candidates,
				cluster,
			)
		}
	}

	seedClusters := strongestClusters(
		candidates,
		topCandidateProcessingLimit(
			s.config.PublishedTrendLimit,
		),
	)

	endStage(
		"eligible_candidates", len(candidates),
		"shortlist", len(seedClusters),
	)

	if len(seedClusters) == 0 {
		return Result{
			Signals: len(discovery),
			Warnings: append(
				warnings,
				"no clusters met the Top 20 chart candidate gate",
			),
		}, nil
	}

	enriched := append(
		[]engine.Cluster(nil),
		seedClusters...,
	)

	// Optional enrichment must not consume the remaining time
	// required for durable scoring and chart publication.
	enrichmentBudget := enrichmentStageBudget

	if deadline, ok := ctx.Deadline(); ok {
		enrichmentBudget = min(
			enrichmentBudget,
			time.Until(deadline)/3,
		)
	}

	enrichmentCtx, cancelEnrichment :=
		context.WithTimeout(
			ctx,
			enrichmentBudget,
		)

	defer cancelEnrichment()

	beginStage(
		"bluesky-enrichment",
		"candidates", len(enriched),
		"budget", enrichmentBudget,
	)

	hydrationLimit := s.config.EnrichClusters

	if hydrationLimit > len(enriched) {
		hydrationLimit = len(enriched)
	}

	for i := 0; i < hydrationLimit; i++ {
		if enrichmentCtx.Err() != nil {
			break
		}

		if err := s.hydrateBlueskyCandidate(
			enrichmentCtx,
			&enriched[i],
		); err != nil {
			warnings = append(
				warnings,
				fmt.Sprintf(
					"bluesky hydrate %q: %v",
					enriched[i].Key,
					err,
				),
			)
		}
	}

	if s.bluesky != nil {
		limit := s.config.EnrichClusters

		if limit > len(enriched) {
			limit = len(enriched)
		}

		for i := 0; i < limit; i++ {
			if enrichmentCtx.Err() != nil {
				break
			}

			query := clusterQuery(enriched[i])

			if query == "" {
				continue
			}

			response, err := s.bluesky.Search(
				enrichmentCtx,
				query,
				s.config.BlueskyLimit,
			)

			if err != nil {
				warnings = append(
					warnings,
					fmt.Sprintf(
						"bluesky %q: %v",
						query,
						err,
					),
				)

				continue
			}

			enriched[i].Signals = deduplicateSignals(
				append(
					enriched[i].Signals,
					signals.Bluesky(response.Posts)...,
				),
			)

			if enrichmentCtx.Err() == nil {
				s.enrichBlueskyProfiles(
					enrichmentCtx,
					&enriched[i],
				)
			}
		}
	}

	enrichmentErr := enrichmentCtx.Err()

	cancelEnrichment()

	if enrichmentErr != nil {
		warnings = append(
			warnings,
			fmt.Sprintf(
				"optional enrichment stopped: %v",
				enrichmentErr,
			),
		)
	}

	endStage(
		"budget_exhausted",
		enrichmentErr != nil,
	)

	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf(
			"scan cancelled after enrichment: %w",
			err,
		)
	}

	allSignals := []model.Signal{}

	for i := range enriched {
		enriched[i].Signals = deduplicateSignals(
			enriched[i].Signals,
		)

		allSignals = append(
			allSignals,
			enriched[i].Signals...,
		)
	}

	allSignals = deduplicateSignals(allSignals)

	now := s.now().UTC()

	beginStage("calibration")

	calibration, calibrationErr :=
		s.history.Calibration(
			ctx,
			now.Add(-30*24*time.Hour),
		)

	if calibrationErr != nil {
		warnings = append(
			warnings,
			fmt.Sprintf(
				"score calibration: %v",
				calibrationErr,
			),
		)
	}

	endStage(
		"success",
		calibrationErr == nil,
	)

	scored := make(
		[]v2ScoredCandidate,
		0,
		len(enriched),
	)

	for index, cluster := range enriched {
		if err := ctx.Err(); err != nil {
			return Result{}, fmt.Errorf(
				"scan cancelled during scoring: %w",
				err,
			)
		}

		beginStage(
			"identity-resolution",
			"candidate", index+1,
			"total_candidates", len(enriched),
		)

		entity, err := s.history.ResolveEntityStrict(
			ctx,
			clusterName(cluster),
			cluster.Key,
			engine.CanonicalTerms(
				cluster.Signals,
				8,
			),
			now,
		)

		endStage("success", err == nil)

		if err != nil {
			warnings = append(
				warnings,
				fmt.Sprintf(
					"identity %s: %v",
					cluster.Key,
					err,
				),
			)

			continue
		}

		beginStage(
			"rolling-evidence",
			"candidate", index+1,
		)

		historical, err := s.history.TrendSignals(
			ctx,
			entity.ID,
			now.Add(-rollingEvidenceWindow),
			maxRollingEvidenceSignals,
		)

		endStage(
			"signals", len(historical),
			"success", err == nil,
		)

		if err != nil {
			warnings = append(
				warnings,
				fmt.Sprintf(
					"rolling evidence %s: %v",
					entity.ID,
					err,
				),
			)

			historical = nil
		}

		historical = model.CompactSignals(
			historical,
			maxRollingEvidenceSignals,
		)

		related := relatedEvidence(
			cluster.Signals,
			historical,
			s.config.ClusterThreshold,
		)

		evidenceSignals := deduplicateSignals(
			append(
				append(
					[]model.Signal(nil),
					cluster.Signals...,
				),
				related...,
			),
		)

		current := cluster
		current.Key = entity.ID

		evidence := engine.Cluster{
			Key:     entity.ID,
			Signals: evidenceSignals,
		}

		beginStage(
			"scoring",
			"candidate", index+1,
			"evidence_signals", len(evidenceSignals),
		)

		trend, snapshot, err := s.scoreClusterV3(
			ctx,
			current,
			evidence,
			now,
			calibration,
		)

		endStage("success", err == nil)

		if err != nil {
			warnings = append(
				warnings,
				fmt.Sprintf(
					"score %s: %v",
					entity.ID,
					err,
				),
			)

			continue
		}

		trend.ID = entity.ID
		trend.Slug = entity.Slug
		trend.Aliases = entity.Aliases
		trend.Name = clusterName(cluster)

		scored = append(
			scored,
			v2ScoredCandidate{
				trend:    trend,
				snapshot: snapshot,
				entity:   entity,
				current:  current,
				evidence: evidence,
			},
		)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf(
			"scan cancelled before persistence: %w",
			err,
		)
	}

	sort.SliceStable(
		scored,
		func(i, j int) bool {
			if scored[i].trend.Score ==
				scored[j].trend.Score {
				return scored[i].trend.Slug <
					scored[j].trend.Slug
			}

			return scored[i].trend.Score >
				scored[j].trend.Score
		},
	)

	// Persist the bounded scored shortlist, including its small reserve.
	// Keeping the reserve here lets finalization backfill around an
	// occasional membership, decoration, or snapshot failure without
	// going back to a broad write-heavy candidate pass.
	selectedSignals := make(
		[]model.Signal,
		0,
	)

	for _, candidate := range scored {
		selectedSignals = append(
			selectedSignals,
			candidate.current.Signals...,
		)
	}

	selectedSignals = deduplicateSignals(
		selectedSignals,
	)

	beginStage(
		"signal-persistence",
		"signals", len(selectedSignals),
		"candidates", len(scored),
	)

	if err := s.history.RecordSignalsBatch(
		ctx,
		selectedSignals,
	); err != nil {
		return Result{}, fmt.Errorf(
			"persist selected signals: %w",
			err,
		)
	}

	endStage()

	trends := make(
		[]model.Trend,
		0,
		min(
			len(scored),
			s.config.PublishedTrendLimit,
		),
	)

	var snapshotFailures uint32
	for index, candidate := range scored {
		if len(trends) >= s.config.PublishedTrendLimit {
			break
		}

		if err := ctx.Err(); err != nil {
			return Result{}, fmt.Errorf(
				"scan cancelled during finalization: %w",
				err,
			)
		}

		beginStage(
			"membership-persistence",
			"candidate", index+1,
		)

		err := s.history.RecordTrendSignalsBatch(
			ctx,
			candidate.entity.ID,
			candidate.current.Signals,
			now,
		)

		endStage("success", err == nil)

		if err != nil {
			warnings = append(
				warnings,
				fmt.Sprintf(
					"quality membership %s: %v",
					candidate.entity.ID,
					err,
				),
			)
		}

		trend := candidate.trend

		beginStage(
			"trend-decoration",
			"candidate", index+1,
		)

		err = s.decorateTrend(
			ctx,
			&trend,
			candidate.entity,
			candidate.evidence,
			now,
		)

		endStage("success", err == nil)

		if err != nil {
			warnings = append(
				warnings,
				fmt.Sprintf(
					"decorate %s: %v",
					candidate.entity.ID,
					err,
				),
			)
		}

		beginStage(
			"snapshot-persistence",
			"candidate", index+1,
		)

		err = s.history.RecordSnapshot(
			ctx,
			candidate.snapshot,
		)

		endStage("success", err == nil)

		if err != nil {
			if probe != nil && index < 25 {
				snapshotFailures |= 1 << index
			}
			warnings = append(
				warnings,
				fmt.Sprintf(
					"snapshot %s: %v",
					candidate.entity.ID,
					err,
				),
			)

			continue
		}

		trends = append(
			trends,
			trend,
		)
	}

	if len(scored) >= s.config.PublishedTrendLimit &&
		len(trends) < s.config.PublishedTrendLimit {
		warnings = append(
			warnings,
			fmt.Sprintf(
				"chart finalized with %d/%d trends after candidate finalization failures",
				len(trends),
				s.config.PublishedTrendLimit,
			),
		)
	}

	sort.SliceStable(
		trends,
		func(i, j int) bool {
			if trends[i].Score == trends[j].Score {
				return trends[i].Slug < trends[j].Slug
			}

			return trends[i].Score > trends[j].Score
		},
	)

	if len(trends) > s.config.PublishedTrendLimit {
		trends = trends[:s.config.PublishedTrendLimit]
	}

	for i := range trends {
		trends[i].Rank = i + 1
	}

	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf(
			"scan cancelled before chart persistence: %w",
			err,
		)
	}

	beginStage(
		"chart-persistence",
		"trends", len(trends),
	)

	charted, err := s.history.ApplyChart(
		ctx,
		trends,
		now,
	)

	if err != nil {
		return Result{}, fmt.Errorf(
			"persist chart: %w",
			err,
		)
	}

	endStage()

	trends = charted

	beginStage(
		"publish-chart",
		"trends", len(trends),
	)

	s.memory.ReplaceTrends(trends)

	endStage()

	if probe != nil {
		probe.finish(ctx, now, scored, trends, snapshotFailures, len(warnings),
			len(enriched), s.config.PublishedTrendLimit)
	}

	return Result{
		Signals:  len(allSignals),
		Clusters: len(enriched),
		Trends:   len(trends),
		Warnings: warnings,
	}, nil
}
