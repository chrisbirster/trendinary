package scanner

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/model"
)

// TestEditionIndependenceControl runs the existing Go functions without a
// scanner, database or source. The bridge receives only synthetic dispositions
// and the existing comparison digest, never source bodies or author fields.
func TestEditionIndependenceControl(t *testing.T) {
	now := time.Date(2026, 6, 12, 12, 0, 0, 0, time.UTC)
	const original = "A shop invited visitors to exchange wrapped books by mood at the weekend market, with three clues on each package."
	const adaptation = "A library used its own reading prompts for a new display of mystery books and added hand drawn bookmarks."
	const response = "A second bookshop invited visitors to design illustrated wrappers for favorite stories and put them in its window."

	for _, shape := range []string{"mirrors", "one-domain", "responses", "matching-originals"} {
		var input []model.Signal
		size := map[string]int{"mirrors": 101, "one-domain": 4, "responses": 3, "matching-originals": 2}[shape]
		for i := 1; i <= size; i++ {
			domain := fmt.Sprintf("publisher-%03d.invalid", i)
			if shape == "one-domain" {
				domain = "publisher-001.invalid"
			}
			body := original
			if shape == "responses" {
				body = []string{original, adaptation, response}[i-1]
			}
			input = append(input, model.Signal{
				ID:               fmt.Sprintf("rss:fixture-%03d", i),
				DiscoveryChannel: "rss",
				AuthorID:         fmt.Sprintf("sample-%d", i),
				Source:           model.Source{Name: "Fixture", Domain: domain},
				Title:            "The wrapped book exchange",
				Text:             body,
				URL:              fmt.Sprintf("https://example.invalid/story?id=%d", i),
				PublishedAt:      now.Add(time.Duration(i-3000) * time.Millisecond).Format(time.RFC3339Nano),
			})
		}

		filtered := filterDiscoveryNoiseAt(deduplicateSignals(input), now)
		independent := independentEvidenceSignals(filtered.Signals)
		wantKeep, wantIndependent := size, 1
		if shape == "one-domain" {
			wantKeep = 3
		}
		if shape == "responses" {
			wantIndependent = 3
		}
		if len(filtered.Signals) != wantKeep || filtered.Suppressed != size-wantKeep || len(independent) != wantIndependent {
			t.Fatalf("%s: kept %d, suppressed %d, independent %d", shape, len(filtered.Signals), filtered.Suppressed, len(independent))
		}

		kept := make(map[string]bool)
		for _, s := range filtered.Signals {
			kept[s.ID] = true
		}
		for i, s := range input {
			digest := ""
			for _, key := range independentEvidenceKeys(s) {
				if strings.HasPrefix(key, "content:") {
					digest = strings.TrimPrefix(key, "content:")
				}
			}
			if len(digest) != 64 {
				t.Fatal("missing fixture fingerprint")
			}
			row, err := json.Marshal([]any{shape, i + 1, kept[s.ID], digest, len(independent)})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("EDITION_CONTROL %s", row)
		}
	}
}
