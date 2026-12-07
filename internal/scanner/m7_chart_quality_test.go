package scanner

import (
	"math"
	"testing"

	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/model"
)

func TestM7ShortlistRejectsIneligibleBeforeCapacity(t *testing.T) {
	good := engine.Cluster{Key: "valid", Signals: []model.Signal{{ID: "rss:valid", Title: "Independent report", DiscoveryChannel: "rss", Source: model.Source{Domain: "example.org"}}}}
	context := engine.Cluster{Key: "context", Signals: []model.Signal{{ID: "wiki:context", Title: "Context", DiscoveryChannel: "wikipedia", Source: model.Source{Domain: "wikipedia.org"}, Engagement: model.Engagement{Score: math.MaxInt}}}}
	stale := engine.Cluster{Key: "newsdata", Signals: []model.Signal{{ID: "newsdata:only", Title: "Older report", Engagement: model.Engagement{Score: math.MaxInt}}}}
	for _, limit := range []int{0, 1, 20} {
		got := strongestClustersAt([]engine.Cluster{context, stale, good}, limit, culturalRankingNow)
		if len(got) != 1 || got[0].Key != good.Key {
			t.Fatalf("limit=%d shortlist=%+v", limit, got)
		}
	}
}

func TestM7EngagementDoesNotOverflowOrCancel(t *testing.T) {
	cluster := engine.Cluster{Signals: []model.Signal{{ID: "rss:fixture", Title: "Report"}}}
	base := top20CandidateWeight(cluster)
	cluster.Signals[0].Engagement = model.Engagement{Score: 100}
	normal := top20CandidateWeight(cluster)
	cluster.Signals[0].Engagement.Likes = -100
	if got := top20CandidateWeight(cluster); got != normal {
		t.Fatalf("negative metric canceled observed engagement: %d != %d", got, normal)
	}
	cluster.Signals[0].Engagement = model.Engagement{Score: math.MaxInt, Likes: math.MaxInt, Reposts: math.MaxInt, Quotes: math.MaxInt}
	if got := top20CandidateWeight(cluster); got <= normal || got-base > 1000 {
		t.Fatalf("overflow or unbounded logarithmic weight: %d", got)
	}
}
