package socialattention

import (
	"fmt"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/model"
)

var testNow = time.Date(
	2026, 12, 5,
	18, 0, 0, 0,
	time.UTC,
)

func socialPost(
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
		PublishedAt: testNow.Add(-age).
			Format(time.RFC3339Nano),
	}
}

func findTopic(
	report Report,
	kind Kind,
	value string,
) (Topic, bool) {
	for _, topic := range report.Topics {
		if topic.Key.Kind == kind &&
			topic.Key.Value == value {
			return topic, true
		}
	}

	return Topic{}, false
}

func growingVlogmasPosts() []model.Signal {
	return []model.Signal{
		socialPost(
			"old-1",
			"did:plc:old",
			"First December creator plans #Vlogmas",
			18*time.Minute,
		),
		socialPost(
			"new-1",
			"did:plc:a",
			"Morning coffee filming #Vlogmas",
			time.Minute,
		),
		socialPost(
			"new-2",
			"did:plc:b",
			"Holiday creator uploads #Vlogmas",
			2*time.Minute,
		),
		socialPost(
			"new-3",
			"did:plc:c",
			"Editing December episodes #Vlogmas",
			3*time.Minute,
		),
		socialPost(
			"new-4",
			"did:plc:d",
			"Daily winter family videos #Vlogmas",
			4*time.Minute,
		),
	}
}

func TestAnalyzeFindsGrowingHashtag(t *testing.T) {
	report := Analyze(
		growingVlogmasPosts(),
		testNow,
	)

	topic, ok := findTopic(
		report,
		KindHashtag,
		"vlogmas",
	)

	if !ok {
		t.Fatalf(
			"growing hashtag missed: %+v",
			report,
		)
	}

	if topic.CurrentActors != 4 ||
		topic.PreviousActors != 1 {
		t.Fatalf(
			"incorrect independent actor counts: %+v",
			topic,
		)
	}

	if topic.Acceleration != 2.5 {
		t.Fatalf(
			"acceleration = %v, want 2.5",
			topic.Acceleration,
		)
	}
}

func TestSingleActorCannotManufactureTrend(t *testing.T) {
	values := make(
		[]model.Signal,
		0,
		100,
	)

	for i := 0; i < 100; i++ {
		values = append(
			values,
			socialPost(
				fmt.Sprintf("post-%d", i),
				"did:plc:one",
				fmt.Sprintf(
					"My unique observation %d #Vlogmas",
					i,
				),
				time.Minute,
			),
		)
	}

	report := Analyze(
		values,
		testNow,
	)

	if len(report.Topics) != 0 {
		t.Fatalf(
			"one actor manufactured a trend: %+v",
			report.Topics,
		)
	}
}

func TestCopiedPostsDoNotManufactureIndependence(
	t *testing.T,
) {
	values := make(
		[]model.Signal,
		0,
		30,
	)

	for i := 0; i < 30; i++ {
		values = append(
			values,
			socialPost(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:%d", i),
				"Everyone watch this amazing #Vlogmas video",
				time.Minute,
			),
		)
	}

	report := Analyze(
		values,
		testNow,
	)

	if len(report.Topics) != 0 {
		t.Fatalf(
			"identical copied content manufactured trend: %+v",
			report.Topics,
		)
	}

	if report.DuplicateContent != 29 {
		t.Fatalf(
			"duplicate content = %d, want 29",
			report.DuplicateContent,
		)
	}
}

func TestDuplicatePostIDsAreCountedOnce(t *testing.T) {
	values := growingVlogmasPosts()

	values = append(
		values,
		values[1],
		values[1],
		values[1],
	)

	report := Analyze(
		values,
		testNow,
	)

	topic, ok := findTopic(
		report,
		KindHashtag,
		"vlogmas",
	)

	if !ok ||
		topic.CurrentActors != 4 {
		t.Fatalf(
			"duplicate post changed actor count: %+v",
			report,
		)
	}

	if report.DuplicatePosts != 3 {
		t.Fatalf(
			"duplicate posts = %d, want 3",
			report.DuplicatePosts,
		)
	}
}

func TestActorDeduplicatedAcrossBuckets(t *testing.T) {
	values := growingVlogmasPosts()

	values = append(
		values,
		socialPost(
			"extra-1",
			"did:plc:a",
			"Additional holiday upload #Vlogmas",
			9*time.Minute,
		),
		socialPost(
			"extra-2",
			"did:plc:a",
			"Another December filming update #Vlogmas",
			6*time.Minute,
		),
	)

	report := Analyze(values, testNow)

	topic, ok := findTopic(
		report,
		KindHashtag,
		"vlogmas",
	)

	if !ok ||
		topic.CurrentActors != 4 {
		t.Fatalf(
			"repeated actor inflated current window: %+v",
			report,
		)
	}
}

func TestSameActorMayAppearInBothComparisonWindows(
	t *testing.T,
) {
	values := growingVlogmasPosts()

	values = append(
		values,
		socialPost(
			"old-a",
			"did:plc:a",
			"Planning my older holiday project #Vlogmas",
			20*time.Minute,
		),
	)

	report := Analyze(values, testNow)

	topic, ok := findTopic(
		report,
		KindHashtag,
		"vlogmas",
	)

	if !ok ||
		topic.CurrentActors != 4 ||
		topic.PreviousActors != 2 {
		t.Fatalf(
			"comparison windows counted incorrectly: %+v",
			report,
		)
	}
}

func TestOldFutureAndUnparseableObservationsIgnored(
	t *testing.T,
) {
	values := growingVlogmasPosts()

	invalid := socialPost(
		"invalid",
		"did:plc:invalid",
		"Another creator update #Vlogmas",
		time.Minute,
	)

	invalid.PublishedAt = "not-a-timestamp"

	values = append(
		values,
		invalid,
		socialPost(
			"old",
			"did:plc:old2",
			"Old December creator update #Vlogmas",
			time.Hour,
		),
		socialPost(
			"future",
			"did:plc:future",
			"Future creator upload #Vlogmas",
			-time.Hour,
		),
	)

	report := Analyze(values, testNow)

	if report.Observations != 5 {
		t.Fatalf(
			"invalid observation admitted: %+v",
			report,
		)
	}
}

func TestMissingActorIDDoesNotManufactureIndependence(
	t *testing.T,
) {
	values := growingVlogmasPosts()

	for i := range values {
		values[i].AuthorID = ""
	}

	report := Analyze(values, testNow)

	if len(report.Topics) != 0 ||
		report.Observations != 0 {
		t.Fatalf(
			"unstable actor identity counted: %+v",
			report,
		)
	}
}

func TestStationaryAttentionDoesNotPromote(
	t *testing.T,
) {
	if got := Acceleration(5, 5); got != 0 {
		t.Fatalf(
			"stationary acceleration = %v",
			got,
		)
	}
}

func TestDecliningAttentionDoesNotPromote(
	t *testing.T,
) {
	if got := Acceleration(4, 10); got != 0 {
		t.Fatalf(
			"declining acceleration = %v",
			got,
		)
	}
}

func TestSmallSampleDoesNotPromote(t *testing.T) {
	if got := Acceleration(3, 0); got != 0 {
		t.Fatalf(
			"small sample acceleration = %v",
			got,
		)
	}
}

func TestAccelerationIsBounded(t *testing.T) {
	if got := Acceleration(1000, 0); got != 8 {
		t.Fatalf(
			"acceleration = %v, want bounded value 8",
			got,
		)
	}
}

func TestAnalyzeFindsParticipatoryPhrase(t *testing.T) {
	texts := []string{
		"Spotify Wrapped twin found at last",
		"Spotify Wrapped twin search begins",
		"Spotify Wrapped twin challenge sounds fun",
		"Spotify Wrapped twin matching is wonderful",
	}

	var values []model.Signal

	for i, text := range texts {
		values = append(
			values,
			socialPost(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:%d", i),
				text,
				time.Minute,
			),
		)
	}

	report := Analyze(values, testNow)

	topic, ok := findTopic(
		report,
		KindPhrase,
		"spotify wrapped twin",
	)

	if !ok {
		topic, ok = findTopic(
			report,
			KindPhrase,
			"spotify wrapped",
		)
	}

	if !ok || topic.CurrentActors != 4 {
		t.Fatalf(
			"participatory trend missed: %+v",
			report,
		)
	}
}

func TestAnalyzeFindsSharedPublicLink(t *testing.T) {
	texts := []string{
		"Excellent sound remix here",
		"Watching this viral performance",
		"Creator used the original audio",
		"Finally found the music video",
	}

	var values []model.Signal

	for i, text := range texts {
		values = append(
			values,
			socialPost(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:%d", i),
				text+
					" https://youtu.be/abc123",
				time.Minute,
			),
		)
	}

	report := Analyze(values, testNow)

	topic, ok := findTopic(
		report,
		KindLink,
		"youtube.com/watch?v=abc123",
	)

	if !ok || topic.CurrentActors != 4 {
		t.Fatalf(
			"shared media reference missed: %+v",
			report,
		)
	}
}

func TestAnalyzeIgnoresNonSocialSignals(t *testing.T) {
	values := growingVlogmasPosts()

	for i := range values {
		values[i].Source.Domain = "example.com"
		values[i].DiscoveryChannel = "rss"
	}

	report := Analyze(values, testNow)

	if report.Observations != 0 ||
		len(report.Topics) != 0 {
		t.Fatalf(
			"non-social evidence entered attention index: %+v",
			report,
		)
	}
}

func TestRepresentativeEvidenceIsBounded(t *testing.T) {
	var values []model.Signal

	for i := 0; i < 100; i++ {
		values = append(
			values,
			socialPost(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:%d", i),
				fmt.Sprintf(
					"December creator episode number %d #Vlogmas",
					i,
				),
				time.Minute,
			),
		)
	}

	report := Analyze(values, testNow)

	if len(report.Topics) > MaxPromotedTopics {
		t.Fatal(
			"topic promotion budget exceeded",
		)
	}

	for _, topic := range report.Topics {
		if len(topic.EvidenceIndexes) >
			MaxTopicObservations {
			t.Fatalf(
				"evidence budget exceeded: %+v",
				topic,
			)
		}
	}
}

func TestAnalyzeMemoryCardinalityBudgets(t *testing.T) {
	values := make(
		[]model.Signal,
		0,
		2000,
	)

	for i := 0; i < 2000; i++ {
		values = append(
			values,
			socialPost(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:%d", i),
				fmt.Sprintf(
					"alpha%d beta%d gamma%d delta%d epsilon%d "+
						"#tag%d #another%d",
					i, i, i, i, i, i, i,
				),
				time.Minute,
			),
		)
	}

	report := Analyze(values, testNow)

	if report.Observations > MaxObservations ||
		report.DistinctKeys > MaxAttentionKeys ||
		report.ActorAssociations > MaxActorAssociations ||
		len(report.Topics) > MaxPromotedTopics {
		t.Fatalf(
			"attention budget exceeded: %+v",
			report,
		)
	}
}

func TestSaturatedIndexDoesNotPromote(t *testing.T) {
	values := growingVlogmasPosts()

	for i := 0; i < MaxObservations-5; i++ {
		values = append(
			values,
			socialPost(
				fmt.Sprintf("unique-%d", i),
				fmt.Sprintf("did:plc:unique%d", i),
				fmt.Sprintf(
					"alpha%d beta%d gamma%d delta%d epsilon%d "+
						"#tag%d #another%d",
					i, i, i, i, i, i, i,
				),
				2*time.Minute,
			),
		)
	}

	report := Analyze(values, testNow)

	if report.DroppedKeys == 0 &&
		report.DroppedActors == 0 {
		t.Fatal(
			"fixture did not saturate attention index",
		)
	}

	if len(report.Topics) != 0 {
		t.Fatalf(
			"saturated index manufactured acceleration: %+v",
			report,
		)
	}
}

func TestPrioritizePreservesOriginalSignals(
	t *testing.T,
) {
	values := growingVlogmasPosts()

	news := model.Signal{
		ID:    "news-1",
		Title: "Important independent news",
		Source: model.Source{
			Name:   "Publisher",
			Domain: "news.example",
		},
	}

	values = append(
		[]model.Signal{news},
		values...,
	)

	report := Analyze(values, testNow)

	ordered := Prioritize(
		values,
		report,
	)

	if len(ordered) != len(values) {
		t.Fatal(
			"prioritization added or removed evidence",
		)
	}

	original := make(map[string]model.Signal)

	for _, value := range values {
		original[value.ID] = value
	}

	for _, value := range ordered {
		expected, ok := original[value.ID]

		if !ok {
			t.Fatalf(
				"synthetic or duplicate signal: %+v",
				value,
			)
		}

		if value.Text != expected.Text ||
			value.AuthorID != expected.AuthorID ||
			value.URL != expected.URL ||
			value.Engagement != expected.Engagement {
			t.Fatalf(
				"source evidence was mutated: %+v",
				value,
			)
		}

		delete(original, value.ID)
	}

	if len(original) != 0 {
		t.Fatal(
			"original evidence disappeared",
		)
	}

	if ordered[0].ID == news.ID {
		t.Fatal(
			"accelerating observations were not prioritized",
		)
	}
}

func BenchmarkAnalyze1500Observations(b *testing.B) {
	values := make(
		[]model.Signal,
		0,
		MaxObservations,
	)

	for i := 0; i < MaxObservations; i++ {
		values = append(
			values,
			socialPost(
				fmt.Sprintf("post-%d", i),
				fmt.Sprintf("did:plc:%d", i),
				fmt.Sprintf(
					"December creator video episode %d #Vlogmas",
					i,
				),
				time.Duration(i%20)*time.Minute,
			),
		)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = Analyze(values, testNow)
	}
}
