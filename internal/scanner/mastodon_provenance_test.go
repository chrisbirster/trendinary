package scanner

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/model"
)

func mastodonProvenanceSignal(
	id string,
	actor string,
	text string,
) model.Signal {
	return model.Signal{
		ID: id,

		Source: model.Source{
			Name:   "Mastodon",
			Domain: "mastodon",
			URL:    "https://mastodon.social",
		},

		DiscoveryChannel: "mastodon",
		AuthorID:         actor,
		Text:             text,
		ClusterText:      text,
	}
}

func TestMastodonOwnPlatform(t *testing.T) {
	signal := mastodonProvenanceSignal(
		"mastodon-status:one",
		"https://mastodon.social/@alice",
		"Vlogmas creator videos continue throughout December",
	)

	key, label := signalPlatform(signal)

	if key != "mastodon" {
		t.Fatalf(
			"platform=%q, want mastodon",
			key,
		)
	}

	if label != "Mastodon" {
		t.Fatalf(
			"label=%q, want Mastodon",
			label,
		)
	}
}

func TestMastodonPlatformRecognizedByChannel(
	t *testing.T,
) {
	signal := model.Signal{
		DiscoveryChannel: " MASTODON ",

		Source: model.Source{
			Domain: "example.social",
		},
	}

	key, _ := signalPlatform(signal)

	if key != "mastodon" {
		t.Fatalf(
			"platform=%q, want mastodon",
			key,
		)
	}
}

func TestMastodonPlatformRecognizedByDomain(
	t *testing.T,
) {
	signal := model.Signal{
		Source: model.Source{
			Domain: "mastodon",
		},
	}

	key, _ := signalPlatform(signal)

	if key != "mastodon" {
		t.Fatalf(
			"platform=%q, want mastodon",
			key,
		)
	}
}

func TestMastodonRSSDoesNotBecomeSocialPlatform(
	t *testing.T,
) {
	signal := model.Signal{
		DiscoveryChannel: "rss",

		Source: model.Source{
			Domain: "blog.joinmastodon.org",
		},
	}

	key, _ := signalPlatform(signal)

	if key != "web" {
		t.Fatalf(
			"ordinary RSS assigned platform %q",
			key,
		)
	}
}

func TestMastodonInstancesSharePlatform(
	t *testing.T,
) {
	first := mastodonProvenanceSignal(
		"mastodon-status:first",
		"https://mastodon.social/@alice",
		"Spotify Wrapped twin matching continues",
	)

	second := mastodonProvenanceSignal(
		"mastodon-status:second",
		"https://mastodon.online/@bob",
		"Spotify Wrapped twin participants compare artists",
	)

	second.Source.URL =
		"https://mastodon.online"

	got := provenanceSummary(
		[]model.Signal{
			first,
			second,
		},
	)

	if got.PlatformCount != 1 {
		t.Fatalf(
			"platform count=%d, want 1",
			got.PlatformCount,
		)
	}

	if got.PublisherCount != 2 {
		t.Fatalf(
			"publisher count=%d, want 2",
			got.PublisherCount,
		)
	}

	if !reflect.DeepEqual(
		got.Platforms,
		[]string{"Mastodon"},
	) {
		t.Fatalf(
			"unexpected platforms: %v",
			got.Platforms,
		)
	}
}

func TestMastodonAggregateEndpointsDoNotInventPublishers(
	t *testing.T,
) {
	tag := mastodonProvenanceSignal(
		"mastodon-tag:one",
		"",
		"Instance-reported daily hashtag activity: 500 uses, 400 accounts.",
	)

	tag.Title = "#vlogmas"

	link := mastodonProvenanceSignal(
		"mastodon-link:one",
		"",
		"Instance-reported daily link activity: 900 uses, 800 accounts.",
	)

	link.Title = "December creator videos"

	got := provenanceSummary(
		[]model.Signal{
			tag,
			link,
		},
	)

	if got.PublisherCount != 0 {
		t.Fatalf(
			"aggregate counts manufactured %d publishers",
			got.PublisherCount,
		)
	}

	if got.PlatformCount != 1 {
		t.Fatalf(
			"platform count=%d, want 1",
			got.PlatformCount,
		)
	}

	if tier := confidenceTier(got, 0.99); tier != "EMERGING" {
		t.Fatalf(
			"aggregate evidence manufactured confidence tier %s",
			tier,
		)
	}
}

func TestMastodonDisplayNameIsNotIndependentIdentity(
	t *testing.T,
) {
	signal := mastodonProvenanceSignal(
		"mastodon-status:one",
		"",
		"Another creator video appeared during Vlogmas",
	)

	signal.Author = "Anonymous creator"

	key, _ := signalPublisher(signal)

	if key != "" {
		t.Fatal(
			"display name became independent publisher",
		)
	}
}

func TestMastodonRepeatedAccountCountsOnce(
	t *testing.T,
) {
	first := mastodonProvenanceSignal(
		"mastodon-status:one",
		"https://mastodon.social/@alice",
		"Vlogmas creator recording begins",
	)

	second := mastodonProvenanceSignal(
		"mastodon-status:two",
		"https://mastodon.social/@alice",
		"Another Vlogmas creator recording continues",
	)

	got := provenanceSummary(
		[]model.Signal{
			first,
			second,
		},
	)

	if got.PublisherCount != 1 {
		t.Fatalf(
			"repeated account counted %d times",
			got.PublisherCount,
		)
	}
}

func TestMastodonFederatedCopiesDeduplicate(
	t *testing.T,
) {
	first := mastodonProvenanceSignal(
		"mastodon-status:canonical",
		"https://origin.social/@alice",
		"Vlogmas videos are back again",
	)

	second := first

	second.Source.URL =
		"https://mastodon.online"

	values := independentEvidenceSignals(
		[]model.Signal{
			first,
			second,
		},
	)

	if len(values) != 1 {
		t.Fatalf(
			"federated copies counted as %d signals",
			len(values),
		)
	}
}

func TestMastodonDifferentAggregateTopicsRemainDistinct(
	t *testing.T,
) {
	first := mastodonProvenanceSignal(
		"mastodon-tag:vlogmas",
		"",
		"Instance-reported daily hashtag activity: 1000 uses, 700 accounts.",
	)

	first.Title = "#vlogmas"

	second := mastodonProvenanceSignal(
		"mastodon-tag:music",
		"",
		first.Text,
	)

	second.Title = "#music"

	values := independentEvidenceSignals(
		[]model.Signal{
			first,
			second,
		},
	)

	if len(values) != 2 {
		t.Fatal(
			"unrelated topics collapsed because their counters matched",
		)
	}
}

func TestMastodonAndBlueskyAreDistinctPlatforms(
	t *testing.T,
) {
	mastodon := mastodonProvenanceSignal(
		"mastodon-status:one",
		"https://mastodon.social/@alice",
		"Vlogmas creator videos continue throughout December",
	)

	bluesky := model.Signal{
		ID: "bluesky:one",

		Source: model.Source{
			Name:   "Bluesky",
			Domain: "bsky.app",
		},

		DiscoveryChannel: "bluesky",
		AuthorID:         "did:plc:test",
		Text:             "Another Vlogmas recording begins today",
	}

	got := provenanceSummary(
		[]model.Signal{
			mastodon,
			bluesky,
		},
	)

	if got.PlatformCount != 2 {
		t.Fatalf(
			"platform count=%d, want 2",
			got.PlatformCount,
		)
	}

	if !reflect.DeepEqual(
		got.Platforms,
		[]string{
			"Bluesky",
			"Mastodon",
		},
	) {
		t.Fatalf(
			"unexpected platforms: %v",
			got.Platforms,
		)
	}
}

func TestMastodonLowInformationStatusRejected(
	t *testing.T,
) {
	signal := mastodonProvenanceSignal(
		"mastodon-status:one",
		"https://mastodon.social/@alice",
		"yes lol okay",
	)

	if !isLowInformationSocial(signal) {
		t.Fatal(
			"low-information Mastodon reaction admitted",
		)
	}
}

func TestMastodonAggregateNotTreatedAsReaction(
	t *testing.T,
) {
	signal := mastodonProvenanceSignal(
		"mastodon-tag:one",
		"",
		"100 accounts",
	)

	signal.Title = "#vlogmas"

	if isLowInformationSocial(signal) {
		t.Fatal(
			"aggregate trend observation treated as reaction",
		)
	}
}

func TestMastodonSinglePlatformBucket(
	t *testing.T,
) {
	cluster := engine.Cluster{
		Key: "vlogmas",

		Signals: []model.Signal{
			mastodonProvenanceSignal(
				"mastodon-status:one",
				"https://mastodon.social/@alice",
				"Vlogmas creator videos continue throughout December",
			),
		},
	}

	got := singlePlatformCandidateBucket(
		cluster,
	)

	if got != "mastodon" {
		t.Fatalf(
			"single-platform bucket=%q, want mastodon",
			got,
		)
	}
}

func TestMastodonShortlistDiversityProtection(
	t *testing.T,
) {
	var clusters []engine.Cluster

	for i := 0; i < 20; i++ {
		signal := mastodonProvenanceSignal(
			fmt.Sprintf(
				"mastodon-status:%d",
				i,
			),

			fmt.Sprintf(
				"https://mastodon.social/@actor%d",
				i,
			),

			fmt.Sprintf(
				"Independent creator discussion about cultural topic %d",
				i,
			),
		)

		// Synthetic engagement only exercises the
		// diversity cap against highly ranked inputs.
		// The production adapter does not set this.
		signal.Engagement.Score = 100000

		clusters = append(
			clusters,
			engine.Cluster{
				Key: fmt.Sprintf(
					"mastodon-%d",
					i,
				),

				Signals: []model.Signal{
					signal,
				},
			},
		)
	}

	for i := 0; i < 25; i++ {
		domain := fmt.Sprintf(
			"publisher%d.example",
			i,
		)

		clusters = append(
			clusters,
			engine.Cluster{
				Key: fmt.Sprintf(
					"web-%d",
					i,
				),

				Signals: []model.Signal{
					{
						ID: fmt.Sprintf(
							"rss:%d",
							i,
						),

						Source: model.Source{
							Name:   domain,
							Domain: domain,
						},

						DiscoveryChannel: "rss",

						Title: fmt.Sprintf(
							"Independent news report %d",
							i,
						),
					},
				},
			},
		)
	}

	selected := strongestClusters(
		clusters,
		25,
	)

	if len(selected) != 25 {
		t.Fatalf(
			"shortlist=%d, want 25",
			len(selected),
		)
	}

	mastodonCount := 0

	for _, cluster := range selected {
		if singlePlatformCandidateBucket(
			cluster,
		) == "mastodon" {
			mastodonCount++
		}
	}

	if mastodonCount != 5 {
		t.Fatalf(
			"Mastodon count=%d, want 5 under existing diversity allowance",
			mastodonCount,
		)
	}
}

func TestMastodonShortlistAllowsSparseBackfill(
	t *testing.T,
) {
	var clusters []engine.Cluster

	for i := 0; i < 30; i++ {
		clusters = append(
			clusters,
			engine.Cluster{
				Key: fmt.Sprintf(
					"mastodon-%d",
					i,
				),

				Signals: []model.Signal{
					mastodonProvenanceSignal(
						fmt.Sprintf(
							"mastodon-status:%d",
							i,
						),

						fmt.Sprintf(
							"https://mastodon.social/@actor%d",
							i,
						),

						"Independent creator discussion about December videos",
					),
				},
			},
		)
	}

	selected := strongestClusters(
		clusters,
		25,
	)

	if len(selected) != 25 {
		t.Fatalf(
			"sparse backfill returned %d candidates",
			len(selected),
		)
	}
}
