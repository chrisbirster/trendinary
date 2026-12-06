package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/ingest/mastodon"
	"github.com/chrisbirster/trendinary/internal/scanner"
)

func TestMastodonConfigurationDefaultsOff(
	t *testing.T,
) {
	for _, raw := range []string{
		"",
		" ",
		",,,",
	} {
		values, err := configuredMastodonSources(
			raw,
			false,
			"",
			"",
			nil,
		)

		if err != nil || len(values) != 0 {
			t.Fatalf(
				"default configuration enabled sources: %v %v",
				values,
				err,
			)
		}
	}
}

func TestMastodonDisabledOverridesConfiguration(
	t *testing.T,
) {
	values, err := configuredMastodonSources(
		"mastodon.social",
		true,
		"",
		"",
		nil,
	)

	if err != nil || len(values) != 0 {
		t.Fatalf(
			"disabled configuration enabled sources: %v %v",
			values,
			err,
		)
	}
}

func TestMastodonBareHostnameConfiguration(
	t *testing.T,
) {
	values, err := configuredMastodonSources(
		"mastodon.social",
		false,
		"",
		"",
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(values) != 3 {
		t.Fatalf(
			"sources=%d, want 3",
			len(values),
		)
	}

	expected := map[string]string{
		"mastodon:mastodon.social:tags": "https://mastodon.social/api/v1/trends/tags",

		"mastodon:mastodon.social:statuses": "https://mastodon.social/api/v1/trends/statuses",

		"mastodon:mastodon.social:links": "https://mastodon.social/api/v1/trends/links",
	}

	for _, registration := range values {
		meta := registration.meta

		if want := expected[meta.ID]; want != meta.URL {
			t.Fatalf(
				"unexpected source: %+v",
				meta,
			)
		}

		if meta.Cadence != 30*time.Minute {
			t.Fatalf(
				"incorrect cadence: %v",
				meta.Cadence,
			)
		}

		if meta.StartImmediately {
			t.Fatal(
				"startup request spreading disabled",
			)
		}

		if meta.DiscoveryTimeout !=
			mastodonDiscoveryTimeout {
			t.Fatalf(
				"unexpected timeout: %v",
				meta.DiscoveryTimeout,
			)
		}

		delete(expected, meta.ID)
	}

	if len(expected) != 0 {
		t.Fatalf(
			"missing expected endpoints: %v",
			expected,
		)
	}
}

func TestMastodonHTTPSOriginConfiguration(
	t *testing.T,
) {
	values, err := configuredMastodonSources(
		"https://mastodon.social/",
		false,
		"",
		"",
		nil,
	)

	if err != nil || len(values) != 3 {
		t.Fatalf(
			"HTTPS origin configuration failed: %v",
			err,
		)
	}
}

func TestMastodonDuplicateInstancesDeduplicate(
	t *testing.T,
) {
	values, err := configuredMastodonSources(
		"mastodon.social,https://mastodon.social/",
		false,
		"",
		"",
		nil,
	)

	if err != nil || len(values) != 3 {
		t.Fatalf(
			"duplicate instances not deduplicated: %d %v",
			len(values),
			err,
		)
	}
}

func TestMastodonTwoInstanceMaximum(
	t *testing.T,
) {
	values, err := configuredMastodonSources(
		"mastodon.social,example.social",
		false,
		"",
		"",
		nil,
	)

	if err != nil || len(values) != 6 {
		t.Fatalf(
			"two instances failed: %d %v",
			len(values),
			err,
		)
	}
}

func TestMastodonThirdInstanceRejected(
	t *testing.T,
) {
	values, err := configuredMastodonSources(
		"mastodon.social,one.example,two.example",
		false,
		"",
		"",
		nil,
	)

	if err == nil || len(values) != 0 {
		t.Fatal(
			"invalid configuration partially enabled",
		)
	}
}

func TestMastodonInvalidOriginFailsClosed(
	t *testing.T,
) {
	for _, raw := range []string{
		"http://mastodon.social",
		"localhost",
		"127.0.0.1",
		"private.local",
		"mastodon.social:443",
		"mastodon.social/path",
		"mastodon.social?token=test",
		"https://user:password@mastodon.social",
		"mastodon.social,http://invalid.example",
	} {
		t.Run(raw, func(t *testing.T) {
			values, err := configuredMastodonSources(
				raw,
				false,
				"",
				"",
				nil,
			)

			if err == nil || len(values) != 0 {
				t.Fatalf(
					"invalid configuration accepted: %v",
					values,
				)
			}
		})
	}
}

func TestMastodonConfigurationByteBudget(
	t *testing.T,
) {
	_, err := mastodonApprovedOrigins(
		strings.Repeat("a", 1025),
	)

	if err == nil {
		t.Fatal(
			"oversized configuration accepted",
		)
	}
}

func TestMastodonMachineSelector(
	t *testing.T,
) {
	values, err := configuredMastodonSources(
		"mastodon.social",
		false,
		"machine-a",
		"machine-b",
		nil,
	)

	if err != nil || len(values) != 0 {
		t.Fatal(
			"non-selected machine enabled pilot",
		)
	}

	values, err = configuredMastodonSources(
		"mastodon.social",
		false,
		"machine-b",
		"machine-b",
		nil,
	)

	if err != nil || len(values) != 3 {
		t.Fatal(
			"selected machine did not enable pilot",
		)
	}
}

func TestMastodonMachineSelectorFailsClosedWithoutID(
	t *testing.T,
) {
	values, err := configuredMastodonSources(
		"mastodon.social",
		false,
		"",
		"machine-b",
		nil,
	)

	if err != nil || len(values) != 0 {
		t.Fatal(
			"missing machine identity bypassed selector",
		)
	}
}

func TestRegisterMastodonSourcesUsesEnvironment(
	t *testing.T,
) {
	t.Setenv(
		"TRENDINARY_MASTODON_INSTANCES",
		"mastodon.social",
	)

	t.Setenv(
		"TRENDINARY_MASTODON_DISABLED",
		"",
	)

	t.Setenv(
		"TRENDINARY_MASTODON_MACHINE_ID",
		"",
	)

	t.Setenv(
		"FLY_MACHINE_ID",
		"",
	)

	count := 0

	registerMastodonSources(
		func(
			source scanner.DiscoverySource,
			meta scanner.SourceMetadata,
		) {
			count++

			if source == nil {
				t.Fatal(
					"registered nil source",
				)
			}

			if meta.Policy !=
				"operator-approved-public-api" {
				t.Fatalf(
					"unexpected policy: %s",
					meta.Policy,
				)
			}
		},
	)

	if count != 3 {
		t.Fatalf(
			"registered %d sources, want 3",
			count,
		)
	}
}

type mastodonTestTransport func(
	*http.Request,
) (*http.Response, error)

func (f mastodonTestTransport) RoundTrip(
	request *http.Request,
) (*http.Response, error) {
	return f(request)
}

func mastodonTestResponse(
	status int,
	body string,
) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),

		Body: io.NopCloser(
			strings.NewReader(body),
		),
	}
}

func TestMastodonMinimumPollInterval(
	t *testing.T,
) {
	var requests atomic.Int64

	client := &http.Client{
		Transport: mastodonTestTransport(
			func(
				request *http.Request,
			) (*http.Response, error) {
				requests.Add(1)

				if request.URL.Path ==
					"/robots.txt" {
					return mastodonTestResponse(
						200,
						"User-agent: *\nDisallow: /admin/",
					), nil
				}

				if request.URL.Path !=
					"/api/v1/trends/tags" {
					t.Fatalf(
						"unexpected endpoint: %s",
						request.URL,
					)
				}

				if request.URL.Query().Get("limit") !=
					"10" {
					t.Fatal(
						"missing result limit",
					)
				}

				return mastodonTestResponse(
					200,
					"[]",
				), nil
			},
		),
	}

	source, err := mastodon.New(
		client,
		"https://mastodon.social",
		mastodon.Tags,
	)

	if err != nil {
		t.Fatal(err)
	}

	guard := newMastodonPollGuard(source)

	now := time.Date(
		2026,
		12,
		5,
		18,
		0,
		0,
		0,
		time.UTC,
	)

	guard.now = func() time.Time {
		return now
	}

	if _, err := guard.Discover(
		context.Background(),
	); err != nil {
		t.Fatal(err)
	}

	if got := requests.Load(); got != 2 {
		t.Fatalf(
			"requests=%d, want robots + trends",
			got,
		)
	}

	now = now.Add(time.Minute)

	if _, err := guard.Discover(
		context.Background(),
	); err == nil {
		t.Fatal(
			"early polling attempt accepted",
		)
	}

	if got := requests.Load(); got != 2 {
		t.Fatalf(
			"early attempt issued HTTP request: %d",
			got,
		)
	}

	now = now.Add(29 * time.Minute)

	if _, err := guard.Discover(
		context.Background(),
	); err != nil {
		t.Fatal(err)
	}

	if got := requests.Load(); got != 4 {
		t.Fatalf(
			"requests=%d, want 4",
			got,
		)
	}
}

func TestMastodonFailedPollStillConsumesInterval(
	t *testing.T,
) {
	var requests atomic.Int64

	client := &http.Client{
		Transport: mastodonTestTransport(
			func(
				request *http.Request,
			) (*http.Response, error) {
				requests.Add(1)

				return mastodonTestResponse(
					503,
					"",
				), nil
			},
		),
	}

	source, err := mastodon.New(
		client,
		"https://mastodon.social",
		mastodon.Tags,
	)

	if err != nil {
		t.Fatal(err)
	}

	guard := newMastodonPollGuard(source)

	now := time.Now()

	guard.now = func() time.Time {
		return now
	}

	if _, err := guard.Discover(
		context.Background(),
	); err == nil {
		t.Fatal("expected first poll failure")
	}

	now = now.Add(time.Minute)

	if _, err := guard.Discover(
		context.Background(),
	); err == nil {
		t.Fatal(
			"failed poll bypassed minimum interval",
		)
	}

	if got := requests.Load(); got != 1 {
		t.Fatalf(
			"early retry issued HTTP request: %d",
			got,
		)
	}
}

func TestMastodonCanceledContextMakesNoRequests(
	t *testing.T,
) {
	var requests atomic.Int64

	client := &http.Client{
		Transport: mastodonTestTransport(
			func(
				request *http.Request,
			) (*http.Response, error) {
				requests.Add(1)

				return mastodonTestResponse(
					200,
					"[]",
				), nil
			},
		),
	}

	source, err := mastodon.New(
		client,
		"https://mastodon.social",
		mastodon.Tags,
	)

	if err != nil {
		t.Fatal(err)
	}

	guard := newMastodonPollGuard(source)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	if _, err := guard.Discover(ctx); err == nil {
		t.Fatal(
			"canceled context accepted",
		)
	}

	if requests.Load() != 0 {
		t.Fatal(
			"canceled context issued HTTP requests",
		)
	}
}

func TestMastodonConcurrentPollDoesNotOverlap(
	t *testing.T,
) {
	var requests atomic.Int64

	entered := make(chan struct{})
	release := make(chan struct{})

	client := &http.Client{
		Transport: mastodonTestTransport(
			func(
				request *http.Request,
			) (*http.Response, error) {
				requests.Add(1)

				if request.URL.Path ==
					"/robots.txt" {
					close(entered)
					<-release

					return mastodonTestResponse(
						404,
						"",
					), nil
				}

				return mastodonTestResponse(
					200,
					"[]",
				), nil
			},
		),
	}

	source, err := mastodon.New(
		client,
		"https://mastodon.social",
		mastodon.Tags,
	)

	if err != nil {
		t.Fatal(err)
	}

	guard := newMastodonPollGuard(source)

	done := make(chan error, 1)

	go func() {
		_, err := guard.Discover(
			context.Background(),
		)

		done <- err
	}()

	select {
	case <-entered:

	case <-time.After(time.Second):
		close(release)
		t.Fatal(
			"first request did not start",
		)
	}

	_, overlappingErr := guard.Discover(
		context.Background(),
	)

	close(release)

	if err := <-done; err != nil {
		t.Fatal(err)
	}

	if overlappingErr == nil {
		t.Fatal(
			"overlapping poll accepted",
		)
	}

	if got := requests.Load(); got != 2 {
		t.Fatalf(
			"requests=%d, want 2",
			got,
		)
	}
}

func TestApprovedProductionMastodonPair(t *testing.T) {
 data, err := os.ReadFile("../../fly.toml")
 if err != nil { t.Fatal(err) }
 const pair = "mastodon.social,mastodon.online"
 if !strings.Contains(string(data), "TRENDINARY_MASTODON_INSTANCES = \""+pair+"\"") { t.Fatal("approved pair missing") }
 values, err := configuredMastodonSources(pair,false,"machine-a","machine-a",nil)
 if err != nil || len(values)!=6 { t.Fatalf("pair: %d %v",len(values),err) }
 seen:=map[string]bool{}
 for _,v:=range values {
  if seen[v.meta.ID] || v.meta.Cadence!=30*time.Minute || v.meta.DiscoveryTimeout!=mastodonDiscoveryTimeout { t.Fatalf("invalid registration %+v",v.meta) }
  seen[v.meta.ID]=true
 }
 for _,host:=range []string{"mastodon.social","mastodon.online"} {
  for _,kind:=range []string{"tags","statuses","links"} {
   if !seen["mastodon:"+host+":"+kind] {t.Fatal("missing endpoint",host,kind)}
  }
 }
}
