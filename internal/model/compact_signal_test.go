package model

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCompactSignalBudgets(t *testing.T) {
	v := Signal{ID: "identity", URL: "https://example.com/article", Title: strings.Repeat("界", 1000), Text: strings.Repeat("x", 10000), ClusterText: strings.Repeat("y", 3000)}
	got, ok := CompactSignal(v)
	if !ok || got.ID != v.ID || got.URL != v.URL || len(got.Title) > 1024 || !utf8.ValidString(got.Title) || len(got.Text) > 2048 || len(got.ClusterText) > 2048 {
		t.Fatalf("bad compacted signal: %v", ok)
	}
	v.ID = strings.Repeat("x", 1025)
	if _, ok := CompactSignal(v); ok {
		t.Fatal("oversized identity accepted")
	}
	v.ID = "identity"
	v.URL = strings.Repeat("x", 4097)
	if _, ok := CompactSignal(v); ok {
		t.Fatal("oversized URL accepted")
	}
}

func TestCompactSignalsCount(t *testing.T) {
	got := CompactSignals([]Signal{{}, {ID: "a"}, {ID: "b"}, {ID: "c"}}, 2)
	if len(got) != 2 || got[0].ID != "a" || got[1].ID != "b" {
		t.Fatalf("unexpected signals: %+v", got)
	}
}
