package scanner

import (
	"log/slog"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/socialattention"
)

type noiseResult struct {
	Signals    []model.Signal
	Suppressed int
}

// filterDiscoveryNoise applies conservative source-flood and repeated-text
// controls before O(n²) clustering.
//
// Accelerating social observations receive bounded priority within the
// existing platform flood budget. All original source, author and repeated
// content controls remain in effect.
func filterDiscoveryNoise(
	values []model.Signal,
) noiseResult {
	return filterDiscoveryNoiseAt(
		values,
		time.Now().UTC(),
	)
}

// filterDiscoveryNoiseAt exposes a deterministic clock for replay and tests.
func filterDiscoveryNoiseAt(
	values []model.Signal,
	now time.Time,
) noiseResult {
	if len(values) == 0 {
		return noiseResult{}
	}

	attention := socialattention.Analyze(
		values,
		now,
	)

	if attention.Observations > 0 {
		slog.Info(
			"social attention discovery",
			"observations",
			attention.Observations,
			"keys",
			attention.DistinctKeys,
			"actor_associations",
			attention.ActorAssociations,
			"promoted_topics",
			len(attention.Topics),
			"duplicate_posts",
			attention.DuplicatePosts,
			"duplicate_content",
			attention.DuplicateContent,
			"dropped_keys",
			attention.DroppedKeys,
			"dropped_actors",
			attention.DroppedActors,
		)
	}

	values = socialattention.Prioritize(
		values,
		attention,
	)

	byAuthor := map[string]int{}
	byDomain := map[string]int{}
	fingerprints := map[string]int{}

	out := make(
		[]model.Signal,
		0,
		len(values),
	)

	suppressed := 0

	for _, signal := range values {
		if isLowInformationSocial(signal) {
			suppressed++
			continue
		}

		domain := signal.Source.Domain

		if domain == "" {
			domain = signal.Source.Name
		}

		author := signal.AuthorID

		if author == "" {
			author = signal.Author
		}

		authorKey :=
			domain + ":" + author

		fingerprint := strings.ToLower(
			strings.Join(
				strings.Fields(
					signal.Title+" "+signal.Text,
				),
				" ",
			),
		)

		if len(fingerprint) > 240 {
			fingerprint = fingerprint[:240]
		}

		if author != "" &&
			byAuthor[authorKey] >= 8 {
			suppressed++
			continue
		}

		// Preserve the existing domain flood limit. Promoted social
		// observations compete within the same allowance instead of
		// expanding it or displacing other publishers.
		if domain != "" &&
			byDomain[domain] >= 60 {
			suppressed++
			continue
		}

		if fingerprint != "" &&
			fingerprints[domain+":"+fingerprint] >= 3 {
			suppressed++
			continue
		}

		out = append(out, signal)

		if author != "" {
			byAuthor[authorKey]++
		}

		if domain != "" {
			byDomain[domain]++
		}

		if fingerprint != "" {
			fingerprints[domain+":"+fingerprint]++
		}
	}

	return noiseResult{
		Signals:    out,
		Suppressed: suppressed,
	}
}

// candidateClusterV2 remains the strict corroboration gate used for quality
// evaluation and confidence semantics. NewsData may corroborate a fresher
// observation but may not independently confirm a public trend.
func candidateClusterV2(
	cluster engine.Cluster,
) bool {
	hasQualifyingSignal := false
	hasFreshSignal := false

	for _, signal := range cluster.Signals {
		if contextOnlyCandidateSignal(signal) ||
			isLowInformationSocial(signal) {
			continue
		}

		hasQualifyingSignal = true

		if !strings.HasPrefix(
			signal.ID,
			"newsdata:",
		) {
			hasFreshSignal = true
		}
	}

	if hasQualifyingSignal &&
		!hasFreshSignal {
		return false
	}

	return candidateCluster(cluster)
}

// chartCandidateCluster is deliberately broader than the confirmation gate.
// The Top 20 is a chart of attention, not a list of already-confirmed facts.
// Single-source items may chart as EMERGING, while context-only and low-value
// social observations still cannot manufacture an entry.
func chartCandidateCluster(
	cluster engine.Cluster,
) bool {
	qualifying := 0
	hasFreshSignal := false

	for _, signal := range cluster.Signals {
		if contextOnlyCandidateSignal(signal) ||
			isLowInformationSocial(signal) {
			continue
		}

		if strings.TrimSpace(signal.Title) == "" &&
			len(strings.Fields(signal.Text)) < 4 {
			continue
		}

		qualifying++

		if !strings.HasPrefix(
			signal.ID,
			"newsdata:",
		) {
			hasFreshSignal = true
		}
	}

	return qualifying > 0 &&
		hasFreshSignal
}

// strongestClusters chooses the cheap pre-score shortlist while preventing one
// closed/algorithmic platform from crowding every other discovery surface out
// of the durable scoring budget.
//
// The cap is soft: when there are not enough alternatives, overflow candidates
// are backfilled so a single-platform event can still fill an otherwise sparse
// chart. Open-web candidates are not capped because Web already represents many
// independent publishers.
func strongestClusters(
	values []engine.Cluster,
	limit int,
) []engine.Cluster {
	out := append(
		[]engine.Cluster(nil),
		values...,
	)

	sort.SliceStable(
		out,
		func(i, j int) bool {
			left :=
				top20CandidateWeight(out[i])

			right :=
				top20CandidateWeight(out[j])

			if left == right {
				return out[i].Key <
					out[j].Key
			}

			return left > right
		},
	)

	if limit <= 0 ||
		len(out) <= limit {
		return out
	}

	perPlatformLimit := (limit + 4) / 5

	if perPlatformLimit < 1 {
		perPlatformLimit = 1
	}

	selected := make(
		[]engine.Cluster,
		0,
		limit,
	)

	overflow := make(
		[]engine.Cluster,
		0,
	)

	platformCounts := map[string]int{}

	for _, cluster := range out {
		bucket :=
			singlePlatformCandidateBucket(
				cluster,
			)

		if bucket != "" &&
			platformCounts[bucket] >= perPlatformLimit {
			overflow = append(
				overflow,
				cluster,
			)

			continue
		}

		selected = append(
			selected,
			cluster,
		)

		if bucket != "" {
			platformCounts[bucket]++
		}

		if len(selected) == limit {
			return selected
		}
	}

	for _, cluster := range overflow {
		selected = append(
			selected,
			cluster,
		)

		if len(selected) == limit {
			break
		}
	}

	return selected
}

func singlePlatformCandidateBucket(
	cluster engine.Cluster,
) string {
	values :=
		independentEvidenceSignals(
			cluster.Signals,
		)

	provenance :=
		provenanceSummary(values)

	if provenance.PlatformCount != 1 ||
		len(provenance.Platforms) != 1 {
		return ""
	}

	platform := strings.ToLower(
		strings.TrimSpace(
			provenance.Platforms[0],
		),
	)

	if platform == "" ||
		platform == "web" {
		return ""
	}

	return platform
}

func top20CandidateWeight(
	cluster engine.Cluster,
) int {
	values :=
		independentEvidenceSignals(
			cluster.Signals,
		)

	provenance :=
		scoringProvenance(
			provenanceSummary(values),
		)

	engagement := 0

	for _, signal := range values {
		weighted :=
			signal.Engagement.Score +
				signal.Engagement.Likes +
				2*signal.Engagement.Reposts +
				signal.Engagement.Replies +
				2*signal.Engagement.Quotes

		engagement += int(
			math.Round(
				math.Log1p(
					float64(
						max(weighted, 0),
					),
				) * 12,
			),
		)
	}

	return engagement +
		len(values)*10 +
		provenance.PublisherCount*45 +
		provenance.PlatformCount*65
}
