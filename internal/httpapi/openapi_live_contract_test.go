package httpapi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrisbirster/trendinary/internal/history"
	"github.com/chrisbirster/trendinary/internal/ingest/bluesky"
	"github.com/chrisbirster/trendinary/internal/ingest/hackernews"
	"github.com/chrisbirster/trendinary/internal/sqlscript"
	"github.com/chrisbirster/trendinary/internal/store"
)

type contractRoundTripper func(
	*http.Request,
) (*http.Response, error)

func (f contractRoundTripper) RoundTrip(
	request *http.Request,
) (*http.Response, error) {
	return f(request)
}

func contractHTTPResponse(
	status int,
	body string,
) *http.Response {
	return &http.Response{
		StatusCode: status,

		Header: http.Header{
			"Content-Type": []string{
				"application/json",
			},
		},

		Body: io.NopCloser(
			strings.NewReader(body),
		),
	}
}

// contractMockSources replaces upstream clients
// through the existing Server option mechanism.
//
// No production dependency injection changes
// are necessary because this test belongs to
// the httpapi package.
func contractMockSources(
	fail bool,
) Option {
	return func(server *Server) {
		client := &http.Client{
			Transport: contractRoundTripper(
				func(request *http.Request) (*http.Response, error) {
					if fail {
						return contractHTTPResponse(
							503,
							`{"error":"fixture upstream failure"}`,
						), nil
					}

					switch {
					case request.URL.Host ==
						"hn.example.invalid":

						switch request.URL.Path {
						case "/v0/topstories.json":
							return contractHTTPResponse(
								200,
								`[123]`,
							), nil

						case "/v0/item/123.json":
							return contractHTTPResponse(
								200,
								`{
									"id":123,
									"by":"fixture-author",
									"score":42,
									"time":1796472000,
									"title":"Fixture database release",
									"type":"story",
									"url":"https://example.invalid/story",
									"descendants":7
								}`,
							), nil
						}

					case request.URL.Host ==
						"bsky.example.invalid" &&
						request.URL.Path ==
							"/xrpc/app.bsky.feed.searchPosts":

						return contractHTTPResponse(
							200,
							`{
								"hitsTotal":1,
								"posts":[
									{
										"uri":"at://did:plc:fixture/app.bsky.feed.post/example",
										"cid":"fixture-cid",
										"author":{
											"did":"did:plc:fixture",
											"handle":"fixture.example",
											"displayName":"Fixture account",
											"avatar":"https://example.invalid/avatar"
										},
										"record":{
											"text":"Vlogmas creator videos continue throughout December",
											"createdAt":"2026-12-05T12:00:00Z"
										},
										"likeCount":12,
										"replyCount":2,
										"repostCount":3,
										"quoteCount":1
									}
								]
							}`,
						), nil
					}

					return nil, fmt.Errorf(
						"unexpected contract fixture request",
					)
				},
			),
		}

		server.hn =
			hackernews.NewClientWithBaseURL(
				client,
				"https://hn.example.invalid/v0",
			)

		server.bluesky =
			bluesky.NewClientWithEndpoint(
				client,
				"https://bsky.example.invalid/xrpc/app.bsky.feed.searchPosts",
			)
	}
}

func TestOpenAPIContractLiveSources(
	t *testing.T,
) {
	handler := New(
		store.NewMemory(),
		http.NotFoundHandler(),
		contractMockSources(false),
	)

	h := newContractHarness(
		t,
		handler,
	)

	for _, path := range []string{
		"/api/v1/signals/hacker-news?limit=1",
		"/api/v1/signals/bluesky?q=vlogmas&limit=1",
	} {
		response := h.request(
			contractRequest{
				Path:   path,
				Status: 200,
			},
		)

		values, ok := response["data"].([]any)

		if !ok || len(values) != 1 {
			t.Fatalf(
				"%s: expected one normalized fixture signal",
				path,
			)
		}
	}
}

func TestOpenAPIContractUpstreamFailures(
	t *testing.T,
) {
	handler := New(
		store.NewMemory(),
		http.NotFoundHandler(),
		contractMockSources(true),
	)

	h := newContractHarness(
		t,
		handler,
	)

	h.request(
		contractRequest{
			Path:   "/api/v1/signals/hacker-news?limit=1",
			Status: 502,
		},
	)

	h.request(
		contractRequest{
			Path:   "/api/v1/signals/bluesky?q=vlogmas&limit=1",
			Status: 502,
		},
	)
}

func TestOpenAPIContractBlueskyMissingHitsTotal(
	t *testing.T,
) {
	client := &http.Client{
		Transport: contractRoundTripper(
			func(request *http.Request) (*http.Response, error) {
				return contractHTTPResponse(
					200,
					`{"posts":[]}`,
				), nil
			},
		),
	}

	handler := New(
		store.NewMemory(),
		http.NotFoundHandler(),

		func(server *Server) {
			server.bluesky =
				bluesky.NewClientWithEndpoint(
					client,
					"https://bsky.example.invalid/search",
				)
		},
	)

	h := newContractHarness(
		t,
		handler,
	)

	response := h.request(
		contractRequest{
			Path:   "/api/v1/signals/bluesky?q=vlogmas",
			Status: 200,
		},
	)

	meta, err := contractChild(
		response,
		"meta",
	)

	if err != nil {
		t.Fatal(err)
	}

	value, exists := meta["hits_total"]

	if !exists || value != nil {
		t.Fatalf(
			"missing upstream hit count must be represented as null",
		)
	}
}

func openContractManagedHistory(
	t *testing.T,
) *history.Store {
	t.Helper()

	path := filepath.Join(
		t.TempDir(),
		"contract.db",
	)

	admin, err := history.OpenAdminExisting(
		path,
	)

	if err != nil {
		t.Fatal(err)
	}

	migrations, err := filepath.Glob(
		filepath.Join(
			"..",
			"..",
			"migrations",
			"*.sql",
		),
	)

	if err != nil {
		_ = admin.Close()
		t.Fatal(err)
	}

	if len(migrations) == 0 {
		_ = admin.Close()

		t.Fatal(
			"no migration fixtures found",
		)
	}

	for _, path := range migrations {
		data, err := os.ReadFile(path)

		if err != nil {
			_ = admin.Close()
			t.Fatal(err)
		}

		up := strings.SplitN(
			string(data),
			"-- +goose Down",
			2,
		)[0]

		if err := sqlscript.Execute(
			context.Background(),
			admin.DB(),
			up,
		); err != nil {
			_ = admin.Close()

			t.Fatalf(
				"apply fixture migration %s: %v",
				filepath.Base(path),
				err,
			)
		}
	}

	if err := admin.Close(); err != nil {
		t.Fatal(err)
	}

	historical, err := history.OpenExisting(
		path,
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = historical.Close()
	})

	return historical
}

func TestOpenAPIContractReadiness(
	t *testing.T,
) {
	historical :=
		openContractManagedHistory(t)

	handler := New(
		store.NewMemory(),
		http.NotFoundHandler(),
		WithHistory(historical),
	)

	h := newContractHarness(
		t,
		handler,
	)

	h.request(
		contractRequest{
			Path:   "/api/v1/readyz",
			Status: 200,
			Cache:  "no-store",
		},
	)

	if err := historical.Close(); err != nil {
		t.Fatal(err)
	}

	h.request(
		contractRequest{
			Path:   "/api/v1/readyz",
			Status: 503,
			Cache:  "no-store",
		},
	)
}
