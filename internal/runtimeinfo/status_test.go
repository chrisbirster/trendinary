package runtimeinfo_test

import (
	"errors"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/runtimeinfo"
)

func TestCursorOnlyBatchDoesNotManufactureEventFreshness(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	status.StreamConnected(
		"https://jetstream.example",
	)

	status.StreamBatch(
		42,
		0,
		time.Time{},
	)

	snapshot := status.Snapshot().Stream

	if !snapshot.Connected ||
		snapshot.LastCursor != 42 {
		t.Fatalf(
			"cursor resume status = %+v",
			snapshot,
		)
	}

	if !snapshot.LastEventAt.IsZero() {
		t.Fatalf(
			"cursor-only resume manufactured event freshness: %s",
			snapshot.LastEventAt,
		)
	}
}

func TestRealBatchAdvancesEventFreshness(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	observed := time.Date(
		2026, 9, 7,
		20, 0, 0, 0,
		time.UTC,
	)

	status.StreamBatch(
		43,
		128,
		observed,
	)

	snapshot := status.Snapshot().Stream

	if !snapshot.LastEventAt.Equal(observed) ||
		snapshot.LastCursor != 43 ||
		snapshot.LastBatchSize != 128 {
		t.Fatalf(
			"real batch status = %+v",
			snapshot,
		)
	}
}

func TestStreamConnectingDoesNotClaimConnection(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	status.StreamConnecting(
		"https://jetstream.example",
	)

	snapshot := status.Snapshot().Stream

	if snapshot.Connected {
		t.Fatal(
			"subscription attempt manufactured connection",
		)
	}

	if snapshot.Attempts != 1 {
		t.Fatalf(
			"attempts = %d, want 1",
			snapshot.Attempts,
		)
	}

	if snapshot.Successes != 0 {
		t.Fatalf(
			"successes = %d, want 0",
			snapshot.Successes,
		)
	}

	if snapshot.LastAttemptAt.IsZero() {
		t.Fatal(
			"missing subscription attempt timestamp",
		)
	}
}

func TestRestoredCursorDoesNotClaimConnection(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	status.StreamConnecting(
		"https://jetstream.example",
	)

	status.StreamRestoredCursor(100)

	snapshot := status.Snapshot().Stream

	if snapshot.Connected {
		t.Fatal(
			"restored cursor manufactured connection",
		)
	}

	if !snapshot.LastEventAt.IsZero() {
		t.Fatal(
			"restored cursor manufactured event freshness",
		)
	}

	if snapshot.LastCheckpointCursor != 100 {
		t.Fatalf(
			"checkpoint cursor = %d, want 100",
			snapshot.LastCheckpointCursor,
		)
	}

	if snapshot.LastCursor != 0 {
		t.Fatalf(
			"observed cursor = %d, want 0",
			snapshot.LastCursor,
		)
	}
}

func TestCursorOnlyBatchCannotConnectStream(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	status.StreamConnecting(
		"https://jetstream.example",
	)

	status.StreamBatch(
		100,
		0,
		time.Time{},
	)

	snapshot := status.Snapshot().Stream

	if snapshot.Connected {
		t.Fatal(
			"cursor-only update manufactured connection",
		)
	}

	if snapshot.Successes != 0 {
		t.Fatal(
			"cursor-only update manufactured success",
		)
	}
}

func TestStreamObservedTracksRealActivity(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	status.StreamConnecting(
		"https://jetstream.example",
	)

	observed := time.Now().UTC()

	status.StreamObserved(
		101,
		32,
		20,
		observed,
	)

	snapshot := status.Snapshot().Stream

	if !snapshot.Connected {
		t.Fatal(
			"actual event batch did not connect stream",
		)
	}

	if snapshot.Attempts != 1 ||
		snapshot.Successes != 1 ||
		snapshot.Batches != 1 ||
		snapshot.EventsObserved != 32 ||
		snapshot.SignalsProduced != 20 {
		t.Fatalf(
			"unexpected stream counters: %+v",
			snapshot,
		)
	}

	status.StreamObserved(
		102,
		32,
		25,
		observed.Add(time.Second),
	)

	snapshot = status.Snapshot().Stream

	if snapshot.Successes != 1 {
		t.Fatalf(
			"repeated batches manufactured connection successes: %+v",
			snapshot,
		)
	}

	if snapshot.SignalsProduced != 45 ||
		snapshot.EventsObserved != 64 ||
		snapshot.Batches != 2 {
		t.Fatalf(
			"unexpected cumulative counters: %+v",
			snapshot,
		)
	}
}

func TestObservedCursorIsSeparateFromCheckpoint(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	status.StreamRestoredCursor(100)

	observed := time.Now().UTC()

	status.StreamObserved(
		101,
		32,
		25,
		observed,
	)

	snapshot := status.Snapshot().Stream

	if snapshot.LastCursor != 101 {
		t.Fatalf(
			"observed cursor = %d, want 101",
			snapshot.LastCursor,
		)
	}

	if snapshot.LastCheckpointCursor != 100 {
		t.Fatalf(
			"observed event advanced durable cursor: %+v",
			snapshot,
		)
	}

	status.StreamCheckpointFailed(
		errors.New("database unavailable"),
	)

	snapshot = status.Snapshot().Stream

	if snapshot.LastCheckpointCursor != 100 {
		t.Fatal(
			"failed checkpoint advanced durable cursor",
		)
	}

	if snapshot.CheckpointFailures != 1 ||
		snapshot.LastCheckpointError == "" {
		t.Fatalf(
			"missing checkpoint failure telemetry: %+v",
			snapshot,
		)
	}

	if !snapshot.LastEventAt.Equal(observed) {
		t.Fatal(
			"checkpoint failure erased observed activity",
		)
	}

	status.StreamCheckpointed(
		101,
		observed.Add(time.Second),
	)

	snapshot = status.Snapshot().Stream

	if snapshot.LastCheckpointCursor != 101 ||
		snapshot.LastCheckpointAt.IsZero() ||
		snapshot.LastCheckpointError != "" {
		t.Fatalf(
			"successful checkpoint not recorded: %+v",
			snapshot,
		)
	}
}

func TestStreamRecoveryResetsConsecutiveFailures(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	status.StreamConnecting(
		"https://jetstream.example",
	)

	status.StreamDisconnected(
		errors.New("connection failed"),
		time.Second,
	)

	snapshot := status.Snapshot().Stream

	if snapshot.Connected ||
		snapshot.Failures != 1 ||
		snapshot.Reconnects != 1 {
		t.Fatalf(
			"unexpected disconnect status: %+v",
			snapshot,
		)
	}

	status.StreamConnecting(
		"https://jetstream.example",
	)

	status.StreamObserved(
		42,
		1,
		1,
		time.Now().UTC(),
	)

	snapshot = status.Snapshot().Stream

	if !snapshot.Connected ||
		snapshot.Failures != 0 ||
		snapshot.LastError != "" ||
		snapshot.Attempts != 2 ||
		snapshot.Successes != 1 {
		t.Fatalf(
			"unexpected recovery status: %+v",
			snapshot,
		)
	}
}

func TestFailedScanPreservesLastSuccessfulResult(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	now := time.Now().UTC()

	status.ScanStarted(now)

	status.ScanSucceeded(
		now.Add(time.Second),
		100,
		30,
		20,
		0,
	)

	status.ScanStarted(
		now.Add(time.Minute),
	)

	status.ScanFailed(
		errors.New("database timeout"),
	)

	snapshot := status.Snapshot().Scanner

	if snapshot.Running {
		t.Fatal("failed scan remains running")
	}

	if snapshot.Trends != 20 ||
		snapshot.Signals != 100 ||
		snapshot.LastSuccessAt.IsZero() {
		t.Fatalf(
			"failure erased last successful scan: %+v",
			snapshot,
		)
	}

	if snapshot.LastError == "" {
		t.Fatal("missing scanner failure")
	}
}
