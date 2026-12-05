package scanner

import (
	"fmt"
	"github.com/chrisbirster/trendinary/internal/model"
	"testing"
)

func TestDiscoveryBudgetPreservesSourceCoverage(t *testing.T) {
	results := make([]discoveryResult, 13)
	completed := make([]bool, len(results))
	for i := range results {
		completed[i] = true
		for j := 0; j < 250; j++ {
			results[i].values = append(results[i].values, model.Signal{ID: fmt.Sprintf("%d/%d", i, j)})
		}
	}
	got, warnings := collectDiscoveryResults(results, completed)
	if len(got) != maxExtraDiscoverySignals || len(warnings) == 0 {
		t.Fatalf("got %d, warnings %v", len(got), warnings)
	}
	for i := range results {
		if got[i].ID != fmt.Sprintf("%d/0", i) {
			t.Fatalf("source %d omitted", i)
		}
	}
}
