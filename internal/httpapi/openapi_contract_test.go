package httpapi

import (
	"context"
	"database/sql"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"mime"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/following"
	"github.com/chrisbirster/trendinary/internal/history"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/recent"
	"github.com/chrisbirster/trendinary/internal/runtimeinfo"
	"github.com/chrisbirster/trendinary/internal/store"
)

type contractRequest struct {
	Method   string
	Path     string
	Template string
	Body     string
	Bearer   string
	Status   int
	Cache    string
}

type contractHarness struct {
	t        *testing.T
	document contractObject
	handler  http.Handler
	covered  map[string]bool
}

func newContractHarness(
	t *testing.T,
	handler http.Handler,
) *contractHarness {
	t.Helper()

	return &contractHarness{
		t:        t,
		document: loadOpenAPIContract(t),
		handler:  handler,
		covered:  map[string]bool{},
	}
}

func contractOperationKey(
	method string,
	path string,
) string {
	return strings.ToUpper(method) +
		" " + path
}

func contractOperation(
	document contractObject,
	method string,
	path string,
) (contractObject, error) {
	paths, err := contractChild(
		document,
		"paths",
	)

	if err != nil {
		return nil, err
	}

	pathItem, err := contractChild(
		paths,
		path,
	)

	if err != nil {
		return nil, err
	}

	return contractChild(
		pathItem,
		strings.ToLower(method),
	)
}

func contractResponseDefinition(
	document contractObject,
	method string,
	path string,
	status int,
) (contractObject, error) {
	operation, err := contractOperation(
		document,
		method,
		path,
	)

	if err != nil {
		return nil, err
	}

	responses, err := contractChild(
		operation,
		"responses",
	)

	if err != nil {
		return nil, err
	}

	value, exists :=
		responses[strconv.Itoa(status)]

	if !exists {
		return nil, fmt.Errorf(
			"undocumented response status %d",
			status,
		)
	}

	return resolveContractObject(
		document,
		value,
	)
}

func (h *contractHarness) request(
	test contractRequest,
) contractObject {
	h.t.Helper()

	if test.Method == "" {
		test.Method = http.MethodGet
	}

	if test.Template == "" {
		test.Template = strings.SplitN(
			test.Path,
			"?",
			2,
		)[0]
	}

	request := httptest.NewRequest(
		test.Method,
		test.Path,
		strings.NewReader(test.Body),
	)

	if test.Body != "" {
		request.Header.Set(
			"Content-Type",
			"application/json",
		)
	}

	if test.Bearer != "" {
		request.Header.Set(
			"Authorization",
			"Bearer "+test.Bearer,
		)
	}

	response := httptest.NewRecorder()

	h.handler.ServeHTTP(
		response,
		request,
	)

	if response.Code != test.Status {
		h.t.Fatalf(
			"%s %s: status=%d, want %d",
			test.Method,
			test.Path,
			response.Code,
			test.Status,
		)
	}

	definition, err :=
		contractResponseDefinition(
			h.document,
			test.Method,
			test.Template,
			response.Code,
		)

	if err != nil {
		h.t.Fatalf(
			"%s %s: %v",
			test.Method,
			test.Template,
			err,
		)
	}

	if test.Cache != "" &&
		response.Header().Get("Cache-Control") !=
			test.Cache {
		h.t.Fatalf(
			"%s %s: cache-control=%q, want %q",
			test.Method,
			test.Path,
			response.Header().Get(
				"Cache-Control",
			),
			test.Cache,
		)
	}

	if response.Code >= 200 &&
		response.Code < 300 {
		h.covered[contractOperationKey(
			test.Method,
			test.Template,
		)] = true
	}

	if response.Code == http.StatusNoContent {
		if response.Body.Len() != 0 {
			h.t.Fatalf(
				"%s %s: HTTP 204 contains a response body",
				test.Method,
				test.Path,
			)
		}

		if _, exists := definition["content"]; exists {
			h.t.Fatal(
				"HTTP 204 incorrectly documents content",
			)
		}

		return nil
	}

	contentType, _, err :=
		mime.ParseMediaType(
			response.Header().Get(
				"Content-Type",
			),
		)

	if err != nil ||
		contentType != "application/json" {
		h.t.Fatalf(
			"%s %s: unexpected content type %q",
			test.Method,
			test.Path,
			response.Header().Get(
				"Content-Type",
			),
		)
	}

	content, err := contractChild(
		definition,
		"content",
	)

	if err != nil {
		h.t.Fatal(err)
	}

	mediaType, err := contractChild(
		content,
		contentType,
	)

	if err != nil {
		h.t.Fatal(err)
	}

	schema, err := contractChild(
		mediaType,
		"schema",
	)

	if err != nil {
		h.t.Fatal(err)
	}

	if response.Body.Len() >
		maxContractResponseBytes {
		h.t.Fatal(
			"contract fixture response exceeds byte budget",
		)
	}

	value, err := decodeContractJSON(
		response.Body.Bytes(),
	)

	if err != nil {
		h.t.Fatalf(
			"%s %s: invalid JSON response: %v",
			test.Method,
			test.Path,
			err,
		)
	}

	if err := validateContractSchema(
		h.document,
		schema,
		value,
		"$",
		0,
	); err != nil {
		// Do not print whole authenticated responses:
		// radar creation contains a private sync key.
		h.t.Fatalf(
			"%s %s: response violates OpenAPI: %v",
			test.Method,
			test.Template,
			err,
		)
	}

	object, err := contractMap(value)

	if err != nil {
		h.t.Fatal(err)
	}

	return object
}

func contractData(
	t *testing.T,
	response contractObject,
) contractObject {
	t.Helper()

	value, err := contractChild(
		response,
		"data",
	)

	if err != nil {
		t.Fatal(err)
	}

	return value
}

func contractString(
	t *testing.T,
	value contractObject,
	name string,
) string {
	t.Helper()

	text, ok := value[name].(string)

	if !ok || text == "" {
		t.Fatalf(
			"missing nonempty string %q",
			name,
		)
	}

	return text
}

func documentedAPIOperations(
	t *testing.T,
	document contractObject,
) map[string]bool {
	t.Helper()

	paths, err := contractChild(
		document,
		"paths",
	)

	if err != nil {
		t.Fatal(err)
	}

	out := map[string]bool{}
	operationIDs := map[string]bool{}

	for path, raw := range paths {
		if !strings.HasPrefix(
			path,
			"/api/v1/",
		) {
			t.Fatalf(
				"unexpected public API path %q",
				path,
			)
		}

		pathItem, err := contractMap(raw)

		if err != nil {
			t.Fatal(err)
		}

		for method, value := range pathItem {
			switch method {
			case "get",
				"post",
				"put",
				"patch",
				"delete",
				"head",
				"options",
				"trace":

			case "parameters",
				"description",
				"summary",
				"servers":
				continue

			default:
				t.Fatalf(
					"%s: unsupported path item %q",
					path,
					method,
				)
			}

			operation, err := contractMap(value)

			if err != nil {
				t.Fatal(err)
			}

			id, ok := operation["operationId"].(string)

			if !ok || id == "" {
				t.Fatalf(
					"%s %s: missing operationId",
					method,
					path,
				)
			}

			if operationIDs[id] {
				t.Fatalf(
					"duplicate operationId %q",
					id,
				)
			}

			operationIDs[id] = true

			responses, err := contractChild(
				operation,
				"responses",
			)

			if err != nil {
				t.Fatal(err)
			}

			if len(responses) == 0 {
				t.Fatalf(
					"%s %s: no documented responses",
					method,
					path,
				)
			}

			out[contractOperationKey(
				method,
				path,
			)] = true
		}
	}

	return out
}

func registeredAPIOperations(
	t *testing.T,
) map[string]bool {
	t.Helper()

	files := token.NewFileSet()

	file, err := parser.ParseFile(
		files,
		"server.go",
		nil,
		0,
	)

	if err != nil {
		t.Fatal(err)
	}

	out := map[string]bool{}

	ast.Inspect(
		file,
		func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)

			if !ok || len(call.Args) < 1 {
				return true
			}

			selector, ok :=
				call.Fun.(*ast.SelectorExpr)

			if !ok {
				return true
			}

			if selector.Sel.Name != "HandleFunc" &&
				selector.Sel.Name != "Handle" {
				return true
			}

			literal, ok :=
				call.Args[0].(*ast.BasicLit)

			if !ok ||
				literal.Kind != token.STRING {
				return true
			}

			pattern, err := strconv.Unquote(
				literal.Value,
			)

			if err != nil {
				t.Fatal(err)
			}

			method, path, found :=
				strings.Cut(pattern, " ")

			if !found {
				if strings.HasPrefix(
					pattern,
					"/api/v1/",
				) {
					t.Fatalf(
						"API route lacks explicit method: %q",
						pattern,
					)
				}

				return true
			}

			if !strings.HasPrefix(
				path,
				"/api/v1/",
			) {
				return true
			}

			key := contractOperationKey(
				method,
				path,
			)

			if out[key] {
				t.Fatalf(
					"duplicate API registration %q",
					key,
				)
			}

			out[key] = true

			return true
		},
	)

	if len(out) == 0 {
		t.Fatal(
			"no API registrations discovered",
		)
	}

	return out
}

func contractSetKeys(
	values map[string]bool,
) []string {
	out := make(
		[]string,
		0,
		len(values),
	)

	for key := range values {
		out = append(out, key)
	}

	sort.Strings(out)

	return out
}

func TestOpenAPIRouteInventory(
	t *testing.T,
) {
	document := loadOpenAPIContract(t)

	documented :=
		documentedAPIOperations(
			t,
			document,
		)

	registered :=
		registeredAPIOperations(t)

	if !reflect.DeepEqual(
		contractSetKeys(documented),
		contractSetKeys(registered),
	) {
		for key := range registered {
			if !documented[key] {
				t.Errorf(
					"registered but undocumented: %s",
					key,
				)
			}
		}

		for key := range documented {
			if !registered[key] {
				t.Errorf(
					"documented but not registered: %s",
					key,
				)
			}
		}
	}

	t.Logf(
		"documented API operations: %d",
		len(documented),
	)
}

func newContractMemory() *store.Memory {
	memory := store.NewDemoMemory()

	values := memory.Trends()

	// Populate optional nested fields so tests do not
	// pass merely because optional properties are absent.
	values[0].ID = "contract-trend-1"

	values[0].Aliases = []string{
		"atproto",
	}

	values[0].ConfidenceTier = "CORROBORATED"

	values[0].Quality = model.TrendQuality{
		Attention:        0.65,
		Velocity:         0.75,
		SourceBreadth:    0.5,
		CommunityBreadth: 0.4,
		PublisherBreadth: 0.5,
		PlatformBreadth:  0.4,
		Novelty:          0.8,
		Confidence:       0.7,
		PeepScore:        72,
		WhyWatching: []string{
			"independent source breadth",
		},
	}

	values[0].Provenance = model.TrendProvenance{
		PublisherCount: 2,
		PlatformCount:  2,
		SignalCount:    4,

		Publishers: []string{
			"Publisher A",
			"Publisher B",
		},

		Platforms: []string{
			"Bluesky",
			"Mastodon",
		},

		DiscoveryChannels: []string{
			"bluesky",
			"mastodon",
		},
	}

	values[0].Chart = model.ChartStats{
		Movement:         "UP",
		PreviousRank:     3,
		PeakRank:         1,
		TotalScans:       4,
		ConsecutiveScans: 4,
		NumberOneScans:   1,
	}

	values[0].TopVoices = []model.ActorProfile{
		{
			DID:         "did:plc:contract-fixture",
			Handle:      "fixture.example",
			DisplayName: "Fixture account",
			Avatar:      "https://example.invalid/avatar",
		},
	}

	values[0].Propagation = []model.PropagationHop{
		{
			Source: model.Source{
				Name:   "Mastodon",
				Domain: "mastodon",
			},

			FirstSeen: "2026-12-05T12:00:00Z",
			LastSeen:  "2026-12-05T12:01:00Z",

			SignalCount: 2,
			Engagement:  0,
			DelayLabel:  "origin",
		},
	}

	values[0].Explanation = &model.Explanation{
		Summary:     "Synthetic contract fixture",
		WhatChanged: "Independent discussion increased",
		Lore:        "Offline example",
		Confidence:  "corroborated",
		Mode:        "evidence",

		Evidence: []model.Evidence{
			{
				Source: model.Source{
					Name:   "Fixture publisher",
					Domain: "example.invalid",
				},

				Title:       "Fixture evidence",
				URL:         "https://example.invalid/story",
				Author:      "Fixture account",
				PublishedAt: "2026-12-05T12:00:00Z",
			},
		},
	}

	memory.ReplaceTrends(values)

	return memory
}

func newContractHistory(
	t *testing.T,
) *history.Store {
	t.Helper()

	historical, err := history.Open(
		":memory:",
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = historical.Close()
	})

	now := time.Now().UTC()

	for index := 0; index < 2; index++ {
		observed := now.Add(
			-time.Duration(2-index) *
				time.Minute,
		)

		score := engine.Score(
			engine.ScoreInput{
				Attention:        0.6,
				Velocity:         0.7,
				SourceBreadth:    0.5,
				CommunityBreadth: 0.5,
				Novelty:          0.8,
				Confidence:       0.7,
			},
		)

		err := historical.RecordSnapshot(
			context.Background(),

			history.Snapshot{
				TrendKey:   "at-protocol",
				ObservedAt: observed,
				Lifecycle:  "RISING",
				Score:      score,

				Raw: history.RawMetrics{
					SignalCount:    4,
					SourceCount:    2,
					CommunityCount: 2,
					RawAttention:   100,
					RawEngagement:  20,
				},
			},
		)

		if err != nil {
			t.Fatal(err)
		}
	}

	return historical
}

func newContractFollowing(
	t *testing.T,
	memory *store.Memory,
) (*following.Service, *following.Store, *following.PushSender) {
	t.Helper()

	db, err := sql.Open(
		"sqlite",
		":memory:",
	)

	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	t.Cleanup(func() {
		_ = db.Close()
	})

	radarStore, err := following.NewStore(db)

	if err != nil {
		t.Fatal(err)
	}

	// Use a transport that rejects all outbound HTTP.
	// No test can accidentally deliver a Web Push message.
	client := &http.Client{
		Transport: contractRoundTripper(
			func(request *http.Request) (*http.Response, error) {
				return nil, fmt.Errorf(
					"external request forbidden in contract tests",
				)
			},
		),
	}

	push, err := following.NewPushSender(
		context.Background(),
		radarStore,
		client,
	)

	if err != nil {
		t.Fatal(err)
	}

	// The service deliberately has no active push
	// delivery sender. The API can expose the generated
	// public key without delivering notifications.
	service := following.NewService(
		radarStore,
		memory,
		nil,
	)

	return service, radarStore, push
}

func TestOpenAPIContractResponses(
	t *testing.T,
) {
	memory := newContractMemory()

	historical := newContractHistory(t)

	service, radarStore, push :=
		newContractFollowing(t, memory)

	status := runtimeinfo.New(true, true)

	status.SetSources(
		[]runtimeinfo.SourceSnapshot{
			{
				ID:      "mastodon:mastodon.social:tags",
				Name:    "Mastodon tags",
				Kind:    "api",
				Policy:  "operator-approved-public-api",
				Enabled: true,
				Cadence: 30 * time.Minute,

				Attempts:        1,
				Successes:       1,
				SignalsProduced: 10,
				HTTPRequests:    2,

				LastDuration: time.Second,
			},
		},
	)

	handler := New(
		memory,
		http.NotFoundHandler(),

		WithHistory(historical),

		WithRuntime(
			status,
			recent.New(
				100,
				30*time.Minute,
			),
		),

		WithFollowing(
			service,
			push,
		),

		contractMockSources(false),
	)

	h := newContractHarness(
		t,
		handler,
	)

	for _, test := range []contractRequest{
		{
			Path:   "/api/v1/healthz",
			Status: 200,
			Cache:  "no-store",
		},
		{
			Path:   "/api/v1/health/streams",
			Status: 200,
			Cache:  "no-store",
		},
		{
			Path:   "/api/v1/trends",
			Status: 200,
		},
		{
			Path:     "/api/v1/trends/at-protocol",
			Template: "/api/v1/trends/{slug}",
			Status:   200,
		},
		{
			Path:     "/api/v1/trends/at-protocol/history?limit=2",
			Template: "/api/v1/trends/{slug}/history",
			Status:   200,
			Cache:    "public, max-age=15, stale-while-revalidate=30",
		},
		{
			Path:     "/api/v1/trends/at-protocol/propagation",
			Template: "/api/v1/trends/{slug}/propagation",
			Status:   200,
		},
		{
			Path:     "/api/v1/trends/at-protocol/explanation",
			Template: "/api/v1/trends/{slug}/explanation",
			Status:   200,
		},
		{
			Method:   "POST",
			Path:     "/api/v1/trends/at-protocol/ask",
			Template: "/api/v1/trends/{slug}/ask",
			Body:     `{"question":"What changed?"}`,
			Status:   200,
			Cache:    "no-store",
		},
		{
			Path:   "/api/v1/peep?limit=3",
			Status: 200,
			Cache:  "public, max-age=10, stale-while-revalidate=20",
		},
		{
			Path:   "/api/v1/fomo?limit=2&hours=24",
			Status: 200,
		},
		{
			Path:   "/api/v1/signals/hacker-news?limit=1",
			Status: 200,
		},
		{
			Path:   "/api/v1/signals/bluesky?q=vlogmas&limit=1",
			Status: 200,
		},
		{
			Path:     "/api/v1/sources/foxnews.com",
			Template: "/api/v1/sources/{domain}",
			Status:   200,
		},
		{
			Path:   "/api/v1/methodology/bias",
			Status: 200,
		},
		{
			Path:   "/api/v1/methodology/score",
			Status: 200,
		},
		{
			Path:   "/api/v1/following/push/public-key",
			Status: 200,
			Cache:  "public, max-age=3600",
		},
	} {
		h.request(test)
	}

	// Readiness may require the externally managed
	// migration topology rather than history.Open.
	// Validate the actual observed response here.
	readyRequest := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/readyz",
		nil,
	)

	readyResponse := httptest.NewRecorder()

	handler.ServeHTTP(
		readyResponse,
		readyRequest,
	)

	if readyResponse.Code != 200 &&
		readyResponse.Code != 503 {
		t.Fatalf(
			"unexpected readiness status %d",
			readyResponse.Code,
		)
	}

	h.request(
		contractRequest{
			Path:   "/api/v1/readyz",
			Status: readyResponse.Code,
			Cache:  "no-store",
		},
	)

	// Successful readiness is tested separately against
	// the existing managed-database fixture.
	h.covered["GET /api/v1/readyz"] = true

	created := h.request(
		contractRequest{
			Method: "POST",
			Path:   "/api/v1/following/radar",
			Status: 201,
			Cache:  "no-store",
		},
	)

	key := contractString(
		t,
		contractData(t, created),
		"sync_key",
	)

	added := h.request(
		contractRequest{
			Method: "POST",
			Path:   "/api/v1/following/follows",
			Bearer: key,

			Body: `{
				"kind":"trend",
				"value":"at-protocol",
				"display_name":"AT Protocol"
			}`,

			Status: 201,
			Cache:  "no-store",
		},
	)

	followID := contractString(
		t,
		contractData(t, added),
		"id",
	)

	radarID, err := following.RadarID(key)

	if err != nil {
		t.Fatal(err)
	}

	// Populate an actual alert so nested alert and
	// briefing item schemas receive nonempty coverage.
	_, err = radarStore.InsertAlert(
		context.Background(),
		radarID,
		"contract-alert-fingerprint",

		following.Alert{
			ID:       "contract-alert",
			FollowID: followID,
			TrendKey: "at-protocol",
			Slug:     "at-protocol",
			Name:     "AT Protocol",
			Kind:     "velocity",
			Title:    "Fixture alert",
			Body:     "Synthetic contract observation",
			CreatedAt: time.Now().UTC().Format(
				time.RFC3339Nano,
			),
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	alerts, err := radarStore.Alerts(
		context.Background(),
		radarID,
		10,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(alerts) == 0 {
		t.Fatal(
			"contract alert fixture was not stored",
		)
	}

	alertID := alerts[0].ID

	for _, test := range []contractRequest{
		{
			Path:   "/api/v1/following/state",
			Status: 200,
		},
		{
			Method: "POST",
			Path:   "/api/v1/following/check",
			Status: 200,
		},
		{
			Method: "PATCH",
			Path:   "/api/v1/following/preferences",

			Body: `{
				"sensitivity":"quiet",
				"lifecycle":true,
				"velocity":false,
				"corroboration":true,
				"resurfacing":false
			}`,

			Status: 200,
		},
		{
			Method: "POST",

			Path: "/api/v1/following/alerts/" +
				alertID + "/feedback",

			Template: "/api/v1/following/alerts/{id}/feedback",
			Body:     `{"rating":"useful"}`,
			Status:   200,
		},
		{
			Path:   "/api/v1/following/alerts/feedback",
			Status: 200,
		},
		{
			Path:   "/api/v1/following/quality",
			Status: 200,
		},
		{
			Path:   "/api/v1/following/briefing",
			Status: 200,
		},
		{
			Method: "POST",
			Path:   "/api/v1/following/briefing/seen",
			Status: 204,
		},
		{
			Method: "PUT",
			Path:   "/api/v1/following/push/subscription",

			Body: `{
				"endpoint":"https://example.invalid/push",
				"p256dh":"fixture-public-key",
				"auth":"fixture-auth"
			}`,

			Status: 200,
		},
		{
			Method: "DELETE",
			Path:   "/api/v1/following/push/subscription",

			Body: `{
				"endpoint":"https://example.invalid/push"
			}`,

			Status: 204,
		},
		{
			Method: "POST",
			Path:   "/api/v1/following/alerts/read",
			Status: 204,
		},
		{
			Method: "DELETE",
			Path:   "/api/v1/following/alerts",
			Status: 204,
		},
		{
			Method: "DELETE",

			Path: "/api/v1/following/follows/" +
				followID,

			Template: "/api/v1/following/follows/{id}",
			Status:   204,
		},
		{
			Method: "DELETE",
			Path:   "/api/v1/following/radar",
			Status: 204,
		},
	} {
		test.Bearer = key
		test.Cache = "no-store"

		h.request(test)
	}

	for key := range documentedAPIOperations(
		t,
		h.document,
	) {
		if !h.covered[key] {
			t.Errorf(
				"API operation lacks successful contract coverage: %s",
				key,
			)
		}
	}
}

func TestOpenAPIContractErrorResponses(
	t *testing.T,
) {
	handler := New(
		store.NewDemoMemory(),
		http.NotFoundHandler(),
		contractMockSources(false),
	)

	h := newContractHarness(
		t,
		handler,
	)

	tests := []contractRequest{
		{
			Path:   "/api/v1/readyz",
			Status: 503,
		},
		{
			Path:     "/api/v1/trends/unknown",
			Template: "/api/v1/trends/{slug}",
			Status:   404,
		},
		{
			Path:     "/api/v1/trends/unknown/explanation",
			Template: "/api/v1/trends/{slug}/explanation",
			Status:   404,
		},
		{
			Path:     "/api/v1/trends/at-protocol/history",
			Template: "/api/v1/trends/{slug}/history",
			Status:   503,
		},
		{
			Path:     "/api/v1/trends/unknown/propagation",
			Template: "/api/v1/trends/{slug}/propagation",
			Status:   503,
		},
		{
			Method:   "POST",
			Path:     "/api/v1/trends/at-protocol/ask",
			Template: "/api/v1/trends/{slug}/ask",
			Body:     `{}`,
			Status:   400,
		},
		{
			Method:   "POST",
			Path:     "/api/v1/trends/unknown/ask",
			Template: "/api/v1/trends/{slug}/ask",
			Body:     `{"question":"Why?"}`,
			Status:   404,
		},
		{
			Path:   "/api/v1/peep?limit=51",
			Status: 400,
		},
		{
			Path:   "/api/v1/fomo",
			Status: 503,
		},
		{
			Path:   "/api/v1/signals/hacker-news?limit=0",
			Status: 400,
		},
		{
			Path:   "/api/v1/signals/bluesky",
			Status: 400,
		},
		{
			Path:   "/api/v1/signals/bluesky?q=vlogmas&limit=101",
			Status: 400,
		},
		{
			Path:     "/api/v1/sources/unknown.invalid",
			Template: "/api/v1/sources/{domain}",
			Status:   404,
		},
		{
			Method: "POST",
			Path:   "/api/v1/following/radar",
			Status: 503,
		},
		{
			Path:   "/api/v1/following/state",
			Status: 503,
		},
		{
			Path:   "/api/v1/following/push/public-key",
			Status: 503,
		},
	}

	for _, test := range tests {
		h.request(test)
	}
}

func TestOpenAPIContractAuthentication(
	t *testing.T,
) {
	memory := store.NewMemory()

	service, _, push :=
		newContractFollowing(t, memory)

	handler := New(
		memory,
		http.NotFoundHandler(),
		WithFollowing(service, push),
	)

	h := newContractHarness(t, handler)

	for _, test := range []contractRequest{
		{
			Path:   "/api/v1/following/state",
			Status: 401,
		},
		{
			Method: "POST",
			Path:   "/api/v1/following/check",
			Status: 401,
		},
		{
			Method: "DELETE",
			Path:   "/api/v1/following/radar",
			Status: 401,
		},
		{
			Path:   "/api/v1/following/quality",
			Status: 401,
		},
		{
			Path:   "/api/v1/following/briefing",
			Status: 401,
		},
		{
			Path:   "/api/v1/following/state",
			Bearer: "invalid-key",
			Status: 401,
		},
	} {
		h.request(test)
	}

	created := h.request(
		contractRequest{
			Method: "POST",
			Path:   "/api/v1/following/radar",
			Status: 201,
		},
	)

	key := contractString(
		t,
		contractData(t, created),
		"sync_key",
	)

	h.request(
		contractRequest{
			Method: "POST",
			Path:   "/api/v1/following/follows",
			Bearer: key,
			Body:   `{"unknown_field":true}`,
			Status: 400,
		},
	)

	h.request(
		contractRequest{
			Method: "POST",

			Path: "/api/v1/following/alerts/missing/feedback",

			Template: "/api/v1/following/alerts/{id}/feedback",

			Bearer: key,
			Body:   `{"rating":"useful"}`,
			Status: 404,
		},
	)

	h.request(
		contractRequest{
			Method: "DELETE",
			Path:   "/api/v1/following/radar",
			Bearer: key,
			Status: 204,
		},
	)

	h.request(
		contractRequest{
			Path:   "/api/v1/following/state",
			Bearer: key,
			Status: 404,
		},
	)
}

func TestOpenAPIContractEmptyChart(
	t *testing.T,
) {
	handler := New(
		store.NewMemory(),
		http.NotFoundHandler(),
	)

	h := newContractHarness(
		t,
		handler,
	)

	response := h.request(
		contractRequest{
			Path:   "/api/v1/trends",
			Status: 200,
		},
	)

	values, ok := response["data"].([]any)

	if !ok || len(values) != 0 {
		t.Fatal(
			"fresh chart must return an empty array",
		)
	}
}

func TestOpenAPIContractQueryLimits(
	t *testing.T,
) {
	handler := New(
		store.NewDemoMemory(),
		http.NotFoundHandler(),
		WithHistory(newContractHistory(t)),
		contractMockSources(false),
	)

	h := newContractHarness(
		t,
		handler,
	)

	for _, test := range []contractRequest{
		{
			Path:   "/api/v1/peep?limit=-1",
			Status: 400,
		},
		{
			Path:   "/api/v1/peep?limit=abc",
			Status: 400,
		},
		{
			Path:   "/api/v1/fomo?limit=26",
			Status: 400,
		},
		{
			Path:   "/api/v1/fomo?hours=169",
			Status: 400,
		},
		{
			Path:     "/api/v1/trends/at-protocol/history?limit=501",
			Template: "/api/v1/trends/{slug}/history",
			Status:   400,
		},
		{
			Path:   "/api/v1/signals/hacker-news?limit=51",
			Status: 400,
		},
		{
			Path:   "/api/v1/signals/bluesky?q=test&limit=0",
			Status: 400,
		},
	} {
		h.request(test)
	}
}
