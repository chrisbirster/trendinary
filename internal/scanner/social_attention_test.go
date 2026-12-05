package scanner

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/model"
)

var socialTestNow = time.Date(
	2026, 12, 5,
	18, 0, 0, 0,
	time.UTC,
)

func attentionPost(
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
		},
		Author:           actor,
		AuthorID:         actor,
		DiscoveryChannel: "bluesky",
		Text:             text,
		PublishedAt: socialTestNow.Add(-age).
			Format(time.RFC3339Nano),
	}
}

func TestSocialAttentionSurvivesExistingDomainFloodLimit(
	t *testing.T,
) {
	values := make(
		[]model.Signal,
		0,
		70,
	)

	// These posts would previously consume the entire
	// Bluesky domain allowance before cultural evidence.
	for i := 0; i < 60; i++ {
		values = append(
			values,
			attentionPost(
				fmt.Sprintf("background-%d", i),
				fmt.Sprintf("did:plc:background%d", i),
				fmt.Sprintf(
					"Unrelated background observation about project %d",
					i,
				),
				35*time.Minute,
			),
		)
	}

	culture := []string{
		"Spotify Wrapped twin discovery was incredible",
		"Spotify Wrapped twin challenge finally worked",
		"Spotify Wrapped twin matching is wonderful",
		"Spotify Wrapped twin search became exciting",
		"Spotify Wrapped twin discussion keeps growing",
	}

	for i, text := range culture {
		values = append(
			values,
			attentionPost(
				fmt.Sprintf("culture-%d", i),
				fmt.Sprintf("did:plc:culture%d", i),
				text,
				time.Minute,
			),
		)
	}

	result := filterDiscoveryNoiseAt(
		values,
		socialTestNow,
	)

	if len(result.Signals) != 60 {
		t.Fatalf(
			"domain cap changed: got %d, want 60",
			len(result.Signals),
		)
	}

	cultureCount := 0

	for _, signal := range result.Signals {
		if strings.HasPrefix(
			signal.ID,
			"culture-",
		) {
			cultureCount++
		}
	}

	if cultureCount != len(culture) {
		t.Fatalf(
			"social attention evidence lost: got %d, want %d",
			cultureCount,
			len(culture),
		)
	}
}

func TestSocialAttentionDoesNotDisplaceOtherPublishers(
	t *testing.T,
) {
	var values []model.Signal

	for i := 0; i < 100; i++ {
		values = append(
			values,
			attentionPost(
				fmt.Sprintf("social-%d", i),
				fmt.Sprintf("did:plc:actor%d", i),
				fmt.Sprintf(
					"Vlogmas creator episode number %d #Vlogmas",
					i,
				),
				time.Minute,
			),
		)
	}

	for i := 0; i < 20; i++ {
		values = append(
			values,
			model.Signal{
				ID: fmt.Sprintf(
					"news-%d",
					i,
				),
				Title: fmt.Sprintf(
					"Independent news report %d",
					i,
				),
				Source: model.Source{
					Name: fmt.Sprintf(
						"Publisher %d",
						i,
					),
					Domain: fmt.Sprintf(
						"publisher%d.example",
						i,
					),
				},
			},
		)
	}

	result := filterDiscoveryNoiseAt(
		values,
		socialTestNow,
	)

	newsCount := 0
	socialCount := 0

	for _, signal := range result.Signals {
		if strings.HasPrefix(
			signal.ID,
			"news-",
		) {
			newsCount++
		}

		if signal.Source.Domain == "bsky.app" {
			socialCount++
		}
	}

	if newsCount != 20 {
		t.Fatalf(
			"independent news evidence displaced: %d",
			newsCount,
		)
	}

	if socialCount > 60 {
		t.Fatalf(
			"social flood budget exceeded: %d",
			socialCount,
		)
	}
}

func TestSocialAttentionDoesNotBypassActorFloodLimit(
	t *testing.T,
) {
	var values []model.Signal

	for i := 0; i < 100; i++ {
		values = append(
			values,
			attentionPost(
				fmt.Sprintf("post-%d", i),
				"did:plc:one",
				fmt.Sprintf(
					"Original Vlogmas creator update number %d",
					i,
				),
				time.Minute,
			),
		)
	}

	result := filterDiscoveryNoiseAt(
		values,
		socialTestNow,
	)

	if len(result.Signals) > 8 {
		t.Fatalf(
			"actor flood limit bypassed: %d",
			len(result.Signals),
		)
	}
}

func TestSocialAttentionDoesNotBypassRepeatedTextLimit(
	t *testing.T,
) {
	var values []model.Signal

	for i := 0; i < 30; i++ {
		values = append(
			values,
			attentionPost(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:actor%d", i),
				"Watch this original viral sound #Vlogmas",
				time.Minute,
			),
		)
	}

	result := filterDiscoveryNoiseAt(
		values,
		socialTestNow,
	)

	if len(result.Signals) > 3 {
		t.Fatalf(
			"repeated-text controls bypassed: %d",
			len(result.Signals),
		)
	}
}

func TestSocialAttentionDoesNotBypassLowInformationGate(
	t *testing.T,
) {
	texts := []string{
		"wow #Vlogmas",
		"yes #Vlogmas",
		"okay #Vlogmas",
		"nice #Vlogmas",
	}

	var values []model.Signal

	for i, text := range texts {
		values = append(
			values,
			attentionPost(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:actor%d", i),
				text,
				time.Minute,
			),
		)
	}

	result := filterDiscoveryNoiseAt(
		values,
		socialTestNow,
	)

	if len(result.Signals) != 0 {
		t.Fatalf(
			"low-information posts admitted: %+v",
			result.Signals,
		)
	}
}

func TestSocialAttentionCanReachExistingClustering(
	t *testing.T,
) {
	var values []model.Signal

	for i := 0; i < 60; i++ {
		values = append(
			values,
			attentionPost(
				fmt.Sprintf("background-%d", i),
				fmt.Sprintf("did:plc:bg%d", i),
				fmt.Sprintf(
					"Unrelated development observation number %d",
					i,
				),
				35*time.Minute,
			),
		)
	}

	texts := []string{
		"Spotify Wrapped twin challenge matching begins",
		"Spotify Wrapped twin challenge matching continues",
		"Spotify Wrapped twin challenge matching spreads",
		"Spotify Wrapped twin challenge matching grows",
	}

	for i, text := range texts {
		values = append(
			values,
			attentionPost(
				fmt.Sprintf("culture-%d", i),
				fmt.Sprintf("did:plc:culture%d", i),
				text,
				time.Minute,
			),
		)
	}

	filtered := filterDiscoveryNoiseAt(
		values,
		socialTestNow,
	)

	clusters := engine.ClusterSignals(
		filtered.Signals,
		0.45,
	)

	found := false

	for _, cluster := range clusters {
		culturalSignals := 0

		for _, signal := range cluster.Signals {
			if strings.HasPrefix(
				signal.ID,
				"culture-",
			) {
				culturalSignals++
			}
		}

		if culturalSignals >= 2 &&
			chartCandidateCluster(cluster) {
			found = true
			break
		}
	}

	if !found {
		t.Fatal(
			"accelerating cultural evidence failed to reach clustering",
		)
	}
}

func TestSinglePlatformShortlistBudgetIsPreserved(
	t *testing.T,
) {
	var clusters []engine.Cluster

	for i := 0; i < 20; i++ {
		var signals []model.Signal

		for j := 0; j < 8; j++ {
			signal := attentionPost(
				fmt.Sprintf(
					"social-%d-%d",
					i,
					j,
				),
				fmt.Sprintf(
					"did:plc:actor%d-%d",
					i,
					j,
				),
				fmt.Sprintf(
					"Social cultural event %d observation %d",
					i,
					j,
				),
				time.Minute,
			)

			signal.Engagement.Likes = 500

			signals = append(
				signals,
				signal,
			)
		}

		clusters = append(
			clusters,
			engine.Cluster{
				Key: fmt.Sprintf(
					"social-%d",
					i,
				),
				Signals: signals,
			},
		)
	}

	for i := 0; i < 25; i++ {
		clusters = append(
			clusters,
			engine.Cluster{
				Key: fmt.Sprintf(
					"news-%d",
					i,
				),
				Signals: []model.Signal{
					{
						ID: fmt.Sprintf(
							"news-signal-%d",
							i,
						),
						Title: fmt.Sprintf(
							"Independent news event %d",
							i,
						),
						Source: model.Source{
							Name: fmt.Sprintf(
								"Publisher %d",
								i,
							),
							Domain: fmt.Sprintf(
								"publisher%d.example",
								i,
							),
						},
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
			"shortlist len = %d, want 25",
			len(selected),
		)
	}

	socialCount := 0

	for _, cluster := range selected {
		if singlePlatformCandidateBucket(
			cluster,
		) == "bluesky" {
			socialCount++
		}
	}

	if socialCount > 5 {
		t.Fatalf(
			"social candidates crowded shortlist: %d",
			socialCount,
		)
	}

	if socialCount == 0 {
		t.Fatal(
			"strong cultural candidates could not reach shortlist",
		)
	}
}

func TestSocialShortlistBackfillsWhenAlternativesAreSparse(
	t *testing.T,
) {
	var clusters []engine.Cluster

	for i := 0; i < 30; i++ {
		clusters = append(
			clusters,
			engine.Cluster{
				Key: fmt.Sprintf(
					"social-%d",
					i,
				),
				Signals: []model.Signal{
					attentionPost(
						fmt.Sprintf(
							"signal-%d",
							i,
						),
						fmt.Sprintf(
							"did:plc:actor%d",
							i,
						),
						fmt.Sprintf(
							"Independent cultural event number %d",
							i,
						),
						time.Minute,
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
			"platform cap prevented backfill: %d",
			len(selected),
		)
	}
}
