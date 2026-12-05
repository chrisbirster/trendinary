package jetstream

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"
	"time"

	bskyjetstream "github.com/bluesky-social/jetstream"
	"github.com/chrisbirster/trendinary/internal/history"
	"github.com/chrisbirster/trendinary/internal/ingest/httpbudget"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/recent"
	"github.com/chrisbirster/trendinary/internal/runtimeinfo"
)

const (
	CursorName                   = "atproto-jetstream-v2-posts"
	postsCollection              = "app.bsky.feed.post"
	defaultHost                  = "https://jetstream.us-east.bsky.network"
	defaultStreamStaleAfter      = time.Minute
	freshStreamEventMaxAge       = 10 * time.Minute
	maxStreamWatchdogInterval    = 30 * time.Second
	minStreamWatchdogInterval    = 10 * time.Millisecond
	defaultCursorCheckpointEvery = 5 * time.Second
	cursorOperationTimeout       = 10 * time.Second
)

var (
	ErrFatal = errors.New(
		"trendinary jetstream fatal error",
	)

	ErrStreamEnded = errors.New(
		"trendinary jetstream stream ended",
	)
)

type Config struct {
	Host                  string
	BatchSize             int
	Status                *runtimeinfo.Status
	APIKey                string
	StaleAfter            time.Duration
	CursorCheckpointEvery time.Duration
}

// cursorStore provides a small testable boundary for durable
// cursor operations without requiring a live Turso database.
type cursorStore interface {
	Cursor(
		context.Context,
		string,
	) (uint64, bool, error)

	SaveCursor(
		context.Context,
		string,
		uint64,
	) error
}

type Collector struct {
	history              cursorStore
	recent               *recent.Store
	config               Config
	lastCursorCheckpoint time.Time
}

func New(
	historical *history.Store,
	recentSignals *recent.Store,
	config Config,
) *Collector {
	if config.Host == "" {
		config.Host = defaultHost
	}

	if config.BatchSize <= 0 {
		config.BatchSize = 32
	}

	config.BatchSize = min(
		config.BatchSize,
		32,
	)

	if config.StaleAfter <= 0 {
		config.StaleAfter =
			defaultStreamStaleAfter
	}

	if config.CursorCheckpointEvery <= 0 {
		config.CursorCheckpointEvery =
			defaultCursorCheckpointEvery
	}

	config.APIKey = strings.TrimSpace(
		config.APIKey,
	)

	if config.APIKey == "" {
		config.APIKey = strings.TrimSpace(
			os.Getenv("TRENDINARY_JETSTREAM_API_KEY"),
		)
	}

	var cursors cursorStore

	if historical != nil {
		cursors = historical
	}

	return &Collector{
		history: cursors,
		recent:  recentSignals,
		config:  config,
	}
}

func (c *Collector) Host() string {
	return c.config.Host
}

func (c *Collector) subscriptionOptions(
	cursor uint64,
	hasCursor bool,
) ([]bskyjetstream.Option, string) {
	opts := []bskyjetstream.Option{
		bskyjetstream.WithKinds(
			[]bskyjetstream.Kind{
				bskyjetstream.KindCommit,
			},
		),
		bskyjetstream.WithCollection(
			postsCollection,
		),
		bskyjetstream.WithBatchSize(
			c.config.BatchSize,
		),
		bskyjetstream.WithDownloadConcurrency(1),
		bskyjetstream.WithSegmentStripes(1),
		bskyjetstream.WithZstdCompression(false),
		bskyjetstream.WithHTTPClient(
			httpbudget.NewStreamClient(),
		),
	}

	if !hasCursor {
		return opts, "live"
	}

	// Archive replay is deliberately prohibited. Jetstream v0.2.1
	// allocates an entire archive segment (about 246 MiB in production)
	// before yielding events, which is a fatal OOM on a 256 MiB machine.
	// A configured API key must never implicitly enable it.

	opts = append(
		opts,
		bskyjetstream.WithLiveCursor(
			cursor,
		),
	)

	return opts, "live-resume"
}

func liveCursorTooOld(err error) bool {
	if err == nil {
		return false
	}

	message := strings.ToLower(
		err.Error(),
	)

	return strings.Contains(
		message,
		"live cursor too old",
	) || strings.Contains(
		message,
		"cursor too old",
	)
}

func watchdogInterval(
	staleAfter time.Duration,
) time.Duration {
	interval := staleAfter / 4

	if interval > maxStreamWatchdogInterval {
		interval = maxStreamWatchdogInterval
	}

	if interval < minStreamWatchdogInterval {
		interval = minStreamWatchdogInterval
	}

	return interval
}

func streamProgressed(
	snapshot runtimeinfo.StreamSnapshot,
	lastCursor uint64,
	lastEventAt time.Time,
) bool {
	return snapshot.LastCursor != lastCursor ||
		snapshot.LastEventAt.After(
			lastEventAt,
		)
}

func shouldDropResumeGap(
	mode string,
	apiKey string,
	snapshot runtimeinfo.StreamSnapshot,
	now time.Time,
) bool {
	_ = apiKey

	if mode != "live-resume" {
		return false
	}

	if snapshot.LastEventAt.IsZero() {
		return true
	}

	return now.UTC().Sub(
		snapshot.LastEventAt,
	) > freshStreamEventMaxAge
}

func resumeFreshnessExpired(
	mode string,
	apiKey string,
	snapshot runtimeinfo.StreamSnapshot,
	connectedAt time.Time,
	now time.Time,
	grace time.Duration,
) bool {
	if !shouldDropResumeGap(
		mode,
		apiKey,
		snapshot,
		now,
	) {
		return false
	}

	if grace <= 0 {
		grace = defaultStreamStaleAfter
	}

	return connectedAt.IsZero() ||
		now.UTC().Sub(
			connectedAt.UTC(),
		) >= grace
}

func recycleStalledSubscription(
	cancel context.CancelFunc,
	client *bskyjetstream.Client,
) {
	if cancel != nil {
		cancel()
	}

	if client != nil {
		_ = client.Close()
	}
}

// watchLiveProgress monitors both initial connection establishment
// and ongoing event consumption.
//
// Do not skip disconnected subscriptions: a client that never receives
// its first event must also be eligible for watchdog recovery.
//
// Authenticated archive replay remains exempt from the public live
// freshness deadline, but not from the no-progress watchdog.
func (c *Collector) watchLiveProgress(
	ctx context.Context,
	cancel context.CancelFunc,
	client *bskyjetstream.Client,
	mode string,
	connectedAt time.Time,
	stop <-chan struct{},
	stalled chan<- struct{},
	done chan<- struct{},
) {
	defer close(done)

	if c == nil ||
		client == nil ||
		c.config.Status == nil ||
		c.config.StaleAfter <= 0 {
		return
	}

	initial := c.config.Status.Snapshot().Stream

	lastCursor := initial.LastCursor
	lastEventAt := initial.LastEventAt
	lastBatches := initial.Batches
	lastProgressAt := connectedAt

	ticker := time.NewTicker(
		watchdogInterval(
			c.config.StaleAfter,
		),
	)

	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-stop:
			return

		case now := <-ticker.C:
			snapshot :=
				c.config.Status.Snapshot().Stream

			if resumeFreshnessExpired(
				mode,
				c.config.APIKey,
				snapshot,
				connectedAt,
				now,
				c.config.StaleAfter,
			) {
				slog.Warn(
					"jetstream public resume is stale; abandoning gap and attaching at current live tip",
					"host", c.config.Host,
					"last_event_at",
					snapshot.LastEventAt,
					"last_cursor",
					snapshot.LastCursor,
					"subscription_started_at",
					connectedAt,
				)

				select {
				case stalled <- struct{}{}:
				default:
				}

				recycleStalledSubscription(
					cancel,
					client,
				)

				return
			}

			progressed := streamProgressed(
				snapshot,
				lastCursor,
				lastEventAt,
			) || snapshot.Batches > lastBatches

			if progressed {
				lastCursor = snapshot.LastCursor
				lastEventAt = snapshot.LastEventAt
				lastBatches = snapshot.Batches
				lastProgressAt = now.UTC()

				continue
			}

			if now.UTC().Sub(
				lastProgressAt,
			) < c.config.StaleAfter {
				continue
			}

			slog.Warn(
				"jetstream stream stalled; recycling subscription",
				"host", c.config.Host,
				"connected", snapshot.Connected,
				"mode", mode,
				"last_event_at", snapshot.LastEventAt,
				"last_cursor", snapshot.LastCursor,
				"last_checkpoint_cursor",
				snapshot.LastCheckpointCursor,
				"batches", snapshot.Batches,
				"stale_after",
				c.config.StaleAfter,
			)

			select {
			case stalled <- struct{}{}:
			default:
			}

			recycleStalledSubscription(
				cancel,
				client,
			)

			return
		}
	}
}

func (c *Collector) loadCursor(
	ctx context.Context,
) (uint64, bool, error) {
	cursorCtx, cancel := context.WithTimeout(
		ctx,
		cursorOperationTimeout,
	)

	defer cancel()

	started := time.Now()

	slog.Info(
		"jetstream cursor load started",
		"timeout", cursorOperationTimeout,
	)

	cursor, found, err := c.history.Cursor(
		cursorCtx,
		CursorName,
	)

	if err != nil {
		slog.Warn(
			"jetstream cursor load failed",
			"duration", time.Since(started),
			"error", err,
		)

		return 0, false, fmt.Errorf(
			"load jetstream cursor: %w",
			err,
		)
	}

	if found {
		c.config.Status.StreamRestoredCursor(
			cursor,
		)
	}

	slog.Info(
		"jetstream cursor load complete",
		"duration", time.Since(started),
		"has_cursor", found,
		"cursor", cursor,
	)

	return cursor, found, nil
}

// Run consumes app.bsky.feed.post commits until the context is
// cancelled or Jetstream reports a terminal failure.
//
// A configured API key uses authenticated archive replay from
// the durable cursor before cutting over to the live stream.
func (c *Collector) Run(
	ctx context.Context,
) error {
	if c.history == nil || c.recent == nil {
		return fmt.Errorf(
			"jetstream collector dependencies are incomplete",
		)
	}

	cursor, hasCursor, err := c.loadCursor(
		ctx,
	)

	if err != nil {
		return err
	}

	opts, mode := c.subscriptionOptions(
		cursor,
		hasCursor,
	)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		c.config.Status.StreamConnecting(
			c.config.Host,
		)

		if mode == "live-resume" {
			slog.Warn(
				"jetstream archive replay disabled; resuming public live tail from cursor",
				"cursor", cursor,
				"configure",
				"TRENDINARY_JETSTREAM_API_KEY",
			)
		} else {
			slog.Info(
				"jetstream subscription configured",
				"mode", mode,
				"has_cursor", hasCursor,
			)
		}

		client, err := bskyjetstream.Subscribe(
			c.config.Host,
			opts...,
		)

		if err != nil {
			return fmt.Errorf(
				"subscribe jetstream: %w",
				err,
			)
		}

		// Subscribe constructs a client but does not establish
		// a real network connection. Leave Connected false.
		streamCtx, streamCancel :=
			context.WithCancel(ctx)

		subscriptionStartedAt :=
			time.Now().UTC()

		watchdogStop := make(chan struct{})
		watchdogStalled := make(chan struct{}, 1)
		watchdogDone := make(chan struct{})

		go c.watchLiveProgress(
			streamCtx,
			streamCancel,
			client,
			mode,
			subscriptionStartedAt,
			watchdogStop,
			watchdogStalled,
			watchdogDone,
		)

		cleanup := func() {
			close(watchdogStop)
			streamCancel()
			_ = client.Close()
			<-watchdogDone
		}

		slog.Info(
			"jetstream awaiting first event",
			"mode", mode,
			"host", c.config.Host,
			"batch_size", c.config.BatchSize,
			"has_cursor", hasCursor,
		)

		restartAtLiveTip := false
		firstBatch := true

		for batch, streamErr := range client.Events(streamCtx) {

			if streamErr != nil {
				if errors.Is(
					streamErr,
					bskyjetstream.ErrFatal,
				) {
					if mode == "live-resume" &&
						liveCursorTooOld(streamErr) {

						slog.Warn(
							"jetstream live cursor is outside server lookback; dropping unreplayable gap and attaching at current live tip",
							"cursor", cursor,
							"configure_archive_replay",
							"TRENDINARY_JETSTREAM_API_KEY",
						)

						c.config.Status.
							StreamDisconnected(
								streamErr,
								0,
							)

						restartAtLiveTip = true

						break
					}

					cleanup()

					return fmt.Errorf(
						"%w: %v",
						ErrFatal,
						streamErr,
					)
				}

				slog.Warn(
					"recoverable jetstream error",
					"error", streamErr,
				)

				c.config.Status.StreamDisconnected(
					streamErr,
					0,
				)

				continue
			}

			if batch == nil ||
				len(batch.Events()) == 0 {
				continue
			}

			if firstBatch {
				firstBatch = false

				slog.Info(
					"jetstream first batch received",
					"mode", mode,
					"events",
					len(batch.Events()),
					"cursor",
					batch.LastCursor(),
					"connect_duration",
					time.Since(
						subscriptionStartedAt,
					),
				)
			}

			// Use the subscription context so watchdog cancellation
			// propagates into any in-progress checkpoint operation.
			if err := c.applyBatch(
				streamCtx,
				batch.Events(),
				batch.LastCursor(),
			); err != nil {
				cleanup()

				return err
			}

			cursor = batch.LastCursor()
			hasCursor = cursor > 0
		}

		// Preserve the last successfully processed cursor.
		// The final checkpoint uses a separate bounded context,
		// even if the subscription watchdog cancelled streamCtx.
		if cursor > 0 && ctx.Err() == nil {
			if err := c.checkpointCursor(
				ctx,
				cursor,
				true,
			); err != nil {
				cleanup()

				return err
			}
		}

		cleanup()

		stalled := false

		select {
		case <-watchdogStalled:
			stalled = true

		default:
		}

		if restartAtLiveTip {
			cursor = 0
			hasCursor = false

			opts, mode =
				c.subscriptionOptions(
					0,
					false,
				)

			continue
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}

		if stalled {
			snapshot :=
				c.config.Status.Snapshot().Stream

			c.config.Status.StreamDisconnected(
				ErrStreamEnded,
				0,
			)

			if shouldDropResumeGap(
				mode,
				c.config.APIKey,
				snapshot,
				time.Now().UTC(),
			) {
				slog.Warn(
					"jetstream public cursor resume stalled on stale history; attaching at current live tip",
					"cursor", cursor,
					"last_event_at",
					snapshot.LastEventAt,
					"configure_archive_replay",
					"TRENDINARY_JETSTREAM_API_KEY",
				)

				cursor = 0
				hasCursor = false
			}

			opts, mode =
				c.subscriptionOptions(
					cursor,
					hasCursor,
				)

			continue
		}

		return ErrStreamEnded
	}
}

// applyBatch folds Jetstream mutations into the bounded in-memory
// attention window.
//
// Raw posts are intentionally not persisted. Only scanner-selected
// trend evidence is written to Turso. The cursor is checkpointed
// periodically.
//
// Observed activity is recorded before the checkpoint so a slow
// database write does not hide actual network ingestion.
func (c *Collector) applyBatch(
	ctx context.Context,
	events []bskyjetstream.Event,
	cursor uint64,
) error {
	upserts := make(
		map[string]observedSignal,
	)

	deletes := make(
		map[string]struct{},
	)

	latestObserved := time.Time{}

	for _, event := range events {
		if event.Kind != bskyjetstream.KindCommit ||
			event.Commit == nil ||
			event.Commit.Collection != postsCollection {
			continue
		}

		observed := eventTime(event)

		if observed.After(latestObserved) {
			latestObserved = observed
		}

		id := signalID(
			event.DID,
			event.Commit.Rkey,
		)

		if id == "" {
			continue
		}

		if event.Commit.Operation ==
			bskyjetstream.OpDelete {

			delete(upserts, id)
			deletes[id] = struct{}{}

			continue
		}

		signal, ok := normalizePost(event)

		if !ok {
			if event.Commit.Operation ==
				bskyjetstream.OpUpdate {

				delete(upserts, id)
				deletes[id] = struct{}{}
			}

			continue
		}

		delete(deletes, id)

		upserts[id] = observedSignal{
			signal:     signal,
			observedAt: observed,
		}
	}

	upsertIDs := make(
		[]string,
		0,
		len(upserts),
	)

	for id := range upserts {
		upsertIDs = append(
			upsertIDs,
			id,
		)
	}

	sort.Strings(upsertIDs)

	for _, id := range upsertIDs {
		item := upserts[id]

		c.recent.Upsert(
			item.signal,
			item.observedAt,
		)
	}

	deleteIDs := make(
		[]string,
		0,
		len(deletes),
	)

	for id := range deletes {
		deleteIDs = append(
			deleteIDs,
			id,
		)
	}

	sort.Strings(deleteIDs)

	for _, id := range deleteIDs {
		c.recent.Delete(id)
	}

	// Record real event consumption BEFORE any durable checkpoint.
	// This does not claim that the observed cursor was committed.
	if !latestObserved.IsZero() {
		c.config.Status.StreamObserved(
			cursor,
			len(events),
			len(upserts),
			latestObserved,
		)
	}

	if err := c.checkpointCursor(
		ctx,
		cursor,
		false,
	); err != nil {
		return err
	}

	return nil
}

func (c *Collector) checkpointCursor(
	ctx context.Context,
	cursor uint64,
	force bool,
) error {
	if cursor == 0 {
		return nil
	}

	now := time.Now().UTC()

	if !force &&
		!c.lastCursorCheckpoint.IsZero() &&
		now.Sub(c.lastCursorCheckpoint) <
			c.config.CursorCheckpointEvery {
		return nil
	}

	checkpointCtx, cancel :=
		context.WithTimeout(
			ctx,
			cursorOperationTimeout,
		)

	defer cancel()

	started := time.Now()

	// The first checkpoint is especially useful when diagnosing
	// cold-start failures. Subsequent checkpoints use debug logs
	// to avoid flooding production logging.
	firstCheckpoint :=
		c.lastCursorCheckpoint.IsZero()

	if firstCheckpoint {
		slog.Info(
			"jetstream first checkpoint started",
			"cursor", cursor,
			"timeout", cursorOperationTimeout,
		)
	} else {
		slog.Debug(
			"jetstream checkpoint started",
			"cursor", cursor,
		)
	}

	err := c.history.SaveCursor(
		checkpointCtx,
		CursorName,
		cursor,
	)

	if err != nil {
		c.config.Status.StreamCheckpointFailed(
			err,
		)

		slog.Warn(
			"jetstream checkpoint failed",
			"cursor", cursor,
			"duration", time.Since(started),
			"error", err,
		)

		return fmt.Errorf(
			"save jetstream cursor: %w",
			err,
		)
	}

	completed := time.Now().UTC()

	c.lastCursorCheckpoint = completed

	c.config.Status.StreamCheckpointed(
		cursor,
		completed,
	)

	if firstCheckpoint {
		slog.Info(
			"jetstream first checkpoint complete",
			"cursor", cursor,
			"duration", time.Since(started),
		)
	} else {
		slog.Debug(
			"jetstream checkpoint complete",
			"cursor", cursor,
			"duration", time.Since(started),
		)
	}

	return nil
}

type observedSignal struct {
	signal     model.Signal
	observedAt time.Time
}

func normalizePost(
	event bskyjetstream.Event,
) (model.Signal, bool) {
	if event.Commit == nil ||
		event.Commit.Record == nil {
		return model.Signal{}, false
	}

	text, _ :=
		event.Commit.Record["text"].(string)

	text = strings.TrimSpace(text)

	if text == "" {
		return model.Signal{}, false
	}

	createdAt, _ :=
		event.Commit.Record["createdAt"].(string)

	uri := postURI(
		event.DID,
		event.Commit.Rkey,
	)

	if uri == "" {
		return model.Signal{}, false
	}

	return model.Signal{
		ID: "bsky:" + uri,
		Source: model.Source{
			Name:   "Bluesky",
			Domain: "bsky.app",
			URL:    "https://bsky.app/",
		},
		Text: text,
		URL: fmt.Sprintf(
			"https://bsky.app/profile/%s/post/%s",
			event.DID,
			event.Commit.Rkey,
		),
		Author:      event.DID,
		AuthorID:    event.DID,
		PublishedAt: createdAt,
	}, true
}

func signalID(
	did string,
	rkey string,
) string {
	uri := postURI(
		did,
		rkey,
	)

	if uri == "" {
		return ""
	}

	return "bsky:" + uri
}

func postURI(
	did string,
	rkey string,
) string {
	did = strings.TrimSpace(did)
	rkey = strings.TrimSpace(rkey)

	if did == "" ||
		rkey == "" ||
		len(did) > 512 ||
		len(rkey) > 256 {
		return ""
	}

	return fmt.Sprintf(
		"at://%s/%s/%s",
		did,
		postsCollection,
		rkey,
	)
}

func eventTime(
	event bskyjetstream.Event,
) time.Time {
	if event.TimeUS > 0 {
		return time.UnixMicro(
			event.TimeUS,
		).UTC()
	}

	return time.Now().UTC()
}
