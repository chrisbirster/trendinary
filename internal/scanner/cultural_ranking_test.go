package scanner

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/model"
)

var culturalRankingNow = time.Date(
	2026, 12, 5,
	18, 0, 0, 0,
	time.UTC,
)

func rankingSocialSignal(
	id string,
	actor string,
	text string,
	age time.Duration,
) model.Signal {
	return model.Signal{
		ID: id,

		Source: model.Source{
			Name:   "Bluesky",
			Domain: "bsky.app",
			URL:    "https://bsky.app/",
		},

		DiscoveryChannel: "bluesky",
		AuthorID:         actor,
		Author:           actor,
		Text:             text,

		PublishedAt: culturalRankingNow.
			Add(-age).
			Format(time.RFC3339Nano),
	}
}

func rankingSocialCluster(
	count int,
) engine.Cluster {
	values := make(
		[]model.Signal,
		0,
		count,
	)

	for i := 0; i < count; i++ {
		values = append(
			values,
			rankingSocialSignal(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:actor%d", i),
				fmt.Sprintf(
					"Vlogmas creator episode number %d #Vlogmas",
					i,
				),
				time.Minute,
			),
		)
	}

	return engine.Cluster{
		Key:     "vlogmas",
		Signals: values,
	}
}

func TestCulturalRankingUsesSharedActors(
	t *testing.T,
) {
	cluster := rankingSocialCluster(6)

	result := culturalAttentionForCluster(
		cluster,
		culturalRankingNow,
	)

	if result.SharedActors != 6 {
		t.Fatalf(
			"actors=%d, want 6",
			result.SharedActors,
		)
	}

	if result.Saturated {
		t.Fatal("small cluster saturated")
	}

	if culturalShortlistBonus(result) != 36 {
		t.Fatalf(
			"unexpected ranking adjustment: %+v",
			result,
		)
	}
}

func TestCulturalRankingRejectsSmallSamples(
	t *testing.T,
) {
	result := culturalAttentionForCluster(
		rankingSocialCluster(3),
		culturalRankingNow,
	)

	if culturalShortlistBonus(result) != 0 {
		t.Fatal(
			"three actors received ranking adjustment",
		)
	}

	if got := adjustCulturalAttention(
		0.25,
		result,
	); got != 0.25 {
		t.Fatal(
			"small sample received attention lift",
		)
	}
}

func TestCulturalRankingDeduplicatesAccounts(
	t *testing.T,
) {
	cluster := rankingSocialCluster(20)

	for i := range cluster.Signals {
		cluster.Signals[i].AuthorID =
			"did:plc:one"

		cluster.Signals[i].Author =
			"did:plc:one"
	}

	result := culturalAttentionForCluster(
		cluster,
		culturalRankingNow,
	)

	if result.SharedActors != 1 {
		t.Fatalf(
			"one actor counted %d times",
			result.SharedActors,
		)
	}

	if culturalShortlistBonus(result) != 0 {
		t.Fatal(
			"one account manufactured popularity",
		)
	}
}

func TestCulturalRankingDeduplicatesCopiedContent(
	t *testing.T,
) {
	cluster := rankingSocialCluster(12)

	for i := range cluster.Signals {
		cluster.Signals[i].Text =
			"Watch this amazing Vlogmas video #Vlogmas"
	}

	result := culturalAttentionForCluster(
		cluster,
		culturalRankingNow,
	)

	if result.SharedActors != 1 {
		t.Fatalf(
			"copied content counted %d actors",
			result.SharedActors,
		)
	}

	if culturalShortlistBonus(result) != 0 {
		t.Fatal(
			"copied content received ranking adjustment",
		)
	}
}

func TestCulturalRankingDeduplicatesPostIDs(
	t *testing.T,
) {
	cluster := rankingSocialCluster(5)

	for i := range cluster.Signals {
		cluster.Signals[i].ID =
			"same-post"
	}

	result := culturalAttentionForCluster(
		cluster,
		culturalRankingNow,
	)

	if result.SharedActors != 1 {
		t.Fatalf(
			"duplicate post counted %d times",
			result.SharedActors,
		)
	}
}

func TestCulturalRankingRequiresStableActorIdentity(
	t *testing.T,
) {
	cluster := rankingSocialCluster(8)

	for i := range cluster.Signals {
		cluster.Signals[i].AuthorID = ""
	}

	result := culturalAttentionForCluster(
		cluster,
		culturalRankingNow,
	)

	if result.SharedActors != 0 {
		t.Fatal(
			"display names manufactured independent actors",
		)
	}
}

func TestCulturalRankingRejectsStaleEvidence(
	t *testing.T,
) {
	cluster := rankingSocialCluster(8)

	for i := range cluster.Signals {
		cluster.Signals[i].PublishedAt =
			culturalRankingNow.
				Add(-time.Hour).
				Format(time.RFC3339)
	}

	result := culturalAttentionForCluster(
		cluster,
		culturalRankingNow,
	)

	if culturalShortlistBonus(result) != 0 {
		t.Fatal(
			"stale evidence received ranking adjustment",
		)
	}
}

func TestCulturalRankingRejectsFutureEvidence(
	t *testing.T,
) {
	cluster := rankingSocialCluster(8)

	for i := range cluster.Signals {
		cluster.Signals[i].PublishedAt =
			culturalRankingNow.
				Add(time.Hour).
				Format(time.RFC3339)
	}

	result := culturalAttentionForCluster(
		cluster,
		culturalRankingNow,
	)

	if result.SharedActors != 0 {
		t.Fatal(
			"future observations counted",
		)
	}
}

func TestCulturalRankingRejectsInvalidTimestamp(
	t *testing.T,
) {
	cluster := rankingSocialCluster(8)

	for i := range cluster.Signals {
		cluster.Signals[i].PublishedAt =
			"unknown"
	}

	result := culturalAttentionForCluster(
		cluster,
		culturalRankingNow,
	)

	if result.SharedActors != 0 {
		t.Fatal(
			"unknown timestamps manufactured freshness",
		)
	}
}

func TestCulturalRankingRequiresSharedReference(
	t *testing.T,
) {
	texts := []string{
		"Gardening tomatoes requires careful watering",
		"Database indexing improves query performance",
		"Mountain hiking boots provide stability",
		"Classical piano rehearsals sound wonderful",
	}

	var values []model.Signal

	for i, text := range texts {
		values = append(
			values,
			rankingSocialSignal(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:actor%d", i),
				text,
				time.Minute,
			),
		)
	}

	result := culturalAttentionForCluster(
		engine.Cluster{
			Key:     "unrelated",
			Signals: values,
		},
		culturalRankingNow,
	)

	if culturalShortlistBonus(result) != 0 {
		t.Fatal(
			"unrelated observations manufactured attention",
		)
	}
}

func TestCulturalRankingBonusIsBounded(
	t *testing.T,
) {
	result := culturalAttention{
		SharedActors: 1000,
	}

	if got := culturalShortlistBonus(
		result,
	); got != maxCulturalShortlistBonus {
		t.Fatalf(
			"bonus=%d, want %d",
			got,
			maxCulturalShortlistBonus,
		)
	}

	base := 0.2

	got := adjustCulturalAttention(
		base,
		result,
	)

	if got-base > maxCulturalAttentionLift {
		t.Fatalf(
			"attention lift exceeded limit: %v",
			got-base,
		)
	}

	if got < base || got > 1 {
		t.Fatalf(
			"invalid adjusted attention: %v",
			got,
		)
	}
}

func TestCulturalAttentionDoesNotExceedOne(
	t *testing.T,
) {
	result := culturalAttention{
		SharedActors: 8,
	}

	if got := adjustCulturalAttention(
		1,
		result,
	); got != 1 {
		t.Fatalf(
			"fully saturated attention became %v",
			got,
		)
	}
}

func TestCulturalAttentionLiftShrinksAtHighAttention(
	t *testing.T,
) {
	result := culturalAttention{
		SharedActors: 8,
	}

	lowLift := adjustCulturalAttention(
		0.1,
		result,
	) - 0.1

	highLift := adjustCulturalAttention(
		0.9,
		result,
	) - 0.9

	if highLift >= lowLift {
		t.Fatal(
			"high attention received disproportionate lift",
		)
	}
}

func TestCulturalAttentionRejectsNonFiniteInputs(
	t *testing.T,
) {
	for _, value := range []float64{
		math.NaN(),
		math.Inf(1),
		math.Inf(-1),
	} {
		got := adjustCulturalAttention(
			value,
			culturalAttention{},
		)

		if math.IsNaN(got) ||
			math.IsInf(got, 0) {
			t.Fatal(
				"non-finite attention escaped",
			)
		}
	}
}

func TestCulturalRankingOversizedClusterFailsClosed(
	t *testing.T,
) {
	result := culturalAttentionForCluster(
		rankingSocialCluster(
			maxCulturalEvidence+1,
		),
		culturalRankingNow,
	)

	if !result.Saturated {
		t.Fatal(
			"oversized cluster did not fail closed",
		)
	}

	if culturalShortlistBonus(result) != 0 {
		t.Fatal(
			"oversized cluster received adjustment",
		)
	}
}

func TestCulturalRankingDoesNotMutateEngagement(
	t *testing.T,
) {
	cluster := rankingSocialCluster(8)

	_ = culturalAttentionForCluster(
		cluster,
		culturalRankingNow,
	)

	for _, signal := range cluster.Signals {
		if signal.Engagement.Score != 0 ||
			signal.Engagement.Likes != 0 ||
			signal.Engagement.Reposts != 0 ||
			signal.Engagement.Replies != 0 ||
			signal.Engagement.Quotes != 0 {

			t.Fatal(
				"ranking manufactured engagement",
			)
		}
	}
}

func TestCulturalRankingNewsIsNotSocialParticipation(
	t *testing.T,
) {
	cluster := rankingSocialCluster(8)

	for i := range cluster.Signals {
		cluster.Signals[i].DiscoveryChannel =
			"rss"

		cluster.Signals[i].Source.Domain =
			"news.example"
	}

	result := culturalAttentionForCluster(
		cluster,
		culturalRankingNow,
	)

	if result.SharedActors != 0 {
		t.Fatal(
			"news publication counted as social participation",
		)
	}
}

func TestCulturalRankingDoesNotRequireCultureLabel(
	t *testing.T,
) {
	values := make(
		[]model.Signal,
		0,
		5,
	)

	for i := 0; i < 5; i++ {
		values = append(
			values,
			rankingSocialSignal(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:actor%d", i),
				fmt.Sprintf(
					"PostgreSQL indexing performance experiment %d #PostgreSQL",
					i,
				),
				time.Minute,
			),
		)
	}

	result := culturalAttentionForCluster(
		engine.Cluster{
			Key:     "postgresql",
			Signals: values,
		},
		culturalRankingNow,
	)

	if culturalShortlistBonus(result) == 0 {
		t.Fatal(
			"genuine technical social attention unfairly excluded",
		)
	}
}

func BenchmarkCulturalRanking64Signals(
	b *testing.B,
) {
	cluster := rankingSocialCluster(64)

	b.ReportAllocs()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = culturalAttentionForCluster(
			cluster,
			culturalRankingNow,
		)
	}
}
