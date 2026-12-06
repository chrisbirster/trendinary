package socialattention

import (
 "testing"
 "github.com/chrisbirster/trendinary/internal/model"
)

func TestMastodonAttentionReplay(t *testing.T) {
 values:=growingVlogmasPosts()
 for i:=range values {
  values[i].ID="mastodon-status:"+values[i].ID
  values[i].DiscoveryChannel="mastodon"
  values[i].Source.Domain="mastodon.social"
 }
 // Same synthetic inputs with the old Bluesky-only eligibility gate.
 var baseline []model.Signal
 for _,v:=range values {
  if v.DiscoveryChannel=="bluesky" || v.Source.Domain=="bsky.app" {baseline=append(baseline,v)}
 }
 before:=Analyze(baseline,testNow)
 after:=Analyze(values,testNow)
 topic,ok:=findTopic(after,KindHashtag,"vlogmas")
 if len(before.Topics)!=0 || !ok || topic.CurrentActors!=4 || topic.PreviousActors!=1 {
  t.Fatalf("baseline=%+v candidate=%+v",before,after)
 }
 t.Log("synthetic Mastodon topic recall: 0/1 -> 1/1; not production recall")
}
func TestMastodonAggregateExcluded(t *testing.T){
 values:=growingVlogmasPosts()
 for i:=range values {
  values[i].ID="mastodon-tag:"+values[i].ID
  values[i].DiscoveryChannel="mastodon"
  values[i].Source.Domain="mastodon.social"
 }
 if r:=Analyze(values,testNow);r.Observations!=0 || len(r.Topics)!=0 {t.Fatal("aggregate treated as participation")}
}
