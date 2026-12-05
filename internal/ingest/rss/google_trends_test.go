package rss

import (
	"fmt"
	"strings"
	"testing"
)

const googleTestFeed = "https://trends.google.com/trending/rss?geo=US"

func googleFeed(items string) []byte {
	return []byte(
		`<?xml version="1.0" encoding="UTF-8"?>
		<rss version="2.0"
			xmlns:ht="https://trends.google.com/trending/rss">
			<channel>
				<title>Daily Search Trends</title>` +
			items +
			`</channel>
		</rss>`,
	)
}

func googleItem(
	title string,
	traffic string,
) string {
	return fmt.Sprintf(
		`<item>
			<title>%s</title>
			<link>https://trends.google.com/trending</link>
			<pubDate>Sat, 05 Dec 2026 18:00:00 GMT</pubDate>
			<ht:approx_traffic>%s</ht:approx_traffic>
			<ht:news_item>
				<ht:news_item_title>Related cultural coverage</ht:news_item_title>
				<ht:news_item_url>https://news.example/story</ht:news_item_url>
				<ht:news_item_source>Example News</ht:news_item_source>
			</ht:news_item>
		</item>`,
		title,
		traffic,
	)
}

func TestGoogleTrendsFeedDetection(t *testing.T) {
	if !isGoogleTrendsFeed(googleTestFeed) {
		t.Fatal("official feed not recognized")
	}

	for _, value := range []string{
		"https://example.com/trending/rss",
		"https://trends.google.com.example.org/trending/rss",
		"https://trends.google.com/other",
	} {
		if isGoogleTrendsFeed(value) {
			t.Fatalf(
				"unrelated feed accepted: %s",
				value,
			)
		}
	}
}

func TestParseGoogleTrendsMetadata(t *testing.T) {
	values, err := parseGoogleTrends(
		googleTestFeed,
		googleFeed(
			googleItem(
				"Spotify Wrapped twin",
				"20,000+",
			),
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(values) != 1 {
		t.Fatalf(
			"signals=%d, want 1",
			len(values),
		)
	}

	got := values[0]

	if got.DiscoveryChannel != "google-trends" ||
		got.Source.Domain != "trends.google.com" {
		t.Fatalf(
			"incorrect provenance: %+v",
			got,
		)
	}

	for _, text := range []string{
		"20,000+",
		"Region: US",
		"Related cultural coverage",
		"Example News",
		"https://news.example/story",
	} {
		if !strings.Contains(got.Text, text) {
			t.Fatalf(
				"metadata missing %q: %q",
				text,
				got.Text,
			)
		}
	}

	if got.ClusterText != got.Title {
		t.Fatal(
			"news metadata contaminated clustering text",
		)
	}

	if got.Engagement.Score != 0 {
		t.Fatal(
			"search traffic became synthetic engagement",
		)
	}
}

func TestGoogleTrendsGenericLinksDoNotCollapseTopics(
	t *testing.T,
) {
	values, err := parseGoogleTrends(
		googleTestFeed,
		googleFeed(
			googleItem("Vlogmas", "5000+")+
				googleItem(
					"Spotify Wrapped twin",
					"10000+",
				),
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(values) != 2 ||
		values[0].ID == values[1].ID {
		t.Fatal(
			"distinct queries collapsed into one signal",
		)
	}
}

func TestGoogleTrendsRepeatedItemDeduplicates(
	t *testing.T,
) {
	item := googleItem(
		"Vlogmas",
		"5000+",
	)

	values, err := parseGoogleTrends(
		googleTestFeed,
		googleFeed(item+item),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(values) != 1 {
		t.Fatal("duplicate trend retained")
	}
}

func TestGoogleTrendsRegionIdentity(t *testing.T) {
	data := googleFeed(
		googleItem(
			"Vlogmas",
			"5000+",
		),
	)

	us, err := parseGoogleTrends(
		googleTestFeed,
		data,
	)

	if err != nil {
		t.Fatal(err)
	}

	gb, err := parseGoogleTrends(
		"https://trends.google.com/trending/rss?geo=GB",
		data,
	)

	if err != nil {
		t.Fatal(err)
	}

	if us[0].ID == gb[0].ID {
		t.Fatal(
			"regional observations collapsed",
		)
	}
}

func TestGoogleTrafficValidation(t *testing.T) {
	for _, value := range []string{
		"500+",
		"20,000+",
		"100K+",
		"2.5M+",
	} {
		if validApproximateTraffic(value) == "" {
			t.Fatalf(
				"valid traffic rejected: %q",
				value,
			)
		}
	}

	for _, value := range []string{
		"unknown",
		"-100",
		"<script>",
		strings.Repeat("9", 100),
	} {
		if validApproximateTraffic(value) != "" {
			t.Fatalf(
				"invalid traffic accepted: %q",
				value,
			)
		}
	}
}

func TestGoogleTrendsItemBudget(t *testing.T) {
	var items strings.Builder

	for i := 0; i < 100; i++ {
		items.WriteString(
			googleItem(
				fmt.Sprintf("Topic %d", i),
				"500+",
			),
		)
	}

	values, err := parseGoogleTrends(
		googleTestFeed,
		googleFeed(items.String()),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(values) != maxGoogleTrendsItems {
		t.Fatalf(
			"unexpected item count %d",
			len(values),
		)
	}
}

func TestGoogleTrendsRequiresRealTimestamp(t *testing.T) {
	data := googleFeed(
		`<item>
			<title>Vlogmas</title>
			<ht:approx_traffic>500+</ht:approx_traffic>
		</item>`,
	)

	values, err := parseGoogleTrends(
		googleTestFeed,
		data,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(values) != 0 {
		t.Fatal(
			"missing timestamp manufactured freshness",
		)
	}
}

func TestGoogleTrendsNewsDoesNotBecomeIndependentSignals(
	t *testing.T,
) {
	values, err := parseGoogleTrends(
		googleTestFeed,
		googleFeed(
			googleItem("Vlogmas", "500+"),
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(values) != 1 {
		t.Fatal(
			"related article manufactured independent evidence",
		)
	}
}

func TestGenericParserRoutesGoogleTrends(t *testing.T) {
	values, err := parseFeed(
		googleTestFeed,
		googleFeed(
			googleItem(
				"Spotify Wrapped twin",
				"5000+",
			),
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(values) != 1 ||
		values[0].DiscoveryChannel != "google-trends" {
		t.Fatal(
			"Google Trends still using generic RSS parser",
		)
	}
}
