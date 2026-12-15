package httpapi

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/buildinfo"
)

// TestEditionRouteProjection executes one repeatable operation per documented
// verb and path. The existing OpenAPI tests separately cover successful private
// operations. Keep the comparison deterministic by omitting private services,
// using the repository's canned sources and pinning the build identity.
func TestEditionRouteProjection(t *testing.T) {
	spec := loadOpenAPIContract(t)
	keys := contractSetKeys(documentedAPIOperations(t, spec))
	if len(keys) != 33 {
		t.Fatalf("expected 33 operations, found %d", len(keys))
	}

	server := New(newContractMemory(), http.NotFoundHandler(),
		WithBuildInfo(buildinfo.Info{APIVersion: "v1", Release: "v1.11.1", Commit: "8bb6f84"}),
		contractMockSources(false))
	path := strings.NewReplacer("{slug}", "at-protocol", "{domain}", "unknown.invalid", "{id}", "fictional")
	for _, key := range keys {
		method, template, _ := strings.Cut(key, " ")
		url := path.Replace(template)
		// Never query a live feed. Exercise the query validation path here.
		if template == "/api/v1/signals/hacker-news" {
			url += "?limit=0"
		}

		req := httptest.NewRequest(method, url, nil)
		res := httptest.NewRecorder()
		server.ServeHTTP(res, req)
		if _, err := contractResponseDefinition(spec, method, template, res.Code); err != nil {
			t.Fatalf("%s response: %v", key, err)
		}
		if res.Header().Get("Location") != "" || res.Header().Get("Set-Cookie") != "" {
			t.Fatalf("unexpected location or cookie on %s", key)
		}

		body := res.Body.Bytes()
		if !json.Valid(body) {
			t.Fatalf("%s missing JSON", key)
		}
		if template == "/api/v1/healthz" || template == "/api/v1/readyz" {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(body, &fields); err != nil {
				t.Fatal(err)
			}
			var clock time.Time
			if err := json.Unmarshal(fields["time"], &clock); err != nil || clock.IsZero() {
				t.Fatalf("invalid clock on %s", key)
			}
			delete(fields, "time")
			var err error
			body, err = json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
		}

		// Emit only the public template, status and hashes, never payloads.
		headers, err := json.Marshal(res.Header())
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("EDITION_ROUTE %s %d %x %x", key, res.Code, sha256.Sum256(headers), sha256.Sum256(body))
	}
}
