package rss

import (
	"encoding/xml"
	"fmt"
	"strings"
	"testing"
)

func TestGoogleTrendsBoundedRelatedNews(t *testing.T) {
	var body strings.Builder
	body.WriteString(`<item xmlns:ht="https://trends.google.com/trending/rss"><title>Vlogmas</title>`)
	for i := 0; i < 1000; i++ {
		fmt.Fprintf(&body, `<ht:news_item><ht:news_item_title>Story %d</ht:news_item_title><ht:news_item_url>https://example.org/%d</ht:news_item_url></ht:news_item>`, i, i)
	}
	body.WriteString("</item>")
	var item googleTrendItem
	if err := xml.Unmarshal([]byte(body.String()), &item); err != nil {
		t.Fatal(err)
	}
	if len(item.NewsItems) != maxRelatedNewsItems || cap(item.NewsItems) > 4 {
		t.Fatalf("related news exceeds retention budget: len=%d cap=%d", len(item.NewsItems), cap(item.NewsItems))
	}
}

func TestGoogleTrendsIgnoresForeignMetadata(t *testing.T) {
	values, err := parseGoogleTrends(googleTestFeed, googleFeed(`<item xmlns:x="https://example.org"><title>Vlogmas</title><pubDate>Sat, 05 Dec 2026 18:00:00 GMT</pubDate><x:approx_traffic>999K+</x:approx_traffic></item>`))
	if err != nil || len(values) != 1 {
		t.Fatalf("unexpected result: %d %v", len(values), err)
	}
	if strings.Contains(values[0].Text, "999K+") || values[0].Engagement.Score != 0 {
		t.Fatal("foreign metadata accepted")
	}
}

func TestGoogleTrendsMalformedTraffic(t *testing.T) {
	for _, v := range []string{"1,,2+", "1..2K+", "1,23+", "123.+", "1.2.3M+"} {
		if validApproximateTraffic(v) != "" {
			t.Fatalf("accepted malformed count %q", v)
		}
	}
}

func TestGoogleTrendsOriginRestrictions(t *testing.T) {
	for _, v := range []string{"https://user@trends.google.com/trending/rss", "https://trends.google.com:444/trending/rss"} {
		if isGoogleTrendsFeed(v) {
			t.Fatalf("accepted unexpected origin %q", v)
		}
	}
}
