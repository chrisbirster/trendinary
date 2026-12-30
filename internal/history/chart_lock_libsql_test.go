package history

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/model"
)

// Opt in only with a disposable unauthenticated loopback sqld database.
func TestLocalLibSQLChartLock(t *testing.T) {
	raw := os.Getenv("TRENDINARY_TEST_LOCAL_SQLD")
	if raw == "" {
		t.Skip("requires disposable loopback sqld")
	}
	endpoint, err := url.Parse(raw)
	if err != nil || endpoint.Scheme != "http" || endpoint.Hostname() != "127.0.0.1" || endpoint.Port() == "" || endpoint.User != nil || endpoint.Path != "" || endpoint.RawQuery != "" {
		t.Fatal("expected a plain loopback sqld URL with an explicit port")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	const dummy = "local-fixture-not-a-credential"
	writer, err := OpenTursoAdmin(endpoint.String(), dummy)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	for _, query := range strings.Split(localChartSchema, ";") {
		if strings.TrimSpace(query) == "" {
			continue
		}
		if _, err = writer.DB().ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = writer.DB().ExecContext(ctx, `CREATE TABLE competing_writes (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	first := []model.Trend{{ID: "alpha", Slug: "alpha", Rank: 1, Score: 90}, {ID: "beta", Slug: "beta", Rank: 2, Score: 80}}
	next := []model.Trend{{ID: "beta", Slug: "beta", Rank: 1, Score: 95}, {ID: "alpha", Slug: "alpha", Rank: 2, Score: 85}}
	scan := time.Date(2026, 12, 20, 22, 0, 0, 0, time.UTC)
	var reference []model.Trend
	for _, tc := range []struct {
		name                            string
		collisions                      int
		once                            bool
		wantReads, wantWrites, wantRows int
	}{
		{"no contention", 0, false, 4, 1, 2},
		{"deployed shape", 1, true, 4, 1, 0},
		{"one collision", 1, false, 8, 2, 2},
		{"two collisions", 2, false, 8, 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := writer.DB().ExecContext(ctx, `DELETE FROM trend_chart_entries`); err != nil {
				t.Fatal(err)
			}
			if _, err := writer.ApplyChart(ctx, first, scan); err != nil {
				t.Fatal(err)
			}
			proxy := httputil.NewSingleHostReverseProxy(endpoint)
			var reads, writes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					http.Error(w, "read fixture body", 500)
					return
				}
				_ = r.Body.Close()
				r.Body = io.NopCloser(bytes.NewReader(body))
				if bytes.Contains(body, []byte("FROM trend_chart_entries")) {
					reads.Add(1)
				}
				if bytes.Contains(body, []byte("INSERT INTO trend_chart_entries")) {
					if writes.Add(1) <= int32(tc.collisions) {
						if _, err := writer.DB().ExecContext(r.Context(), `INSERT INTO competing_writes DEFAULT VALUES`); err != nil {
							t.Error(err)
							http.Error(w, "fixture writer failed", 500)
							return
						}
					}
				}
				proxy.ServeHTTP(w, r)
			}))
			defer server.Close()
			runtime, err := OpenTursoExisting(server.URL, dummy)
			if err != nil {
				t.Fatal(err)
			}
			defer runtime.Close()
			apply := runtime.ApplyChart
			if tc.once {
				apply = runtime.applyChartOnce
			}
			result, err := apply(ctx, next, scan.Add(time.Minute))
			t.Logf("chart reads=%d, upsert attempts=%d, error=%v", reads.Load(), writes.Load(), err)
			if tc.wantRows == 0 {
				if err == nil || !strings.Contains(err.Error(), "database is locked") || result != nil {
					t.Fatalf("unexpected outcome: %v %v", result, err)
				}
			} else if err != nil {
				t.Fatal(err)
			} else if tc.collisions == 0 {
				reference = result
			} else if !reflect.DeepEqual(reference, result) {
				t.Fatalf("chart parity failed: %v / %v", reference, result)
			}
			if int(reads.Load()) != tc.wantReads || int(writes.Load()) != tc.wantWrites {
				t.Fatalf("unexpected request count: %d %d", reads.Load(), writes.Load())
			}
			var rows int
			if err := writer.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM trend_chart_entries WHERE scan_at=?`, scan.Add(time.Minute).Format(time.RFC3339Nano)).Scan(&rows); err != nil || rows != tc.wantRows {
				t.Fatalf("persisted rows=%d error=%v", rows, err)
			}
		})
	}
}
