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

// filterDiscoveryNoise applies conservative source-flood
// and repeated-text controls before clustering.
func filterDiscoveryNoise(
	values []model.Signal,
) noiseResult {
	return filterDiscoveryNoiseAt(
		values,
		time.Now().UTC(),
	)
}

// filterDiscoveryNoiseAt exposes a deterministic clock
// for replay and tests.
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
			"observation_budget_exceeded",
			attention.ObservationBudgetExceeded,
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

// candidateClusterV2 remains the strict corroboration
// gate used for quality evaluation and confidence.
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

// chartCandidateCluster is broader than the strict
// confirmation gate. Single-source candidates may
// chart as emerging, but context-only signals cannot
// independently manufacture a chart entry.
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

type weightedCandidate struct {
	cluster engine.Cluster
	weight  int
	bucket  string
}

// strongestClusters preserves the existing call path.
// The deterministic implementation is also used by
// the offline replay corpus.
func strongestClusters(
	values []engine.Cluster,
	limit int,
) []engine.Cluster {
	return strongestClustersAt(
		values,
		limit,
		time.Now().UTC(),
	)
}

func strongestClustersAt(
	values []engine.Cluster,
	limit int,
	now time.Time,
) []engine.Cluster {
	if len(values) == 0 {
		return nil
	}

	// Calculate every candidate's ranking weight once.
	// Never run attention extraction inside the sort
	// comparator.
	weighted := make(
		[]weightedCandidate,
		0,
		len(values),
	)

	for _, cluster := range values {
		if !chartCandidateCluster(cluster) {
			continue
		}
		evidence := shortlistIndependentEvidence(cluster.Signals)
		provenance := provenanceSummary(evidence)
		base := shortlistWeight(evidence, scoringProvenance(provenance))
		bonus := 0
		if len(evidence) >= minCulturalRankingActors {
			attention := culturalAttentionForCluster(engine.Cluster{
				Key: cluster.Key, Signals: evidence,
			}, now)
			bonus = culturalShortlistBonus(attention)
		}
		weighted = append(weighted, weightedCandidate{
			cluster: cluster, weight: base + bonus, bucket: shortlistPlatformBucket(provenance),
		})
	}

	sort.SliceStable(
		weighted,
		func(i, j int) bool {
			left := weighted[i]
			right := weighted[j]

			if left.weight == right.weight {
				return left.cluster.Key <
					right.cluster.Key
			}

			return left.weight > right.weight
		},
	)

	if limit <= 0 ||
		len(weighted) <= limit {

		out := make(
			[]engine.Cluster,
			0,
			len(weighted),
		)

		for _, candidate := range weighted {
			out = append(
				out,
				candidate.cluster,
			)
		}

		return out
	}

	// Preserve the existing approximately 20% cap
	// per single-platform bucket.
	//
	// This remains a soft cap: sparse charts can
	// backfill from the overflow candidates.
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

	for _, candidate := range weighted {
		bucket := candidate.bucket

		if bucket != "" &&
			platformCounts[bucket] >=
				perPlatformLimit {

			overflow = append(
				overflow,
				candidate.cluster,
			)

			continue
		}

		selected = append(
			selected,
			candidate.cluster,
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
	values := shortlistIndependentEvidence(cluster.Signals)

	return shortlistPlatformBucket(provenanceSummary(values))
}

func shortlistPlatformBucket(provenance model.TrendProvenance) string {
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

// top20CandidateWeight retains the original baseline
// ranking calculation.
//
// Cultural participation is evaluated separately by
// strongestClustersAt and does not mutate this formula.
func top20CandidateWeight(
	cluster engine.Cluster,
) int {
	values := shortlistIndependentEvidence(cluster.Signals)

	provenance := scoringProvenance(
		provenanceSummary(values),
	)

	return shortlistWeight(values, provenance)
}

func shortlistWeight(values []model.Signal, provenance model.TrendProvenance) int {
	engagement := 0
	for _, signal := range values {
		// Convert before adding or multiplying. Malformed negative metrics
		// cannot cancel other observed engagement; integers cannot wrap.
		e := signal.Engagement
		weighted := float64(max(e.Score, 0)) + float64(max(e.Likes, 0)) +
			2*float64(max(e.Reposts, 0)) + float64(max(e.Replies, 0)) +
			2*float64(max(e.Quotes, 0))
		engagement += int(math.Round(math.Log1p(weighted) * 12))
	}
	return engagement + len(values)*10 + provenance.PublisherCount*45 + provenance.PlatformCount*65
}

 // Context-only observations may explain a trend, but must not improve
 // shortlist weight or let a single-platform cluster evade diversity.
func shortlistIndependentEvidence(values []model.Signal) []model.Signal {
 qualifying := make([]model.Signal,0,len(values))
 for _, value := range values {
  if !contextOnlyCandidateSignal(value) && !isLowInformationSocial(value) {
   qualifying=append(qualifying,value)
  }
 }
 return independentEvidenceSignals(qualifying)
}
