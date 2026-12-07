package scanner

import (
	"testing"
	"time"
)

func TestM6AggregateCannotManufactureCulturalParticipation(t *testing.T) {
	cluster := rankingSocialCluster(8)
	for i := range cluster.Signals {
		cluster.Signals[i].DiscoveryChannel = "mastodon"
		cluster.Signals[i].Source.Domain = "mastodon"
		cluster.Signals[i].ID = "mastodon-tag:" + cluster.Signals[i].ID
	}
	if got := culturalAttentionForCluster(cluster, culturalRankingNow); got.SharedActors != 0 || culturalShortlistBonus(got) != 0 {
		t.Fatal("aggregate metadata counted as independent actors")
	}
}

func TestM6DistinctPlatformPostKeys(t *testing.T) {
	cluster := rankingSocialCluster(4)
	cluster.Signals[0].ID = "mastodon-status:fixture"
	cluster.Signals[1].ID = cluster.Signals[0].ID
	cluster.Signals[1].DiscoveryChannel = "mastodon"
	cluster.Signals[1].Source.Domain = "mastodon"
	for i := range cluster.Signals {
		cluster.Signals[i].PublishedAt = culturalRankingNow.Add(-time.Minute).Format(time.RFC3339)
	}
	if got := culturalAttentionForCluster(cluster, culturalRankingNow); got.SharedActors != 4 {
		t.Fatalf("platform collision: %+v", got)
	}
}
