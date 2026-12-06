package main

import (
 "encoding/json"
 "os"
 "testing"
)

func TestFreeEdgeRateLimitProposal(t *testing.T) {
 data, err := os.ReadFile("../../docs/edge-rate-limit-free.json")
 if err != nil { t.Fatal(err) }
 var p struct {
  Status string
  Expression string
  Characteristics []string
  Period int
  Requests int `json:"requests_per_period"`
  Timeout int `json:"mitigation_timeout"`
  Action string
  Expected int `json:"expected_status"`
 }
 if err := json.Unmarshal(data, &p); err != nil { t.Fatal(err) }
 if p.Status != "proposed" || p.Expression != `starts_with(http.request.uri.path, "/api/v1/")` ||
 len(p.Characteristics) != 1 || p.Characteristics[0] != "ip.src" ||
 p.Period != 10 || p.Timeout != 10 || p.Requests != 100 || p.Action != "block" || p.Expected != 429 {
  t.Fatal("review changed free-tier rule proposal")
 }
}
