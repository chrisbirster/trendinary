package mastodon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/ingest/httpbudget"
)

type roundTripFunc func(
	*http.Request,
) (*http.Response, error)

func (f roundTripFunc) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	return f(req)
}

func response(
	status int,
	body string,
) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func testSource(
	t *testing.T,
	kind Kind,
	transport roundTripFunc,
) *Source {
	t.Helper()

	source, err := New(
		&http.Client{
			Transport: transport,
		},
		"https://mastodon.example",
		kind,
	)

	if err != nil {
		t.Fatal(err)
	}

	return source
}

func TestApprovedInstances(t *testing.T) {
	got, err := ApprovedInstances(
		"https://one.example, https://two.example/",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 ||
		got[1] != "https://two.example" {
		t.Fatalf(
			"unexpected instances: %+v",
			got,
		)
	}
}

func TestEmptyApprovalDisablesPilot(t *testing.T) {
	got, err := ApprovedInstances("")

	if err != nil || len(got) != 0 {
		t.Fatalf(
			"instances=%v error=%v",
			got,
			err,
		)
	}
}

func TestApprovalDeduplicatesInstances(t *testing.T) {
	got, err := ApprovedInstances(
		"https://one.example,https://one.example/",
	)

	if err != nil || len(got) != 1 {
		t.Fatalf(
			"instances=%v error=%v",
			got,
			err,
		)
	}
}

func TestApprovalRejectsThirdInstance(t *testing.T) {
	_, err := ApprovedInstances(
		"https://one.example," +
			"https://two.example," +
			"https://three.example",
	)

	if err == nil {
		t.Fatal("expected instance limit rejection")
	}
}

func TestApprovalRejectsUnsafeOrigins(t *testing.T) {
	for _, value := range []string{
		"http://mastodon.example",
		"https://127.0.0.1",
		"https://localhost",
		"https://private.local",
		"https://mastodon.example:8443",
		"https://user:password@mastodon.example",
		"https://mastodon.example/path",
		"https://mastodon.example?token=test",
	} {
		t.Run(value, func(t *testing.T) {
			if _, err := ApprovedInstances(value); err == nil {
				t.Fatal("unsafe origin accepted")
			}
		})
	}
}

func TestRobotsDisallow(t *testing.T) {
	data := `
User-agent: *
Disallow: /api/
`

	if robotsPermitted(
		data,
		"/api/v1/trends/tags",
	) {
		t.Fatal("disallowed API accepted")
	}
}

func TestRobotsSpecificAgentDisallow(t *testing.T) {
	data := `
User-agent: *
Disallow: /private/

User-agent: Trendinary
Disallow: /api/v1/trends/
`

	if robotsPermitted(
		data,
		"/api/v1/trends/statuses",
	) {
		t.Fatal("specific restriction ignored")
	}
}

func TestRobotsUnrelatedPath(t *testing.T) {
	data := `
User-agent: *
Disallow: /admin/
`

	if !robotsPermitted(
		data,
		"/api/v1/trends/links",
	) {
		t.Fatal("unrelated restriction blocked API")
	}
}

func TestRobotsComplexRestrictionFailsClosed(
	t *testing.T,
) {
	data := `
User-agent: *
Disallow: /api/*/trends/
`

	if robotsPermitted(
		data,
		"/api/v1/trends/tags",
	) {
		t.Fatal("ambiguous restriction accepted")
	}
}

func TestDiscoverTags(t *testing.T) {
	calls := 0

	source := testSource(
		t,
		Tags,
		func(req *http.Request) (*http.Response, error) {
			calls++

			switch req.URL.Path {
			case "/robots.txt":
				return response(
					200,
					"User-agent: *\nDisallow: /admin/",
				), nil

			case "/api/v1/trends/tags":
				if req.URL.Query().Get("limit") != "10" {
					t.Fatal("missing result limit")
				}

				return response(200, `[
					{
						"name": "Vlogmas",
						"url": "https://mastodon.example/tags/vlogmas",
						"history": [
							{
								"day": "1796428800",
								"uses": "42",
								"accounts": "31"
							}
						]
					}
				]`), nil

			default:
				t.Fatalf(
					"unexpected request: %s",
					req.URL,
				)

				return nil, nil
			}
		},
	)

	values, err := source.Discover(
		context.Background(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if calls != 2 || len(values) != 1 {
		t.Fatalf(
			"calls=%d values=%+v",
			calls,
			values,
		)
	}

	got := values[0]

	if got.Title != "#vlogmas" ||
		got.ClusterText != "vlogmas" ||
		got.DiscoveryChannel != "mastodon" {
		t.Fatalf(
			"unexpected normalized tag: %+v",
			got,
		)
	}

	if !strings.Contains(
		got.Text,
		"31 accounts",
	) {
		t.Fatal(
			"instance attention metadata missing",
		)
	}

	if got.Engagement.Score != 0 {
		t.Fatal(
			"instance metrics became synthetic engagement",
		)
	}
}

func TestRobotsDenialPreventsAPIRequest(t *testing.T) {
	calls := 0

	source := testSource(
		t,
		Tags,
		func(req *http.Request) (*http.Response, error) {
			calls++

			if req.URL.Path != "/robots.txt" {
				t.Fatal("API requested despite denial")
			}

			return response(
				200,
				"User-agent: *\nDisallow: /api/",
			), nil
		},
	)

	_, err := source.Discover(
		context.Background(),
	)

	if !errors.Is(err, ErrRobotsDenied) {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if calls != 1 {
		t.Fatalf(
			"requests=%d, want 1",
			calls,
		)
	}
}

func TestOversizedResponseRejected(t *testing.T) {
	source := testSource(
		t,
		Statuses,
		func(req *http.Request) (*http.Response, error) {
			if req.URL.Path == "/robots.txt" {
				return response(404, ""), nil
			}

			return response(
				200,
				strings.Repeat(
					"x",
					MaxResponseBytes+1,
				),
			), nil
		},
	)

	_, err := source.Discover(
		context.Background(),
	)

	if !errors.Is(
		err,
		httpbudget.ErrResponseTooLarge,
	) {
		t.Fatalf(
			"oversized response error=%v",
			err,
		)
	}
}

func TestResultCountCannotExceedBudget(t *testing.T) {
	source := testSource(
		t,
		Tags,
		func(req *http.Request) (*http.Response, error) {
			if req.URL.Path == "/robots.txt" {
				return response(404, ""), nil
			}

			entries := make([]string, 11)

			for i := range entries {
				entries[i] = fmt.Sprintf(
					`{
						"name":"tag%d",
						"url":"https://mastodon.example/tags/tag%d"
					}`,
					i,
					i,
				)
			}

			return response(
				200,
				"["+strings.Join(entries, ",")+"]",
			), nil
		},
	)

	if _, err := source.Discover(
		context.Background(),
	); err == nil {
		t.Fatal("oversized result array accepted")
	}
}

func TestRateLimitIsNotRetried(t *testing.T) {
	calls := 0

	source := testSource(
		t,
		Links,
		func(req *http.Request) (*http.Response, error) {
			calls++

			if req.URL.Path == "/robots.txt" {
				return response(404, ""), nil
			}

			return response(429, ""), nil
		},
	)

	_, err := source.Discover(
		context.Background(),
	)

	if err == nil ||
		!strings.Contains(err.Error(), "429") {
		t.Fatalf(
			"expected rate-limit error, got %v",
			err,
		)
	}

	if calls != 2 {
		t.Fatal("rate-limited request retried")
	}
}

func TestFederatedCopiesShareCanonicalIdentity(
	t *testing.T,
) {
	first, err := New(
		nil,
		"https://one.example",
		Statuses,
	)

	if err != nil {
		t.Fatal(err)
	}

	second, err := New(
		nil,
		"https://two.example",
		Statuses,
	)

	if err != nil {
		t.Fatal(err)
	}

	entry := trendEntry{
		URI:        "https://origin.example/users/a/statuses/123",
		URL:        "https://origin.example/@a/123",
		Visibility: "public",
		CreatedAt: time.Now().UTC().
			Format(time.RFC3339),
		Content: "<p>Spotify Wrapped twin challenge continues.</p>",
	}

	entry.Account.URL =
		"https://origin.example/@a"

	a, ok := first.normalize(entry)

	if !ok {
		t.Fatal("first status rejected")
	}

	b, ok := second.normalize(entry)

	if !ok {
		t.Fatal("second status rejected")
	}

	if a.ID != b.ID {
		t.Fatal(
			"federated copies manufactured different identities",
		)
	}
}

func TestPrivateAndSensitiveStatusesAreExcluded(
	t *testing.T,
) {
	source, err := New(
		nil,
		"https://mastodon.example",
		Statuses,
	)

	if err != nil {
		t.Fatal(err)
	}

	entry := trendEntry{
		Visibility: "private",
		Sensitive:  false,
	}

	if _, ok := source.normalize(entry); ok {
		t.Fatal("private status accepted")
	}

	entry.Visibility = "public"
	entry.Sensitive = true

	if _, ok := source.normalize(entry); ok {
		t.Fatal("sensitive status accepted")
	}
}

func TestHTMLTextExtraction(t *testing.T) {
	got := plainText(
		"<p>Spotify <strong>Wrapped</strong> twin</p>" +
			"<script>do not retain</script>",
	)

	if !strings.Contains(got, "Wrapped") ||
		strings.Contains(got, "<strong>") ||
		strings.Contains(got, "do not retain") {
		t.Fatalf(
			"unexpected plain text %q",
			got,
		)
	}
}

func TestPlainTextBudget(t *testing.T) {
	got := plainText(
		"<p>" +
			strings.Repeat("a", 8000) +
			"</p>",
	)

	if len(got) > MaxTextBytes {
		t.Fatal("text budget exceeded")
	}
}

func TestRedirectIsNotFollowed(t *testing.T) {
	source, err := New(
		nil,
		"https://mastodon.example",
		Tags,
	)

	if err != nil {
		t.Fatal(err)
	}

	if err := source.client.CheckRedirect(
		nil,
		nil,
	); err != http.ErrUseLastResponse {
		t.Fatal("redirect following enabled")
	}
}

func TestRequestDeadlineIsBounded(t *testing.T) {
	source, err := New(
		nil,
		"https://mastodon.example",
		Tags,
	)

	if err != nil {
		t.Fatal(err)
	}

	if source.client.Timeout != RequestTimeout {
		t.Fatal("request timeout not configured")
	}
}
