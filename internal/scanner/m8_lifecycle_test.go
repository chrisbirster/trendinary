package scanner

import (
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/history"
)

func TestM8LifecyclePrior(t *testing.T) {
	now:=time.Date(2026,12,6,12,0,0,0,time.UTC)
	window:=24*time.Hour
	if _,_,unknown:=lifecyclePrior(history.Baseline{},now,window);!unknown{t.Fatal("missing history accepted")}
	for _, at:=range []time.Time{time.Time{},now,now.Add(time.Minute),now.Add(-25*time.Hour)} {
		b:=history.Baseline{Observations:1,Latest:&history.Snapshot{ObservedAt:at}}
		if _,_,unknown:=lifecyclePrior(b,now,window);!unknown{t.Fatalf("invalid prior accepted: %v",at)}
	}
	b:=history.Baseline{Observations:1,Latest:&history.Snapshot{ObservedAt:now.Add(-window),Score:engine.ScoreBreakdown{Score:0}}}
	if score,cold,unknown:=lifecyclePrior(b,now,window);score!=0||!cold||unknown{t.Fatal("observed zero lost")}
	b.Latest.Score.Score=101
	if _,_,unknown:=lifecyclePrior(b,now,window);!unknown{t.Fatal("invalid score accepted")}
}
