package sourceregistry_test

import (
	"testing"

	"github.com/chrisbirster/trendinary/internal/sourceregistry"
)

func TestQuarantinedSourcesRemainVisibleButDisabled(t *testing.T) {
	want := map[string]bool{"abc-most-read": true, "jpl-news": true, "deno-blog": true, "gdelt": true}
	for _, entry := range sourceregistry.Default() {
		if want[entry.ID] {
			if entry.Enabled {
				t.Fatalf("quarantined source enabled: %s", entry.ID)
			}
			delete(want, entry.ID)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing diagnostic registry entries: %v", want)
	}
	for _, entry := range sourceregistry.EnabledRSS() {
		switch entry.ID {
		case "abc-most-read", "jpl-news", "deno-blog":
			t.Fatalf("quarantined RSS scheduled: %s", entry.ID)
		}
	}
}
