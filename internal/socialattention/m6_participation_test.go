package socialattention

import (
	"fmt"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/model"
)

func TestM6PlatformScopedParticipation(t *testing.T) {
	a := socialPost("mastodon-status:one", "account", "Distinct creator observation #Vlogmas", time.Minute)
	b := a
	b.DiscoveryChannel, b.Source.Domain = "mastodon", "mastodon"
	if ParticipationPostKey(a) == ParticipationPostKey(b) || ParticipationActorKey(a) == ParticipationActorKey(b) {
		t.Fatal("platform collision")
	}
	b.ID = "mastodon-tag:one"
	if ParticipationPostKey(b) != "" || ParticipationActorKey(b) != "" {
		t.Fatal("aggregate counted as participant")
	}
	a.AuthorID = " account "
	if ParticipationActorKey(a) != "" {
		t.Fatal("ambiguous actor accepted")
	}
	a.AuthorID = string([]byte{255})
	if ParticipationActorKey(a) != "" {
		t.Fatal("invalid UTF-8 actor accepted")
	}
}

func TestM6ObservationBudgetFailsClosed(t *testing.T) {
	values := growingVlogmasPosts()
	for i := 0; i < MaxObservations; i++ {
		values = append(values, socialPost(fmt.Sprintf("budget-%d", i), "same-account",
			"Repeated observation #Vlogmas", time.Minute))
	}
	got := Analyze(values, testNow)
	if !got.ObservationBudgetExceeded || len(got.Topics) != 0 {
		t.Fatalf("truncated comparison promoted: %+v", got)
	}
}

func TestM6ExactBudgetAndWindowEdges(t *testing.T) {
	values := make([]model.Signal, 0, MaxObservations)
	for i := 0; i < MaxObservations; i++ {
		values = append(values, socialPost(fmt.Sprintf("edge-%d", i), "same-account",
			"Repeated observation #Vlogmas", time.Minute))
	}
	if Analyze(values, testNow).ObservationBudgetExceeded {
		t.Fatal("exact budget incorrectly marked truncated")
	}
	if b, ok := comparisonBucket(testNow, testNow.Add(-ComparisonDuration)); !ok || b != BucketCount/2 {
		t.Fatal("previous window boundary incorrect")
	}
	if _, ok := comparisonBucket(testNow, testNow.Add(-WindowDuration)); ok {
		t.Fatal("expired window boundary admitted")
	}
}
