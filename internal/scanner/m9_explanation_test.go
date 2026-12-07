package scanner

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/chrisbirster/trendinary/internal/history"
	"github.com/chrisbirster/trendinary/internal/model"
)

func TestM9BaselineComparisonUsesObservedDenominator(t *testing.T) {
	if got, ok := baselineComparison(1, .25, .5); !ok || !strings.Contains(got,"4.0x") {
		t.Fatalf("actual denominator not used: %q %v",got,ok)
	}
	for _, tc := range [][3]float64{{1,0,.5},{1,-1,.5},{math.NaN(),1,.5},{1,math.Inf(1),.5},{1,1,math.NaN()},{1,1,2},{math.MaxFloat64,math.SmallestNonzeroFloat64,.5}} {
		if got,ok:=baselineComparison(tc[0],tc[1],tc[2]);ok||got!=""{t.Fatalf("invalid comparison: %v %q",tc,got)}
	}
}
func TestM9ReasonDistinguishesMissingAndZeroBaseline(t *testing.T) {
	raw:=history.RawMetrics{RawAttention:1}
	for _,reason:=range []string{rollingReasonLabel(raw,raw,history.Baseline{},.5),reasonLabel(raw,history.Baseline{},.5)} {
		if !strings.Contains(reason,"no established") && !strings.Contains(reason,"No established"){t.Fatal(reason)}
		if strings.Contains(reason,"1.0x"){t.Fatal("invented ratio")}
	}
	b:=history.Baseline{Observations:1,AverageAttention:0}
	for _,reason:=range []string{rollingReasonLabel(raw,raw,b,.5),reasonLabel(raw,b,.5)} {
		if !strings.Contains(reason,"unavailable")||strings.Contains(reason,"1.0x"){t.Fatal(reason)}
	}
}
func TestM9PublisherLabelsStableAcrossPermutation(t *testing.T) {
	a:=model.Signal{Source:model.Source{Domain:"example.org",Name:"Z publisher"},DiscoveryChannel:"rss"}
	b:=model.Signal{Source:model.Source{Domain:"example.org",Name:"A publisher"},DiscoveryChannel:"gdelt"}
	left,right:=provenanceSummary([]model.Signal{a,b}),provenanceSummary([]model.Signal{b,a})
	if !reflect.DeepEqual(left,right)||left.PublisherCount!=1||left.PlatformCount!=1||left.SignalCount!=2||len(left.DiscoveryChannels)!=2 {
		t.Fatalf("provenance mismatch: %+v %+v",left,right)
	}
}
