package engine

import (
	"reflect"
	"strings"
	"testing"

	"github.com/chrisbirster/trendinary/internal/model"
)

func TestM5WholeAliasBoundaries(t *testing.T) {
	if got := SignalTerms(model.Signal{Title: "githubish at protocol solid.js"}); !reflect.DeepEqual(got,map[string]struct{}{"githubish":{},"atproto":{},"solidjs":{}}) {
		t.Fatalf("unexpected canonical terms: %v",got)
	}
}

func TestM5ExplicitReferenceHints(t *testing.T) {
	a:=model.Signal{Title:"#IceBucketChallenge donations"}
	b:=model.Signal{Title:"“Ice Bucket Challenge” donations"}
	if !hasSharedKey(EntityKeys(a),EntityKeys(b)) {
		t.Fatalf("missing shared explicit reference: %v %v",EntityKeys(a),EntityKeys(b))
	}
	if _,ok:=EntityKeys(model.Signal{Title:"watch https://example.org/ice-bucket-challenge"})["name:ice bucket challenge"];ok {
		t.Fatal("URL path manufactured entity")
	}
}

func TestM5FeatureBudgets(t *testing.T) {
	v:=model.Signal{Title:strings.Repeat("A Very Long Entity Name #GenericTag ",1000)}
	if len(SignalTerms(v))>64 || len(EntityKeys(v))>32 {t.Fatal("feature cap exceeded")}
	for key:=range EntityKeys(v){if len(key)>200{t.Fatal("oversized entity key")}}
}

func TestM5CompleteLinkPermutation(t *testing.T) {
	a:=model.Signal{ID:"a",Title:"alpha beta gamma"}
	b:=model.Signal{ID:"b",Title:"alpha beta delta"}
	c:=model.Signal{ID:"c",Title:"beta delta epsilon"}
	x:=ClusterSignalsV2([]model.Signal{a,b,c},.5)
	y:=ClusterSignalsV2([]model.Signal{c,a,b},.5)
	if !reflect.DeepEqual(x,y){t.Fatal("permutation changed clusters")}
	for _,cluster:=range x {
		for i,left:=range cluster.Signals {
			for _,right:=range cluster.Signals[i+1:] {
				if !SameEvent(left,right,.5){t.Fatal("bridge bypassed complete link")}
			}
		}
	}
	n:=0
	for _,cluster:=range x{n+=len(cluster.Signals)}
	if n!=3 {t.Fatal("signals lost")}
}

func TestM5UnrelatedEntityEvents(t *testing.T) {
	a:=model.Signal{Title:"OpenAI launches coding assistant"}
	b:=model.Signal{Title:"OpenAI office lease dispute"}
	if SameEvent(a,b,.42){t.Fatal("shared company alone merged events")}
}
