package scanner

import (
 "testing"
 "github.com/chrisbirster/trendinary/internal/engine"
 "github.com/chrisbirster/trendinary/internal/model"
)

func TestContextCannotInflateCulturalShortlist(t *testing.T) {
 cluster:=rankingSocialCluster(4)
 weight:=top20CandidateWeight(cluster)
 bucket:=singlePlatformCandidateBucket(cluster)
 if bucket!="bluesky"{t.Fatalf("unexpected bucket %q",bucket)}
 wiki:=model.Signal{ID:"wiki:fixture",DiscoveryChannel:"wikipedia",Source:model.Source{Domain:"wikipedia.org"},Title:"Vlogmas"}
 wiki.Engagement.Score=100000
 cluster.Signals=append(cluster.Signals,wiki)
 if got:=top20CandidateWeight(cluster);got!=weight{t.Fatalf("context increased weight: %d vs %d",got,weight)}
 if got:=singlePlatformCandidateBucket(cluster);got!=bucket{t.Fatalf("context bypassed diversity: %s",got)}
 if len(cluster.Signals)!=5{t.Fatal("display evidence changed")}
}

func TestContextCannotDisplaceIndependentCulturalCandidate(t *testing.T){
 genuine:=rankingSocialCluster(5)
 noisy:=rankingSocialCluster(4)
 noisy.Key="context-heavy"
 for i:=0;i<20;i++{
  wiki:=model.Signal{DiscoveryChannel:"wikipedia",Source:model.Source{Domain:"wikipedia.org"},Title:"Vlogmas"}
  wiki.Engagement.Score=100000
  noisy.Signals=append(noisy.Signals,wiki)
 }
 got:=strongestClustersAt([]engine.Cluster{noisy,genuine},1,culturalRankingNow)
 if len(got)!=1 || got[0].Key!=genuine.Key{t.Fatal("context displaced genuine participation")}
}
