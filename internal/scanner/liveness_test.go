package scanner

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/model"
)

type livenessSource struct {
	calls   atomic.Int64
	started chan struct{}
	release chan struct{}
}

func (s *livenessSource) Name() string {
	return "liveness-test"
}

func (s *livenessSource) Discover(
	ctx context.Context,
) ([]model.Signal, error) {
	s.calls.Add(1)

	select {
	case s.started <- struct{}{}:
	default:
	}

	select {
	case <-s.release:
		return []model.Signal{
			{
				ID:    "test",
				Title: "Test signal",
			},
		}, nil

	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestSourceAttemptVisibleBeforeCompletion(
	t *testing.T,
) {
	adapter := &livenessSource{
		started: make(chan struct{}, 1),
		release: make(chan struct{}),
	}

	source := NewScheduledSource(
		adapter,
		SourceMetadata{
			ID:               "test",
			Name:             "Test",
			StartImmediately: true,
			Cadence:          time.Hour,
		},
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	done := make(chan struct{})

	go func() {
		defer close(done)
		_, _ = source.Discover(ctx)
	}()

	select {
	case <-adapter.started:
	case <-time.After(2 * time.Second):
		t.Fatal("adapter never started")
	}

	status := source.SourceStatus()

	if status.Attempts != 1 {
		t.Fatalf(
			"attempts = %d, want 1",
			status.Attempts,
		)
	}

	if status.LastAttemptAt.IsZero() {
		t.Fatal("missing attempt timestamp")
	}

	if status.Successes != 0 {
		t.Fatal("reported premature success")
	}

	if !status.InFlight {
		t.Fatal("active source not marked in flight")
	}

	close(adapter.release)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("adapter did not complete")
	}

	status = source.SourceStatus()

	if status.Successes != 1 {
		t.Fatal("successful attempt not recorded")
	}

	if status.InFlight {
		t.Fatal("completed source remains in flight")
	}

	if status.LastSuccessAt.IsZero() {
		t.Fatal("missing success timestamp")
	}
}

func TestScheduledSourcePreventsOverlappingAttempts(
	t *testing.T,
) {
	adapter := &livenessSource{
		started: make(chan struct{}, 1),
		release: make(chan struct{}),
	}

	source := NewScheduledSource(
		adapter,
		SourceMetadata{
			ID:               "test",
			StartImmediately: true,
			Cadence:          time.Hour,
		},
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	done := make(chan struct{})

	go func() {
		defer close(done)
		_, _ = source.Discover(ctx)
	}()

	select {
	case <-adapter.started:
	case <-time.After(2 * time.Second):
		t.Fatal("first attempt did not start")
	}

	secondDone := make(chan struct{})

	go func() {
		defer close(secondDone)
		_, _ = source.Discover(ctx)
	}()

	select {
	case <-secondDone:
	case <-time.After(2 * time.Second):
		t.Fatal("overlapping call blocked")
	}

	if adapter.calls.Load() != 1 {
		t.Fatalf(
			"adapter calls = %d, want 1",
			adapter.calls.Load(),
		)
	}

	close(adapter.release)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("first attempt did not finish")
	}
}

func TestScheduledSourceCancellationClearsInFlight(
	t *testing.T,
) {
	adapter := &livenessSource{
		started: make(chan struct{}, 1),
		release: make(chan struct{}),
	}

	source := NewScheduledSource(
		adapter,
		SourceMetadata{
			ID:               "test",
			StartImmediately: true,
			Cadence:          time.Hour,
		},
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		_, err := source.Discover(ctx)
		done <- err
	}()

	select {
	case <-adapter.started:
	case <-time.After(2 * time.Second):
		t.Fatal("adapter never started")
	}

	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf(
				"error = %v, want context.Canceled",
				err,
			)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("cancelled adapter did not return")
	}

	status := source.SourceStatus()

	if status.InFlight {
		t.Fatal(
			"cancelled source remains in flight",
		)
	}

	if status.Successes != 0 {
		t.Fatal(
			"cancelled attempt manufactured success",
		)
	}

	if status.Attempts != 1 {
		t.Fatalf(
			"attempts = %d, want 1",
			status.Attempts,
		)
	}

	if status.Failures != 1 {
		t.Fatalf(
			"failures = %d, want 1",
			status.Failures,
		)
	}

	delay := time.Until(status.NextRunAt)

	if delay > 2*time.Minute {
		t.Fatalf(
			"cancellation caused excessive backoff: %v",
			delay,
		)
	}
}

func TestScheduledSourceCancelledContextSkipsRequest(
	t *testing.T,
) {
	adapter := &livenessSource{
		started: make(chan struct{}, 1),
		release: make(chan struct{}),
	}

	source := NewScheduledSource(
		adapter,
		SourceMetadata{
			ID:               "test",
			StartImmediately: true,
			Cadence:          time.Hour,
		},
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	_, err := source.Discover(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"error = %v, want context.Canceled",
			err,
		)
	}

	if calls := adapter.calls.Load(); calls != 0 {
		t.Fatalf(
			"cancelled context launched %d requests",
			calls,
		)
	}

	if attempts := source.SourceStatus().Attempts; attempts != 0 {
		t.Fatalf(
			"cancelled context recorded %d attempts",
			attempts,
		)
	}
}
