package jetstream

import (
	"context"
	"errors"
	"testing"
	"time"

	bskyjetstream "github.com/bluesky-social/jetstream"
	"github.com/chrisbirster/trendinary/internal/history"
	"github.com/chrisbirster/trendinary/internal/recent"
	"github.com/chrisbirster/trendinary/internal/runtimeinfo"
)

func TestNewLoadsJetstreamAPIKeyFromEnvironment(
	t *testing.T,
) {
	t.Setenv(
		"TRENDINARY_JETSTREAM_API_KEY",
		"  archive-secret  ",
	)

	collector := New(nil, nil, Config{})

	if collector.config.APIKey != "archive-secret" {
		t.Fatalf(
			"api key = %q, want trimmed configured key",
			collector.config.APIKey,
		)
	}
}

func TestSubscriptionModeFallsBackToPublicLiveResumeWithoutAPIKey(
	t *testing.T,
) {
	t.Setenv(
		"TRENDINARY_JETSTREAM_API_KEY",
		"",
	)

	collector := New(nil, nil, Config{})

	opts, mode :=
		collector.subscriptionOptions(
			1234,
			true,
		)

	if mode != "live-resume" {
		t.Fatalf(
			"mode = %q, want live-resume",
			mode,
		)
	}

	if len(opts) != 8 {
		t.Fatalf(
			"options = %d, want seven base options plus live cursor",
			len(opts),
		)
	}
}

func TestSubscriptionModeUsesCurrentLiveTipWithoutCursor(
	t *testing.T,
) {
	t.Setenv(
		"TRENDINARY_JETSTREAM_API_KEY",
		"",
	)

	collector := New(nil, nil, Config{})

	opts, mode :=
		collector.subscriptionOptions(
			0,
			false,
		)

	if mode != "live" {
		t.Fatalf(
			"mode = %q, want live",
			mode,
		)
	}

	if len(opts) != 7 {
		t.Fatalf(
			"options = %d, want seven base live options",
			len(opts),
		)
	}
}

func TestSubscriptionModeUsesAuthenticatedArchiveReplayWhenConfigured(
	t *testing.T,
) {
	collector := New(
		nil,
		nil,
		Config{
			APIKey: "archive-secret",
		},
	)

	opts, mode :=
		collector.subscriptionOptions(
			1234,
			true,
		)

	if mode != "archive-replay" {
		t.Fatalf(
			"mode = %q, want archive-replay",
			mode,
		)
	}

	if len(opts) != 9 {
		t.Fatalf(
			"options = %d, want seven base options plus api key and replay cursor",
			len(opts),
		)
	}
}

func TestLiveCursorTooOldDetection(
	t *testing.T,
) {
	productionError := errors.New(
		"jetstream: fatal stream error: dial: jetstream: live cursor too old: subscribe: cursor too old: cursor 25378276271 below lookback floor 25501250236; re-backfill from your last seq",
	)

	if !liveCursorTooOld(productionError) {
		t.Fatal(
			"expected production too-old cursor error to trigger live-tip recovery",
		)
	}

	if liveCursorTooOld(
		errors.New(
			"jetstream: fatal stream error: permission denied",
		),
	) {
		t.Fatal(
			"unrelated fatal error must not trigger live-tip recovery",
		)
	}

	if liveCursorTooOld(nil) {
		t.Fatal(
			"nil error must not trigger live-tip recovery",
		)
	}
}

func TestStreamProgressedAcceptsCursorMovementWithOldEventTime(
	t *testing.T,
) {
	old := time.Now().UTC().Add(
		-4 * time.Hour,
	)

	snapshot := runtimeinfo.StreamSnapshot{
		LastCursor:  101,
		LastEventAt: old,
	}

	if !streamProgressed(
		snapshot,
		100,
		old,
	) {
		t.Fatal(
			"cursor advancement must count as live progress while replaying old events",
		)
	}

	if streamProgressed(
		snapshot,
		101,
		old,
	) {
		t.Fatal(
			"unchanged cursor and event time must not count as progress",
		)
	}

	newer := old.Add(time.Second)

	if !streamProgressed(
		runtimeinfo.StreamSnapshot{
			LastCursor:  101,
			LastEventAt: newer,
		},
		101,
		old,
	) {
		t.Fatal(
			"newer event observation must count as progress",
		)
	}
}

func TestApplyBatchKeepsRawJetstreamInMemoryAndCheckpointsCursor(
	t *testing.T,
) {
	historical, err := history.Open(
		":memory:",
	)

	if err != nil {
		t.Fatal(err)
	}

	defer historical.Close()

	window := recent.New(
		100,
		time.Hour,
	)

	status := runtimeinfo.New(
		true,
		true,
	)

	collector := New(
		historical,
		window,
		Config{
			Status:                status,
			CursorCheckpointEvery: time.Nanosecond,
		},
	)

	ctx := context.Background()

	created := testPostEvent(
		10,
		bskyjetstream.OpCreate,
		"A new protocol is suddenly everywhere",
	)

	if err := collector.applyBatch(
		ctx,
		[]bskyjetstream.Event{created},
		10,
	); err != nil {
		t.Fatal(err)
	}

	if window.Len() != 1 {
		t.Fatalf(
			"recent len = %d, want 1",
			window.Len(),
		)
	}

	cursor, ok, err := historical.Cursor(
		ctx,
		CursorName,
	)

	if err != nil || !ok || cursor != 10 {
		t.Fatalf(
			"cursor = %d ok=%v err=%v",
			cursor,
			ok,
			err,
		)
	}

	snapshot := status.Snapshot().Stream

	if !snapshot.Connected ||
		snapshot.LastEventAt.IsZero() ||
		snapshot.LastCursor != 10 ||
		snapshot.LastCheckpointCursor != 10 ||
		snapshot.SignalsProduced != 1 {
		t.Fatalf(
			"unexpected stream telemetry: %+v",
			snapshot,
		)
	}

	values := window.Recent(
		time.Time{},
	)

	if len(values) != 1 ||
		values[0].Author != "did:plc:alice" ||
		values[0].Source.Domain != "bsky.app" {
		t.Fatalf(
			"unexpected normalized signal: %+v",
			values,
		)
	}

	var durableSignals int

	if err := historical.DB().
		QueryRowContext(
			ctx,
			`SELECT COUNT(*) FROM signals`,
		).
		Scan(&durableSignals); err != nil {
		t.Fatal(err)
	}

	if durableSignals != 0 {
		t.Fatalf(
			"raw Jetstream signals persisted = %d, want 0",
			durableSignals,
		)
	}

	updated := testPostEvent(
		11,
		bskyjetstream.OpUpdate,
		"The protocol is accelerating faster now",
	)

	if err := collector.applyBatch(
		ctx,
		[]bskyjetstream.Event{updated},
		11,
	); err != nil {
		t.Fatal(err)
	}

	values = window.Recent(
		time.Time{},
	)

	if len(values) != 1 ||
		values[0].Text !=
			"The protocol is accelerating faster now" {
		t.Fatalf(
			"update was not folded: %+v",
			values,
		)
	}

	deleted := testPostEvent(
		12,
		bskyjetstream.OpDelete,
		"",
	)

	if err := collector.applyBatch(
		ctx,
		[]bskyjetstream.Event{deleted},
		12,
	); err != nil {
		t.Fatal(err)
	}

	if window.Len() != 0 {
		t.Fatalf(
			"recent len after delete = %d, want 0",
			window.Len(),
		)
	}

	cursor, ok, err = historical.Cursor(
		ctx,
		CursorName,
	)

	if err != nil || !ok || cursor != 12 {
		t.Fatalf(
			"cursor after delete = %d ok=%v err=%v",
			cursor,
			ok,
			err,
		)
	}

	snapshot = status.Snapshot().Stream

	if snapshot.SignalsProduced != 2 ||
		snapshot.EventsObserved != 3 {
		t.Fatalf(
			"delete incorrectly counted as normalized signal: %+v",
			snapshot,
		)
	}
}

func TestApplyBatchLastMutationWins(
	t *testing.T,
) {
	historical, err := history.Open(
		":memory:",
	)

	if err != nil {
		t.Fatal(err)
	}

	defer historical.Close()

	window := recent.New(
		100,
		time.Hour,
	)

	collector := New(
		historical,
		window,
		Config{},
	)

	ctx := context.Background()

	deleted := testPostEvent(
		20,
		bskyjetstream.OpDelete,
		"",
	)

	recreated := testPostEvent(
		21,
		bskyjetstream.OpCreate,
		"Recreated post should survive",
	)

	if err := collector.applyBatch(
		ctx,
		[]bskyjetstream.Event{
			deleted,
			recreated,
		},
		21,
	); err != nil {
		t.Fatal(err)
	}

	values := window.Recent(
		time.Time{},
	)

	if len(values) != 1 ||
		values[0].Text !=
			"Recreated post should survive" {
		t.Fatalf(
			"delete then recreate should keep final record: %+v",
			values,
		)
	}

	updated := testPostEvent(
		22,
		bskyjetstream.OpUpdate,
		"This should be deleted",
	)

	deletedLast := testPostEvent(
		23,
		bskyjetstream.OpDelete,
		"",
	)

	if err := collector.applyBatch(
		ctx,
		[]bskyjetstream.Event{
			updated,
			deletedLast,
		},
		23,
	); err != nil {
		t.Fatal(err)
	}

	if window.Len() != 0 {
		t.Fatalf(
			"update then delete should remove final record, len=%d",
			window.Len(),
		)
	}
}

func TestNormalizePostUsesStableATURIIdentity(
	t *testing.T,
) {
	event := bskyjetstream.Event{
		DID:  "did:plc:test",
		Kind: bskyjetstream.KindCommit,
		Commit: &bskyjetstream.Commit{
			Operation:  bskyjetstream.OpCreate,
			Collection: postsCollection,
			Rkey:       "xyz",
			Record: map[string]any{
				"text":      "hello trendinary",
				"createdAt": "2026-08-31T12:30:00Z",
			},
		},
	}

	signal, ok := normalizePost(event)

	if !ok {
		t.Fatal(
			"expected post to normalize",
		)
	}

	wantID :=
		"bsky:at://did:plc:test/app.bsky.feed.post/xyz"

	if signal.ID != wantID {
		t.Fatalf(
			"id = %q, want %q",
			signal.ID,
			wantID,
		)
	}

	if signal.PublishedAt !=
		"2026-08-31T12:30:00Z" {
		t.Fatalf(
			"published_at = %q",
			signal.PublishedAt,
		)
	}
}

type testCursorStore struct {
	load func(
		context.Context,
		string,
	) (uint64, bool, error)

	save func(
		context.Context,
		string,
		uint64,
	) error
}

func (s *testCursorStore) Cursor(
	ctx context.Context,
	name string,
) (uint64, bool, error) {
	if s.load == nil {
		return 0, false, nil
	}

	return s.load(
		ctx,
		name,
	)
}

func (s *testCursorStore) SaveCursor(
	ctx context.Context,
	name string,
	cursor uint64,
) error {
	if s.save == nil {
		return nil
	}

	return s.save(
		ctx,
		name,
		cursor,
	)
}

func TestLoadCursorHasBoundedDeadline(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	collector := New(
		nil,
		recent.New(100, time.Hour),
		Config{
			Status: status,
		},
	)

	collector.history = &testCursorStore{
		load: func(
			ctx context.Context,
			name string,
		) (uint64, bool, error) {
			if name != CursorName {
				t.Fatalf(
					"unexpected cursor name: %q",
					name,
				)
			}

			deadline, ok := ctx.Deadline()

			if !ok {
				t.Fatal(
					"cursor load has no deadline",
				)
			}

			remaining := time.Until(deadline)

			if remaining <= 0 ||
				remaining > cursorOperationTimeout {
				t.Fatalf(
					"unexpected cursor load deadline: %v",
					remaining,
				)
			}

			return 100, true, nil
		},
	}

	cursor, found, err := collector.loadCursor(
		context.Background(),
	)

	if err != nil || !found || cursor != 100 {
		t.Fatalf(
			"cursor=%d found=%v error=%v",
			cursor,
			found,
			err,
		)
	}

	snapshot := status.Snapshot().Stream

	if snapshot.Connected ||
		!snapshot.LastEventAt.IsZero() ||
		snapshot.LastCheckpointCursor != 100 {
		t.Fatalf(
			"cursor load manufactured stream activity: %+v",
			snapshot,
		)
	}
}

func TestCheckpointUsesBoundedDeadline(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	collector := New(
		nil,
		recent.New(100, time.Hour),
		Config{
			Status: status,
		},
	)

	collector.history = &testCursorStore{
		save: func(
			ctx context.Context,
			name string,
			cursor uint64,
		) error {
			if name != CursorName ||
				cursor != 101 {
				t.Fatalf(
					"unexpected checkpoint: %q %d",
					name,
					cursor,
				)
			}

			deadline, ok := ctx.Deadline()

			if !ok {
				t.Fatal(
					"checkpoint has no deadline",
				)
			}

			remaining := time.Until(deadline)

			if remaining <= 0 ||
				remaining > cursorOperationTimeout {
				t.Fatalf(
					"unexpected checkpoint deadline: %v",
					remaining,
				)
			}

			return nil
		},
	}

	if err := collector.checkpointCursor(
		context.Background(),
		101,
		true,
	); err != nil {
		t.Fatal(err)
	}

	snapshot := status.Snapshot().Stream

	if snapshot.LastCheckpointCursor != 101 ||
		snapshot.LastCheckpointAt.IsZero() {
		t.Fatalf(
			"checkpoint not published: %+v",
			snapshot,
		)
	}
}

func TestCheckpointHonorsParentCancellation(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	collector := New(
		nil,
		recent.New(100, time.Hour),
		Config{
			Status: status,
		},
	)

	collector.history = &testCursorStore{
		save: func(
			ctx context.Context,
			_ string,
			_ uint64,
		) error {
			<-ctx.Done()

			return ctx.Err()
		},
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		25*time.Millisecond,
	)

	defer cancel()

	started := time.Now()

	err := collector.checkpointCursor(
		ctx,
		101,
		true,
	)

	if !errors.Is(
		err,
		context.DeadlineExceeded,
	) {
		t.Fatalf(
			"error = %v, want deadline exceeded",
			err,
		)
	}

	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf(
			"checkpoint ignored cancellation: %v",
			elapsed,
		)
	}

	snapshot := status.Snapshot().Stream

	if snapshot.LastCheckpointCursor != 0 ||
		snapshot.CheckpointFailures != 1 {
		t.Fatalf(
			"unexpected failure telemetry: %+v",
			snapshot,
		)
	}
}

func TestApplyBatchPublishesEventBeforeCheckpoint(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	status.StreamConnecting(
		"https://jetstream.example",
	)

	status.StreamRestoredCursor(100)

	window := recent.New(
		100,
		time.Hour,
	)

	collector := New(
		nil,
		window,
		Config{
			Status: status,
		},
	)

	checkpointStarted :=
		make(chan struct{})

	releaseCheckpoint :=
		make(chan struct{})

	collector.history = &testCursorStore{
		save: func(
			ctx context.Context,
			_ string,
			_ uint64,
		) error {
			close(checkpointStarted)

			select {
			case <-releaseCheckpoint:
				return nil

			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}

	event := testPostEvent(
		101,
		bskyjetstream.OpCreate,
		"A real emerging social trend",
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- collector.applyBatch(
			ctx,
			[]bskyjetstream.Event{event},
			101,
		)
	}()

	select {
	case <-checkpointStarted:
	case <-time.After(2 * time.Second):
		t.Fatal(
			"checkpoint did not start",
		)
	}

	snapshot := status.Snapshot().Stream

	if !snapshot.Connected ||
		snapshot.LastEventAt.IsZero() ||
		snapshot.LastCursor != 101 ||
		snapshot.SignalsProduced != 1 {
		t.Fatalf(
			"event telemetry hidden by checkpoint: %+v",
			snapshot,
		)
	}

	if snapshot.LastCheckpointCursor != 100 {
		t.Fatal(
			"uncommitted checkpoint reported as durable",
		)
	}

	if window.Len() != 1 {
		t.Fatal(
			"event not available to scanner",
		)
	}

	close(releaseCheckpoint)

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal(
			"checkpoint did not complete",
		)
	}

	snapshot = status.Snapshot().Stream

	if snapshot.LastCheckpointCursor != 101 {
		t.Fatalf(
			"committed checkpoint not visible: %+v",
			snapshot,
		)
	}
}

func TestFailedCheckpointDoesNotEraseRealEvent(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	status.StreamRestoredCursor(100)

	collector := New(
		nil,
		recent.New(100, time.Hour),
		Config{
			Status: status,
		},
	)

	collector.history = &testCursorStore{
		save: func(
			context.Context,
			string,
			uint64,
		) error {
			return errors.New(
				"database unavailable",
			)
		},
	}

	event := testPostEvent(
		101,
		bskyjetstream.OpCreate,
		"A genuine observed post",
	)

	err := collector.applyBatch(
		context.Background(),
		[]bskyjetstream.Event{event},
		101,
	)

	if err == nil {
		t.Fatal(
			"checkpoint failure was suppressed",
		)
	}

	snapshot := status.Snapshot().Stream

	if snapshot.LastEventAt.IsZero() ||
		snapshot.LastCursor != 101 ||
		snapshot.LastCheckpointCursor != 100 ||
		snapshot.CheckpointFailures != 1 ||
		snapshot.LastCheckpointError == "" {
		t.Fatalf(
			"unexpected failed-checkpoint status: %+v",
			snapshot,
		)
	}
}

func TestStreamWatchdogCancelsBeforeFirstEvent(
	t *testing.T,
) {
	status := runtimeinfo.New(true, true)

	status.StreamConnecting(
		"https://jetstream.example",
	)

	collector := New(
		nil,
		recent.New(100, time.Hour),
		Config{
			Status:     status,
			StaleAfter: 40 * time.Millisecond,
		},
	)

	opts, mode :=
		collector.subscriptionOptions(
			0,
			false,
		)

	// Subscribe only constructs the client.
	// Events is intentionally never invoked, so no network
	// request is needed to exercise the watchdog.
	client, err := bskyjetstream.Subscribe(
		"https://jetstream.example",
		opts...,
	)

	if err != nil {
		t.Fatal(err)
	}

	defer client.Close()

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	defer cancel()

	stop := make(chan struct{})
	defer close(stop)

	stalled := make(chan struct{}, 1)
	done := make(chan struct{})

	go collector.watchLiveProgress(
		ctx,
		cancel,
		client,
		mode,
		time.Now().UTC(),
		stop,
		stalled,
		done,
	)

	select {
	case <-stalled:

	case <-time.After(2 * time.Second):
		t.Fatal(
			"watchdog ignored subscription without first event",
		)
	}

	select {
	case <-done:

	case <-time.After(2 * time.Second):
		t.Fatal(
			"watchdog did not finish",
		)
	}

	if ctx.Err() == nil {
		t.Fatal(
			"stalled subscription was not cancelled",
		)
	}

	if status.Snapshot().Stream.Connected {
		t.Fatal(
			"watchdog manufactured connection",
		)
	}
}

func testPostEvent(
	seq uint64,
	operation bskyjetstream.Operation,
	text string,
) bskyjetstream.Event {
	eventAt := time.Now().UTC().Add(
		time.Duration(seq) *
			time.Millisecond,
	)

	record := map[string]any(nil)

	if operation != bskyjetstream.OpDelete {
		record = map[string]any{
			"text": text,
			"createdAt": eventAt.Format(
				time.RFC3339Nano,
			),
		}
	}

	return bskyjetstream.Event{
		DID:    "did:plc:alice",
		Seq:    seq,
		TimeUS: eventAt.UnixMicro(),
		Kind:   bskyjetstream.KindCommit,
		Commit: &bskyjetstream.Commit{
			Operation:  operation,
			Collection: postsCollection,
			Rkey:       "abc",
			Record:     record,
		},
	}
}
