package main

import (
 "encoding/json"
 "net/url"
 "os"
 "testing"
 "time"
)

func TestTrendJournalDayOne(t *testing.T) {
 data, err := os.ReadFile("../../docs/trend-journal/2026-12-05.json")
 if err != nil { t.Fatal(err) }
 var day struct {
  Day string
  Timezone string
  ChartSnapshot *string `json:"chart_snapshot"`
  Observations []struct {
   Topic string
   Category string
   EvidenceURL string `json:"evidence_url"`
   EvidenceKind string `json:"evidence_kind"`
   Observable string
   Detected string
   Rank *int
   Failure string
  }
 }
 if err := json.Unmarshal(data, &day); err != nil { t.Fatal(err) }
 if _, err := time.Parse("2006-01-02", day.Day); err != nil { t.Fatal(err) }
 if day.Day != "2026-12-05" || day.Timezone != "America/New_York" ||
  day.ChartSnapshot != nil || len(day.Observations) != 5 { t.Fatal("invalid seed day") }
 seen := map[string]bool{}
 for _, row := range day.Observations {
  u, err := url.Parse(row.EvidenceURL)
  if err != nil || u.Scheme != "https" || u.Host == "" ||
   row.Topic == "" || row.Category == "" || row.EvidenceKind == "" || seen[row.Topic] ||
   row.Observable != "unknown" || row.Detected != "unknown" || row.Rank != nil || row.Failure != "unknown" {
   t.Fatalf("invalid or fabricated seed observation: %s", row.Topic)
  }
  seen[row.Topic] = true
 }
}
