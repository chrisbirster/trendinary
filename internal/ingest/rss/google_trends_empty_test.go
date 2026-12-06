package rss

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGoogleTrendsAlternateRSSDates(t *testing.T) {
	for _, date := range []string{
		"Sat, 5 Dec 2026 10:00:00 -0800",
		"Sat, 5 Dec 2026 10:00:00 -08:00",
		"5 Dec 2026 10:00:00 -0800",
	} {
		body := strings.ReplaceAll(googleItem("Vlogmas", "500+"), "Sat, 05 Dec 2026 18:00:00 GMT", date)
		values, err := parseGoogleTrends(googleTestFeed, googleFeed(body))
		if err != nil || len(values) != 1 || values[0].PublishedAt != "2026-12-05T18:00:00Z" {
			t.Fatalf("date %q: %v %v", date, values, err)
		}
	}
}

func TestGoogleTrendsEmptyDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		items, titles, dates int
		bad bool
	}{
		{"html", "<html><body>Unavailable</body></html>", 0, 0, 0, true},
		{"empty", string(googleFeed("")), 0, 0, 0, false},
		{"missing date", string(googleFeed("<item><title>Vlogmas</title></item>")), 1, 0, 1, false},
		{"missing title", string(googleFeed("<item><pubDate>Sat, 05 Dec 2026 18:00:00 GMT</pubDate></item>")), 1, 1, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, stats, err := parseGoogleTrendsWithStats(googleTestFeed, []byte(tc.body))
			if len(v) != 0 || (err != nil) != tc.bad || stats.Items != tc.items || stats.InvalidTitles != tc.titles || stats.InvalidDates != tc.dates {
				t.Fatalf("values=%v stats=%+v err=%v", v, stats, err)
			}
		})
	}
}

func TestGoogleTrendsEmptyResponseDoesNotPoisonCache(t *testing.T) {
	calls := 0
	client := &http.Client{Transport: admissionTransport(func(r *http.Request) (*http.Response,error) {
		calls++
		if calls == 3 && r.Header.Get("If-None-Match") != "" {
			t.Fatal("empty response retained conditional validator")
		}
		body := string(googleFeed(googleItem("Vlogmas","500+")))
		if calls == 2 { body = string(googleFeed("")) }
		header := make(http.Header)
		header.Set("ETag", "fixture")
		return &http.Response{StatusCode:200, Header:header, Body:io.NopCloser(strings.NewReader(body))}, nil
	})}
	s := NewFeed(client,"Google Trends",googleTestFeed,20)
	if v, err := s.Discover(context.Background()); err != nil || len(v)!=1 {t.Fatalf("first: %v %v",v,err)}
	if _, err := s.Discover(context.Background()); err == nil {t.Fatal("empty response treated as success")}
	if len(s.cache[googleTestFeed].Signals)!=1 {t.Fatal("last good cache erased")}
	if v, err := s.Discover(context.Background()); err != nil || len(v)!=1 {t.Fatalf("recovery: %v %v",v,err)}
	if calls!=3 {t.Fatal("unexpected requests")}
}
