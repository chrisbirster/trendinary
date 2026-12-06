package sourceregistry_test

import (
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/sourceregistry"
)

func TestEntertainmentCandidatesRequireAdmission(t *testing.T) {
	want := map[string]bool{"abc-entertainment": true, "abc-gma": true}
	for _, e := range sourceregistry.Default() {
		if !want[e.ID] {
			continue
		}
		if e.Enabled || e.Kind != "rss" || e.Cadence < time.Hour || e.TermsURL == "" {
			t.Fatalf("invalid candidate: %+v", e)
		}
		delete(want, e.ID)
	}
	if len(want) != 0 {
		t.Fatalf("missing candidates: %v", want)
	}
	for _, e := range sourceregistry.EnabledRSS() {
		if e.ID == "abc-entertainment" || e.ID == "abc-gma" {
			t.Fatalf("unverified candidate scheduled: %s", e.ID)
		}
	}
}
