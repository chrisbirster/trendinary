package main

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestWatchScannerReportsStallOnce(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	finished := make(chan struct{})
	done := make(chan struct{})

	var calls atomic.Int32

	go func() {
		defer close(done)

		watchScanner(
			ctx,
			finished,
			20*time.Millisecond,
			func() {
				calls.Add(1)
			},
		)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("watchdog did not report stalled scan")
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf(
			"watchdog callbacks = %d, want 1",
			got,
		)
	}
}

func TestWatchScannerDoesNotReportCompletedScan(t *testing.T) {
	finished := make(chan struct{})
	close(finished)

	var calls atomic.Int32

	watchScanner(
		context.Background(),
		finished,
		time.Second,
		func() {
			calls.Add(1)
		},
	)

	if got := calls.Load(); got != 0 {
		t.Fatalf(
			"completed scan reported as stalled: %d callbacks",
			got,
		)
	}
}

func TestWatchScannerStopsOnShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	var calls atomic.Int32

	watchScanner(
		ctx,
		make(chan struct{}),
		time.Second,
		func() {
			calls.Add(1)
		},
	)

	if got := calls.Load(); got != 0 {
		t.Fatalf(
			"shutdown produced %d watchdog callbacks",
			got,
		)
	}
}

func TestSourceTelemetryRefreshesIndependently(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	refreshed := make(chan struct{}, 1)
	done := make(chan struct{})

	go func() {
		defer close(done)

		runSourceTelemetry(
			ctx,
			10*time.Millisecond,
			func() {
				select {
				case refreshed <- struct{}{}:
				default:
				}
			},
		)
	}()

	select {
	case <-refreshed:
	case <-time.After(2 * time.Second):
		t.Fatal("source telemetry was not refreshed")
	}

	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("telemetry worker did not stop")
	}
}

func TestWatchdogUsesProductionThreshold(t *testing.T) {
	if scannerWatchdogTimeout != 120*time.Second {
		t.Fatalf(
			"watchdog threshold = %v, want 120s",
			scannerWatchdogTimeout,
		)
	}
}

func TestWatchdogDiagnosticAllocationIsBounded(t *testing.T) {
	if maxGoroutineDumpBytes <= 0 ||
		maxGoroutineDumpBytes > 128<<10 {
		t.Fatalf(
			"invalid diagnostic buffer size: %d",
			maxGoroutineDumpBytes,
		)
	}
}
