package sourceregistry_test

import (
 "os"
 "strings"
 "testing"

 "github.com/chrisbirster/trendinary/internal/sourceregistry"
)

func TestCultureAdmissionReviewHoldsABC(t *testing.T) {
 for _, e := range sourceregistry.EnabledRSS() {
  if e.ID == "abc-entertainment" || e.ID == "abc-gma" {
   t.Fatal("ABC admission requires compatible retention and verified endpoint")
  }
 }
 data, err := os.ReadFile("../../docs/culture-rss-admission-review.md")
 if err != nil { t.Fatal(err) }
 for _, term := range []string{"seven days", "Global Voices", "The Conversation", "1 MiB", "No new source enabled"} {
  if !strings.Contains(string(data), term) { t.Fatalf("missing review gate: %s", term) }
 }
}
