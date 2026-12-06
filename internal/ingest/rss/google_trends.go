package rss

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/chrisbirster/trendinary/internal/model"
)

const (
	maxGoogleTrendsItems = 40
	maxRelatedNewsItems  = 3
	maxTrafficBytes      = 32

	googleTrendsNamespace = "https://trends.google.com/trending/rss"
)

var approximateTrafficPattern = regexp.MustCompile(
	`^(?:[0-9]+|[0-9]{1,3}(?:,[0-9]{3})+)(?:\.[0-9]+)?[KkMm]?\+?$`,
)

type googleTrendItem struct {
	Title     string           `xml:"title"`
	PubDate   string           `xml:"pubDate"`
	Traffic   string           `xml:"approx_traffic"`
	NewsItems []googleNewsItem `xml:"news_item"`
}

// UnmarshalXML retains at most three distinct valid related links and
// skips the remainder without growing a slice proportional to the feed.
func (item *googleTrendItem) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	seen := make(map[string]bool, maxRelatedNewsItems)
	for {
		token, err := d.Token()
		if err != nil {
			return err
		}
		switch v := token.(type) {
		case xml.StartElement:
			switch {
			case v.Name.Space == start.Name.Space && v.Name.Local == "title":
				err = d.DecodeElement(&item.Title, &v)
			case v.Name.Space == start.Name.Space && v.Name.Local == "pubDate":
				err = d.DecodeElement(&item.PubDate, &v)
			case v.Name.Space == googleTrendsNamespace && v.Name.Local == "approx_traffic":
				err = d.DecodeElement(&item.Traffic, &v)
			case v.Name.Space == googleTrendsNamespace && v.Name.Local == "news_item" && len(item.NewsItems) < maxRelatedNewsItems:
				var news googleNewsItem
				err = d.DecodeElement(&news, &v)
				link := googleNewsURL(news.URL)
				title := strings.TrimSpace(news.Title)
				if err == nil && link != "" && title != "" && len(title) <= 256 && !seen[link] {
					seen[link] = true
					item.NewsItems = append(item.NewsItems, news)
				}
			default:
				err = d.Skip()
			}
			if err != nil {
				return err
			}
		case xml.EndElement:
			if v.Name == start.Name {
				return nil
			}
		}
	}
}

type googleNewsItem struct {
	Title  string `xml:"https://trends.google.com/trending/rss news_item_title"`
	URL    string `xml:"https://trends.google.com/trending/rss news_item_url"`
	Source string `xml:"https://trends.google.com/trending/rss news_item_source"`
}

func isGoogleTrendsFeed(feed string) bool {
	u, err := url.Parse(feed)

	if err != nil {
		return false
	}

	return u.Scheme == "https" &&
		u.Host == "trends.google.com" &&
		u.User == nil &&
		u.Path == "/trending/rss"
}

func googleTrendRegion(feed string) string {
	u, err := url.Parse(feed)

	if err != nil {
		return "US"
	}

	region := strings.ToUpper(
		u.Query().Get("geo"),
	)

	if len(region) < 2 ||
		len(region) > 12 {
		return "US"
	}

	for _, r := range region {
		if (r < 'A' || r > 'Z') &&
			(r < '0' || r > '9') &&
			r != '-' {
			return "US"
		}
	}

	return region
}

func validApproximateTraffic(
	value string,
) string {
	value = strings.TrimSpace(value)

	if len(value) > maxTrafficBytes ||
		!approximateTrafficPattern.MatchString(value) {
		return ""
	}

	return value
}

func googleNewsURL(raw string) string {
	raw = strings.TrimSpace(raw)

	if len(raw) > 1024 {
		return ""
	}

	u, err := url.Parse(raw)

	if err != nil ||
		u.Scheme != "https" ||
		u.Hostname() == "" ||
		u.User != nil {
		return ""
	}

	u.Fragment = ""

	return u.String()
}

func googleTrendSignal(
	item googleTrendItem,
	region string,
) (model.Signal, bool) {
	title := strings.TrimSpace(item.Title)

	if title == "" ||
		len(title) > 512 {
		return model.Signal{}, false
	}

	published := parseGoogleTrendTime(item.PubDate)

	if published == "" {
		// Do not invent a publication timestamp.
		return model.Signal{}, false
	}

	identity := strings.ToLower(
		strings.Join(
			strings.Fields(title),
			" ",
		),
	)

	sum := sha256.Sum256(
		[]byte(
			region + "|" +
				identity + "|" +
				published,
		),
	)

	query := url.Values{
		"geo": {region},
		"q":   {title},
	}

	link :=
		"https://trends.google.com/trends/explore?" +
			query.Encode()

	var metadata strings.Builder

	metadata.WriteString(
		"Google Trending Now search interest.",
	)

	traffic := validApproximateTraffic(
		item.Traffic,
	)

	if traffic != "" {
		fmt.Fprintf(
			&metadata,
			" Approximate searches: %s.",
			traffic,
		)
	}

	fmt.Fprintf(
		&metadata,
		" Region: %s.",
		region,
	)

	seenNews := map[string]bool{}
	retainedNews := 0

	for _, news := range item.NewsItems {
		if retainedNews == maxRelatedNewsItems {
			break
		}

		newsTitle := strings.TrimSpace(
			news.Title,
		)

		newsURL := googleNewsURL(
			news.URL,
		)

		if newsTitle == "" ||
			len(newsTitle) > 256 ||
			newsURL == "" ||
			seenNews[newsURL] {
			continue
		}

		seenNews[newsURL] = true
		retainedNews++

		source := strings.TrimSpace(
			news.Source,
		)

		if len(source) > 96 {
			source = ""
		}

		fmt.Fprintf(
			&metadata,
			"\nRelated news: %s",
			newsTitle,
		)

		if source != "" {
			fmt.Fprintf(
				&metadata,
				" (%s)",
				source,
			)
		}

		fmt.Fprintf(
			&metadata,
			" — %s",
			newsURL,
		)
	}

	return model.CompactSignal(
		model.Signal{
			ID: "google-trends:" +
				hex.EncodeToString(sum[:16]),

			Source: model.Source{
				Name:   "Google Trends",
				Domain: "trends.google.com",
				URL:    link,
			},

			DiscoveryChannel: "google-trends",

			Title:       title,
			ClusterText: title,

			Text:        metadata.String(),
			URL:         link,
			PublishedAt: published,

			// Search volume is not equivalent to social likes,
			// posts or independent publishers. Do not inject
			// the approximate count into Engagement.Score.
		},
	)
}

// Accept explicit numeric offsets with RSS's optional single-digit day
// and colon-separated offset. Never substitute the fetch time.
func parseGoogleTrendTime(raw string) string {
	if published := parseTime(raw); published != "" {
		return published
	}
	for _, layout := range []string{
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 2 Jan 2006 15:04:05 -07:00",
		"2 Jan 2006 15:04:05 -0700",
	} {
		if at, err := time.Parse(layout, strings.TrimSpace(raw)); err == nil {
			return at.UTC().Format(time.RFC3339)
		}
	}
	return ""
}

type googleParseStats struct {
	Items, InvalidTitles, InvalidDates, InvalidSignals, Duplicates int
}

// Preserve the parser entry point for existing callers and fixtures.
func parseGoogleTrends(feed string, data []byte) ([]model.Signal, error) {
	values, _, err := parseGoogleTrendsWithStats(feed, data)
	return values, err
}

// Only RSS channel items are accepted. Distinguish an empty channel
// from an unexpected XML document and count discarded items.
func parseGoogleTrendsWithStats(feed string, data []byte) ([]model.Signal, googleParseStats, error) {
	var stats googleParseStats
	decoder := xml.NewDecoder(bytes.NewReader(data))
	out := make([]model.Signal, 0, maxGoogleTrendsItems)
	seen := map[string]bool{}
	region := googleTrendRegion(feed)
	depth := 0
	root, channel := false, false
	inChannel := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			if depth != 0 || !root || !channel {
				return nil, stats, fmt.Errorf("expected complete Google Trends RSS channel")
			}
			return out, stats, nil
		}
		if err != nil {
			return nil, stats, err
		}
		switch value := token.(type) {
		case xml.StartElement:
			depth++
			if depth > 32 {
				return nil, stats, fmt.Errorf("Google Trends XML depth exceeded")
			}
			if depth == 1 {
				if root || value.Name.Local != "rss" || value.Name.Space != "" {
					return nil, stats, fmt.Errorf("expected Google Trends RSS root")
				}
				root = true
			}
			if depth == 2 && value.Name.Local == "channel" && value.Name.Space == "" {
				if channel {
					return nil, stats, fmt.Errorf("multiple Google Trends RSS channels")
				}
				channel, inChannel = true, true
			}
			if depth != 3 || !inChannel || value.Name.Local != "item" || value.Name.Space != "" {
				continue
			}
			stats.Items++
			var item googleTrendItem
			if err := decoder.DecodeElement(&item, &value); err != nil {
				return nil, stats, err
			}
			depth--
			title := strings.TrimSpace(item.Title)
			if title == "" || len(title) > 512 {
				stats.InvalidTitles++
				continue
			}
			if parseGoogleTrendTime(item.PubDate) == "" {
				stats.InvalidDates++
				continue
			}
			signal, ok := googleTrendSignal(item, region)
			if !ok {
				stats.InvalidSignals++
				continue
			}
			if seen[signal.ID] {
				stats.Duplicates++
				continue
			}
			seen[signal.ID] = true
			out = append(out, signal)
			if len(out) == maxGoogleTrendsItems {
				return out, stats, nil
			}
		case xml.EndElement:
			if depth == 2 {
				inChannel = false
			}
			depth--
		}
	}
}
