package scanner

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/culture"
	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/socialattention"
)

var culturalReplayNow = time.Date(
	2026, 12, 5,
	18, 0, 0, 0,
	time.UTC,
)

const culturalReplayShortlistLimit = 25

type replayCultureCase struct {
	ID       string
	Label    string
	WantType culture.Type
	Posts    []string
}

// These are synthetic observations inspired by the
// product acceptance examples. They are not collected
// social posts and do not establish actual popularity.
//
// In particular, the baby-name fixture contains no
// real account handles, identifying URLs or information
// identifying a child beyond the supplied topic label.
func culturalReplayCases() []replayCultureCase {
	return []replayCultureCase{
		{
			ID:       "fergie-sound",
			Label:    "Fergie sound",
			WantType: culture.ViralSound,

			Posts: []string{
				"Fergie sound remix videos are spreading #FergieSound",
				"Fergie sound remix videos inspired another edit #FergieSound",
				"Fergie sound remix videos appear in creator posts #FergieSound",
				"Fergie sound remix videos feature new dances #FergieSound",
				"Fergie sound remix videos reuse the original audio #FergieSound",
				"Fergie sound remix videos inspired my recording #FergieSound",
			},
		},
		{
			ID:       "pink-sweater",
			Label:    "Pink sweater crash out lady memes",
			WantType: culture.Meme,

			Posts: []string{
				"Pink sweater crash out lady memes keep spreading #PinkSweater",
				"Pink sweater crash out lady memes inspired another caption #PinkSweater",
				"Pink sweater crash out lady memes became reaction images #PinkSweater",
				"Pink sweater crash out lady memes appear in group chats #PinkSweater",
				"Pink sweater crash out lady memes have another format #PinkSweater",
				"Pink sweater crash out lady memes inspired new edits #PinkSweater",
			},
		},
		{
			ID:       "wrenleigh",
			Label:    "Wrenleigh baby naming viral moment",
			WantType: culture.ViralMoment,

			Posts: []string{
				"Wrenleigh baby naming viral moment prompted discussion #Wrenleigh",
				"Wrenleigh baby naming viral moment spread through videos #Wrenleigh",
				"Wrenleigh baby naming viral moment inspired naming debates #Wrenleigh",
				"Wrenleigh baby naming viral moment appeared in commentary #Wrenleigh",
				"Wrenleigh baby naming viral moment drew public reactions #Wrenleigh",
				"Wrenleigh baby naming viral moment started an online conversation #Wrenleigh",
			},
		},
		{
			ID:       "wrapped-twin",
			Label:    "Spotify Wrapped twin",
			WantType: culture.Participatory,

			Posts: []string{
				"Spotify Wrapped twin challenge matching begins #WrappedTwin",
				"Spotify Wrapped twin challenge matching continues #WrappedTwin",
				"Spotify Wrapped twin challenge matching inspired friends #WrappedTwin",
				"Spotify Wrapped twin challenge matching compares artists #WrappedTwin",
				"Spotify Wrapped twin challenge matching found similar listeners #WrappedTwin",
				"Spotify Wrapped twin challenge matching reached my timeline #WrappedTwin",
			},
		},
		{
			ID:       "vlogmas",
			Label:    "Vlogmas",
			WantType: culture.Seasonal,

			Posts: []string{
				"Vlogmas December daily creator videos begin #Vlogmas",
				"Vlogmas December daily creator videos include baking #Vlogmas",
				"Vlogmas December daily creator videos feature decorating #Vlogmas",
				"Vlogmas December daily creator videos share morning routines #Vlogmas",
				"Vlogmas December daily creator videos include shopping #Vlogmas",
				"Vlogmas December daily creator videos capture family traditions #Vlogmas",
			},
		},
	}
}

func culturalReplaySignal(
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

		Author:   actor,
		AuthorID: actor,

		Text: text,

		PublishedAt: culturalReplayNow.
			Add(-age).
			Format(time.RFC3339Nano),
	}
}

func replayCultureSignals() []model.Signal {
	values := make(
		[]model.Signal,
		0,
		40,
	)

	for _, fixture := range culturalReplayCases() {
		for index, text := range fixture.Posts {
			values = append(
				values,
				culturalReplaySignal(
					fmt.Sprintf(
						"replay:%s:%d",
						fixture.ID,
						index,
					),

					fmt.Sprintf(
						"did:plc:fixture-%s-%d",
						fixture.ID,
						index,
					),

					text,

					time.Duration(
						index+1,
					)*time.Minute,
				),
			)
		}

		// One older observation provides a nonzero
		// previous-window comparison for the shared
		// hashtag.
		values = append(
			values,
			culturalReplaySignal(
				"replay:"+fixture.ID+":previous",
				"did:plc:fixture-"+fixture.ID+"-previous",
				fixture.Posts[0]+
					" Earlier discussion.",
				18*time.Minute,
			),
		)
	}

	return values
}

type replayNewsCase struct {
	ID    string
	Title string
}

func culturalReplayNewsCases() []replayNewsCase {
	return []replayNewsCase{
		{
			"postgresql",
			"PostgreSQL database introduces improved query indexes",
		},
		{
			"satellite",
			"Orbital satellite mission reaches deployment milestone",
		},
		{
			"railway",
			"Regional railway expansion receives infrastructure funding",
		},
		{
			"climate",
			"Ocean temperature measurements reveal changing currents",
		},
		{
			"security",
			"Cryptographic library patches authentication vulnerability",
		},
		{
			"energy",
			"Geothermal energy project begins electricity generation",
		},
		{
			"education",
			"University research fellowship expands laboratory access",
		},
		{
			"healthcare",
			"Hospital introduces improved patient scheduling software",
		},
		{
			"robotics",
			"Industrial robotics manufacturer announces warehouse automation",
		},
		{
			"housing",
			"Municipal housing proposal receives planning approval",
		},
		{
			"agriculture",
			"Agricultural irrigation trials reduce freshwater consumption",
		},
		{
			"astronomy",
			"Astronomers discover distant planetary atmosphere signatures",
		},
		{
			"transport",
			"Electric bus manufacturer opens regional assembly factory",
		},
		{
			"materials",
			"Researchers develop recyclable composite construction materials",
		},
		{
			"wildlife",
			"Wildlife conservation survey tracks migratory bird populations",
		},
		{
			"finance",
			"Financial regulators publish banking liquidity guidance",
		},
		{
			"semiconductor",
			"Semiconductor fabrication facility completes equipment installation",
		},
		{
			"weather",
			"Meteorologists monitor approaching winter precipitation system",
		},
		{
			"court",
			"Appeals court issues contract interpretation ruling",
		},
		{
			"museum",
			"National museum restores historic maritime artifacts",
		},
		{
			"batteries",
			"Battery researchers demonstrate improved electrode durability",
		},
		{
			"networking",
			"Networking protocol improves packet routing efficiency",
		},
		{
			"pharmacy",
			"Pharmacy distribution center expands medication inventory",
		},
		{
			"manufacturing",
			"Manufacturing consortium releases industrial measurement standards",
		},
		{
			"libraries",
			"Public library system extends community literacy programs",
		},
	}
}

func replayNewsSignals() []model.Signal {
	cases := culturalReplayNewsCases()

	values := make(
		[]model.Signal,
		0,
		len(cases)*2,
	)

	for _, fixture := range cases {
		for publisher := 0; publisher < 2; publisher++ {
			domain := fmt.Sprintf(
				"%s-publisher-%d.example",
				fixture.ID,
				publisher,
			)

			link :=
				"https://" +
					domain +
					"/story"

			values = append(
				values,
				model.Signal{
					ID: fmt.Sprintf(
						"replay:news:%s:%d",
						fixture.ID,
						publisher,
					),

					Source: model.Source{
						Name:   domain,
						Domain: domain,
						URL:    link,
					},

					DiscoveryChannel: "rss",

					Title: fixture.Title,

					ClusterText: fixture.Title,

					Text: fixture.Title,

					URL: link,

					PublishedAt: culturalReplayNow.
						Add(-5 * time.Minute).
						Format(time.RFC3339),
				},
			)
		}
	}

	return values
}

func replayNegativeSignals() []model.Signal {
	values := make(
		[]model.Signal,
		0,
		12,
	)

	// A coordinated copy-and-paste campaign.
	for i := 0; i < 8; i++ {
		values = append(
			values,
			culturalReplaySignal(
				fmt.Sprintf(
					"replay:spam:%d",
					i,
				),

				fmt.Sprintf(
					"did:plc:spam-%d",
					i,
				),

				"Unbelievable copied viral meme campaign #CopiedCampaign",

				time.Minute,
			),
		)
	}

	// Wikipedia-only evidence must not pass the
	// chart candidate gate.
	values = append(
		values,
		model.Signal{
			ID: "wikipedia:replay-context-only",

			Source: model.Source{
				Name:   "Wikipedia",
				Domain: "wikipedia.org",
			},

			DiscoveryChannel: "wikipedia",

			Title: "Ancient pottery catalog",

			ClusterText: "Ancient pottery catalog",

			PublishedAt: culturalReplayNow.
				Format(time.RFC3339),

			Engagement: model.Engagement{
				Score: 100000,
			},
		},
	)

	// Low-information social reactions must not
	// become independent trend evidence.
	values = append(
		values,
		culturalReplaySignal(
			"replay:noise:1",
			"did:plc:noise-one",
			"wow yes lol",
			time.Minute,
		),
	)

	return values
}

func culturalReplayCorpus() []model.Signal {
	values := replayCultureSignals()

	values = append(
		values,
		replayNewsSignals()...,
	)

	values = append(
		values,
		replayNegativeSignals()...,
	)

	return values
}

func runCulturalReplay(
	t *testing.T,
	values []model.Signal,
) []engine.Cluster {
	t.Helper()

	// Match the deterministic deduplication stage used
	// by the production scanner.
	values = deduplicateSignals(values)

	filtered := filterDiscoveryNoiseAt(
		values,
		culturalReplayNow,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()

	clustered, err :=
		engine.ClusterSignalsV2Context(
			ctx,
			filtered.Signals,
			0.45,
		)

	if err != nil {
		t.Fatal(err)
	}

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

	return strongestClustersAt(
		candidates,
		culturalReplayShortlistLimit,
		culturalReplayNow,
	)
}

func replayFixtureMembership(
	cluster engine.Cluster,
	fixtureID string,
) int {
	prefix :=
		"replay:" +
			fixtureID +
			":"

	count := 0

	for _, signal := range cluster.Signals {
		if strings.HasPrefix(
			signal.ID,
			prefix,
		) {
			count++
		}
	}

	return count
}

func replayClusterIsNews(
	cluster engine.Cluster,
) bool {
	for _, signal := range cluster.Signals {
		if strings.HasPrefix(
			signal.ID,
			"replay:news:",
		) {
			return true
		}
	}

	return false
}

func TestCulturalReplayFiveExamplesReachShortlist(
	t *testing.T,
) {
	values := culturalReplayCorpus()

	shortlist := runCulturalReplay(
		t,
		values,
	)

	if len(shortlist) !=
		culturalReplayShortlistLimit {

		t.Fatalf(
			"shortlist=%d, want %d",
			len(shortlist),
			culturalReplayShortlistLimit,
		)
	}

	seenRanks := map[int]string{}

	for _, fixture := range culturalReplayCases() {
		foundRank := 0

		for index, cluster := range shortlist {
			members := replayFixtureMembership(
				cluster,
				fixture.ID,
			)

			if members <
				minCulturalRankingActors {
				continue
			}

			classification := culture.Classify(
				clusterName(cluster),
				independentEvidenceSignals(
					cluster.Signals,
				),
			)

			if classification.Primary !=
				fixture.WantType {

				t.Fatalf(
					"%s classified as %s, want %s",
					fixture.Label,
					classification.Primary,
					fixture.WantType,
				)
			}

			attention :=
				culturalAttentionForCluster(
					cluster,
					culturalReplayNow,
				)

			if culturalShortlistBonus(attention) == 0 {
				t.Fatalf(
					"%s has no qualifying participation: %+v",
					fixture.Label,
					attention,
				)
			}

			foundRank = index + 1

			if other, exists :=
				seenRanks[foundRank]; exists {

				t.Fatalf(
					"unrelated topics merged: %s and %s",
					other,
					fixture.Label,
				)
			}

			seenRanks[foundRank] =
				fixture.Label

			t.Logf(
				"rank=%d topic=%q category=%s members=%d actors=%d",
				foundRank,
				fixture.Label,
				classification.Primary,
				members,
				attention.SharedActors,
			)

			break
		}

		if foundRank == 0 {
			for index, cluster := range shortlist {
				t.Logf(
					"shortlist rank=%d key=%q name=%q signals=%d",
					index+1,
					cluster.Key,
					clusterName(cluster),
					len(cluster.Signals),
				)
			}

			t.Fatalf(
				"missing cultural replay topic: %s",
				fixture.Label,
			)
		}
	}

	if len(seenRanks) != 5 {
		t.Fatal(
			"five distinct cultural topics were not retained",
		)
	}
}

func TestCulturalReplayPreservesNewsAndTechnology(
	t *testing.T,
) {
	shortlist := runCulturalReplay(
		t,
		culturalReplayCorpus(),
	)

	newsCount := 0
	socialCount := 0

	for _, cluster := range shortlist {
		if replayClusterIsNews(cluster) {
			newsCount++
		}

		if singlePlatformCandidateBucket(
			cluster,
		) == "bluesky" {
			socialCount++
		}
	}

	if newsCount < 20 {
		t.Fatalf(
			"culture crowded out independent news/tech: %d",
			newsCount,
		)
	}

	if socialCount > 5 {
		t.Fatalf(
			"single-platform diversity budget exceeded: %d",
			socialCount,
		)
	}
}

func TestCulturalReplayNoWikipediaOnlyCandidate(
	t *testing.T,
) {
	shortlist := runCulturalReplay(
		t,
		culturalReplayCorpus(),
	)

	for _, cluster := range shortlist {
		allContextOnly := len(
			cluster.Signals,
		) > 0

		for _, signal := range cluster.Signals {
			if !contextOnlyCandidateSignal(
				signal,
			) {
				allContextOnly = false
				break
			}
		}

		if allContextOnly {
			t.Fatalf(
				"Wikipedia-only candidate admitted: %s",
				cluster.Key,
			)
		}
	}
}

func TestCulturalReplayCopiedCampaignNoParticipationBonus(
	t *testing.T,
) {
	values := replayNegativeSignals()

	var spam []model.Signal

	for _, signal := range values {
		if strings.HasPrefix(
			signal.ID,
			"replay:spam:",
		) {
			spam = append(
				spam,
				signal,
			)
		}
	}

	result := culturalAttentionForCluster(
		engine.Cluster{
			Key:     "copied-campaign",
			Signals: spam,
		},
		culturalReplayNow,
	)

	if culturalShortlistBonus(result) != 0 {
		t.Fatal(
			"copied campaign manufactured participation",
		)
	}
}

func TestCulturalReplayAttentionWindowDetectsGrowth(
	t *testing.T,
) {
	values := replayCultureSignals()

	report := socialattention.Analyze(
		values,
		culturalReplayNow,
	)

	if report.DroppedKeys != 0 ||
		report.DroppedActors != 0 {
		t.Fatalf(
			"small replay corpus saturated index: %+v",
			report,
		)
	}

	if len(report.Topics) == 0 {
		t.Fatal(
			"growing cultural activity was not detected",
		)
	}

	if len(report.Topics) >
		socialattention.MaxPromotedTopics {
		t.Fatal(
			"promotion budget exceeded",
		)
	}

	for _, topic := range report.Topics {
		if topic.CurrentActors <
			socialattention.MinCurrentActors {

			t.Fatal(
				"insufficient independent actors promoted",
			)
		}

		if topic.Acceleration <= 0 {
			t.Fatal(
				"non-growing topic promoted",
			)
		}
	}
}

func replayShortlistKeys(
	values []engine.Cluster,
) []string {
	out := make(
		[]string,
		0,
		len(values),
	)

	for _, cluster := range values {
		out = append(
			out,
			cluster.Key,
		)
	}

	return out
}

func TestCulturalReplayDeterministic(
	t *testing.T,
) {
	first := runCulturalReplay(
		t,
		culturalReplayCorpus(),
	)

	second := runCulturalReplay(
		t,
		culturalReplayCorpus(),
	)

	if !reflect.DeepEqual(
		replayShortlistKeys(first),
		replayShortlistKeys(second),
	) {
		t.Fatalf(
			"non-deterministic ranking:\nfirst=%v\nsecond=%v",
			replayShortlistKeys(first),
			replayShortlistKeys(second),
		)
	}
}

func TestCulturalReplayInputOrderDoesNotChangeRanking(
	t *testing.T,
) {
	values := culturalReplayCorpus()

	first := runCulturalReplay(
		t,
		values,
	)

	reversed := append(
		[]model.Signal(nil),
		values...,
	)

	for left, right := 0, len(reversed)-1; left < right; left, right = left+1, right-1 {

		reversed[left], reversed[right] =
			reversed[right], reversed[left]
	}

	second := runCulturalReplay(
		t,
		reversed,
	)

	if !reflect.DeepEqual(
		replayShortlistKeys(first),
		replayShortlistKeys(second),
	) {
		t.Fatalf(
			"input ordering changed replay:\nfirst=%v\nsecond=%v",
			replayShortlistKeys(first),
			replayShortlistKeys(second),
		)
	}
}

func TestCulturalReplayClassificationCoverage(
	t *testing.T,
) {
	for _, fixture := range culturalReplayCases() {
		t.Run(fixture.ID, func(t *testing.T) {
			var values []model.Signal

			for index, text := range fixture.Posts {
				values = append(
					values,
					culturalReplaySignal(
						fmt.Sprintf(
							"replay:%s:%d",
							fixture.ID,
							index,
						),

						fmt.Sprintf(
							"did:plc:fixture-%s-%d",
							fixture.ID,
							index,
						),

						text,
						time.Minute,
					),
				)
			}

			result := culture.Classify(
				fixture.Label,
				values,
			)

			if result.Primary !=
				fixture.WantType {

				t.Fatalf(
					"got %s, want %s",
					result.Primary,
					fixture.WantType,
				)
			}
		})
	}
}

func TestCulturalReplayDoesNotInjectEngagement(
	t *testing.T,
) {
	shortlist := runCulturalReplay(
		t,
		culturalReplayCorpus(),
	)

	for _, cluster := range shortlist {
		for _, signal := range cluster.Signals {
			if !isCulturalSocial(signal) {
				continue
			}

			if signal.Engagement.Score != 0 ||
				signal.Engagement.Likes != 0 ||
				signal.Engagement.Reposts != 0 ||
				signal.Engagement.Replies != 0 ||
				signal.Engagement.Quotes != 0 {

				t.Fatal(
					"synthetic engagement injected into replay",
				)
			}
		}
	}
}

func BenchmarkCulturalReplayShortlist(
	b *testing.B,
) {
	ctx := context.Background()

	filtered := filterDiscoveryNoiseAt(
		deduplicateSignals(
			culturalReplayCorpus(),
		),
		culturalReplayNow,
	)

	clustered, err :=
		engine.ClusterSignalsV2Context(
			ctx,
			filtered.Signals,
			0.45,
		)

	if err != nil {
		b.Fatal(err)
	}

	var candidates []engine.Cluster

	for _, cluster := range clustered {
		if chartCandidateCluster(cluster) {
			candidates = append(
				candidates,
				cluster,
			)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = strongestClustersAt(
			candidates,
			culturalReplayShortlistLimit,
			culturalReplayNow,
		)
	}
}
