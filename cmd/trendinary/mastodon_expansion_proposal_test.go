package main

import (
 "os"
 "strings"
 "testing"
 "time"

 "github.com/chrisbirster/trendinary/internal/ingest/mastodon"
)

func TestMastodonExpansionProposalBounds(t *testing.T) {
 if mastodon.MaxInstances != 2 || mastodon.MaxResults != 10 ||
  mastodon.MaxResponseBytes != 2<<20 || mastodon.MaxRobotsBytes != 64<<10 ||
  mastodon.PollInterval != 30*time.Minute || mastodon.RequestTimeout != 5*time.Second {
  t.Fatal("review expansion proposal against changed adapter limits")
 }
 doc, err := os.ReadFile("../../docs/mastodon-expansion-proposal.md")
 if err != nil { t.Fatal(err) }
 for _, s := range []string{"mastodon.online", "not enabled", "576 per day", "256 MB", "approval required"} {
  if !strings.Contains(string(doc), s) { t.Fatalf("missing proposal requirement %q", s) }
 }
}
