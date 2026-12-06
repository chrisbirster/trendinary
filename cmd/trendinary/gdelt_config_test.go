package main

import "testing"

func TestGDELTQuarantine(t *testing.T) {
	for _, tc := range []struct {
		enable, disable string
		want            bool
	}{
		{"", "", false},
		{"1", "", true},
		{"1", "1", false},
		{"", "1", false},
		{"true", "", false},
	} {
		t.Setenv("TRENDINARY_GDELT_ENABLED", tc.enable)
		t.Setenv("TRENDINARY_GDELT_DISABLED", tc.disable)
		if got := gdeltEnabled(); got != tc.want {
			t.Fatalf("enable=%q disable=%q: got %t want %t", tc.enable, tc.disable, got, tc.want)
		}
	}
}
