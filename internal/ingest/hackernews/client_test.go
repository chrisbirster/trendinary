package hackernews_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/ingest/hackernews"
)

func TestTop(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"/topstories.json",
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "[101,102]")
		},
	)

	mux.HandleFunc(
		"/item/101.json",
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(
				w,
				`{"id":101,"title":"First signal","score":42,"type":"story"}`,
			)
		},
	)

	mux.HandleFunc(
		"/item/102.json",
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(
				w,
				`{"id":102,"title":"Second signal","score":21,"type":"story"}`,
			)
		},
	)

	server := httptest.NewServer(mux)
	defer server.Close()

	client := hackernews.NewClientWithBaseURL(
		server.Client(),
		server.URL,
	)

	items, err := client.Top(
		context.Background(),
		2,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(items) != 2 ||
		items[0].ID != 101 ||
		items[1].ID != 102 {
		t.Fatalf(
			"unexpected items: %+v",
			items,
		)
	}

	stats := client.Stats()

	if stats.Attempts != 1 {
		t.Fatalf(
			"attempts = %d, want 1",
			stats.Attempts,
		)
	}

	if stats.Successes != 1 {
		t.Fatalf(
			"successes = %d, want 1",
			stats.Successes,
		)
	}

	if stats.HTTPRequests != 3 {
		t.Fatalf(
			"HTTP requests = %d, want 3",
			stats.HTTPRequests,
		)
	}

	if stats.ItemsProduced != 2 {
		t.Fatalf(
			"items produced = %d, want 2",
			stats.ItemsProduced,
		)
	}

	if stats.LastSuccessAt.IsZero() {
		t.Fatal("missing success timestamp")
	}
}

func TestTopPreservesPartialResultsOnUpstreamFailure(
	t *testing.T,
) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"/topstories.json",
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "[101,102]")
		},
	)

	mux.HandleFunc(
		"/item/101.json",
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(
				w,
				`{"id":101,"title":"Valid first signal","score":42}`,
			)
		},
	)

	mux.HandleFunc(
		"/item/102.json",
		func(w http.ResponseWriter, _ *http.Request) {
			http.Error(
				w,
				"upstream unavailable",
				http.StatusServiceUnavailable,
			)
		},
	)

	server := httptest.NewServer(mux)
	defer server.Close()

	client := hackernews.NewClientWithBaseURL(
		server.Client(),
		server.URL,
	)

	items, err := client.Top(
		context.Background(),
		2,
	)

	if err == nil {
		t.Fatal(
			"expected upstream request failure",
		)
	}

	if len(items) != 1 || items[0].ID != 101 {
		t.Fatalf(
			"partial items = %+v, want item 101",
			items,
		)
	}

	stats := client.Stats()

	if stats.Attempts != 1 ||
		stats.Successes != 0 ||
		stats.Failures != 1 ||
		stats.ItemsProduced != 1 ||
		stats.HTTPRequests != 3 {
		t.Fatalf(
			"unexpected partial-result telemetry: %+v",
			stats,
		)
	}

	if stats.LastError == "" {
		t.Fatal(
			"partial result hid upstream failure",
		)
	}
}

func TestTopHonorsParentDeadline(
	t *testing.T,
) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"/topstories.json",
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "[101,102]")
		},
	)

	mux.HandleFunc(
		"/item/101.json",
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(
				w,
				`{"id":101,"title":"First signal","score":42}`,
			)
		},
	)

	mux.HandleFunc(
		"/item/102.json",
		func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		},
	)

	server := httptest.NewServer(mux)
	defer server.Close()

	client := hackernews.NewClientWithBaseURL(
		server.Client(),
		server.URL,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		500*time.Millisecond,
	)
	defer cancel()

	started := time.Now()

	items, err := client.Top(ctx, 2)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf(
			"error = %v, want context deadline exceeded",
			err,
		)
	}

	if len(items) != 1 || items[0].ID != 101 {
		t.Fatalf(
			"partial items lost: %+v",
			items,
		)
	}

	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf(
			"request exceeded parent deadline: %v",
			elapsed,
		)
	}

	stats := client.Stats()

	if stats.Successes != 0 ||
		stats.Failures != 1 {
		t.Fatalf(
			"unexpected deadline telemetry: %+v",
			stats,
		)
	}
}

func TestTopAttemptVisibleBeforeRequestCompletes(
	t *testing.T,
) {
	requestStarted := make(chan struct{}, 1)

	server := httptest.NewServer(
		http.HandlerFunc(
			func(_ http.ResponseWriter, r *http.Request) {
				select {
				case requestStarted <- struct{}{}:
				default:
				}

				<-r.Context().Done()
			},
		),
	)
	defer server.Close()

	client := hackernews.NewClientWithBaseURL(
		server.Client(),
		server.URL,
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	done := make(chan struct{})

	go func() {
		defer close(done)
		_, _ = client.Top(ctx, 10)
	}()

	select {
	case <-requestStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("request never started")
	}

	stats := client.Stats()

	if stats.Attempts != 1 ||
		stats.HTTPRequests != 1 ||
		stats.Successes != 0 ||
		stats.LastAttemptAt.IsZero() {
		t.Fatalf(
			"active request telemetry = %+v",
			stats,
		)
	}

	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal(
			"adapter failed to stop after cancellation",
		)
	}
}
