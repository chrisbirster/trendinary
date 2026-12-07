package scanner

import (
	"strings"
	"testing"

	"github.com/chrisbirster/trendinary/internal/model"
)

func TestM3ArticleIdentity(t *testing.T) {
	a := model.Signal{ID:"rss:1", DiscoveryChannel:"rss", URL:"https://Example.org/story?item=2&utm_source=feed#top"}
	b := model.Signal{ID:"gdelt:2", DiscoveryChannel:"gdelt", URL:"https://example.org/story?item=2"}
	if got := independentEvidenceSignals([]model.Signal{a,b}); len(got)!=1 || got[0].URL!=a.URL {
		t.Fatalf("same article not deduplicated or original mutated: %+v",got)
	}
	b.URL="https://example.org/story?item=3"
	if len(independentEvidenceSignals([]model.Signal{a,b}))!=2 {t.Fatal("semantic query collapsed")}
	b.URL="https://example.org/Story?item=2"
	if len(independentEvidenceSignals([]model.Signal{a,b}))!=2 {t.Fatal("path case collapsed")}
}

func TestM3URLComparisonBounds(t *testing.T) {
	for _, raw := range []string{"https://user@example.org/a","https://example.org:444/a","https://example.org/a?x=%ZZ","javascript:alert(1)",strings.Repeat("a",4097)} {
		if webEvidenceURL(raw)!="" {t.Fatalf("accepted %q",raw)}
	}
	if webEvidenceURL("https://EXAMPLE.org:443/a?x=1&fbclid=z")!="https://example.org/a?x=1" {t.Fatal("default port/tracking normalization")}
	if webEvidenceURL("https://example.org/a?x=1&x=2")==webEvidenceURL("https://example.org/a?x=2&x=1") {t.Fatal("query order collapsed")}
}

func TestM3SocialReferencesAreNotArticleIdentity(t *testing.T) {
	a:=model.Signal{ID:"one",DiscoveryChannel:"bluesky",URL:"https://example.org/story",Text:"I enjoyed this article"}
	b:=a;b.ID="two"
	if len(independentEvidenceSignals([]model.Signal{a,b}))!=2 {t.Fatal("different posts sharing link collapsed")}
	if len(independentEvidenceSignals([]model.Signal{a,a}))!=1 {t.Fatal("repeated native ID retained")}
	b.DiscoveryChannel="mastodon";b.ID=a.ID
	if len(independentEvidenceSignals([]model.Signal{a,b}))!=2 {t.Fatal("platform identity collision")}
}

func TestM3FullBoundedContent(t *testing.T) {
	a:=model.Signal{ID:"rss:1",Text:strings.Repeat("shared introduction ",25)+"first conclusion"}
	b:=model.Signal{ID:"rss:2",Text:strings.Repeat("shared introduction ",25)+"second conclusion"}
	if len(independentEvidenceSignals([]model.Signal{a,b}))!=2 {t.Fatal("shared prefix collapsed distinct content")}
	b.Text=a.Text
	if len(independentEvidenceSignals([]model.Signal{a,b}))!=1 {t.Fatal("exact long mirror retained")}
}

func TestM3GoogleRegionalMetadataDistinct(t *testing.T) {
	a:=model.Signal{ID:"google-trends:US",DiscoveryChannel:"google-trends",Text:strings.Repeat("Search interest metadata ",10)}
	b:=a;b.ID="google-trends:GB"
	if len(independentEvidenceSignals([]model.Signal{a,b}))!=2 {t.Fatal("regional observations collapsed")}
}
