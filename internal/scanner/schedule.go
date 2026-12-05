package scanner

import (
	"context"
	"errors"
	"hash/fnv"
	"sync"
	"time"

	"github.com/chrisbirster/trendinary/internal/model"
)

// SourceStatus is the operational view of one public discovery adapter.
type SourceStatus struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Kind            string        `json:"kind"`
	Policy          string        `json:"policy,omitempty"`
	URL             string        `json:"url,omitempty"`
	TermsURL        string        `json:"terms_url,omitempty"`
	Enabled         bool          `json:"enabled"`
	Cadence         time.Duration `json:"cadence"`
	LastAttemptAt   time.Time     `json:"last_attempt_at,omitempty"`
	LastSuccessAt   time.Time     `json:"last_success_at,omitempty"`
	NextRunAt       time.Time     `json:"next_run_at,omitempty"`
	LastError       string        `json:"last_error,omitempty"`
	Failures        int           `json:"failures"`
	CachedSignals   int           `json:"cached_signals"`
	Attempts        int64         `json:"attempts"`
	Successes       int64         `json:"successes"`
	SignalsProduced int64         `json:"signals_produced"`
	LastDuration    time.Duration `json:"last_duration"`
	AverageDuration time.Duration `json:"average_duration"`
	HTTPRequests    int64         `json:"http_requests"`
	NotModified     int64         `json:"not_modified"`
	InFlight        bool          `json:"in_flight"`
}

type SourceMetadata struct {
	ID               string
	Name             string
	Kind             string
	Policy           string
	URL              string
	TermsURL         string
	Cadence          time.Duration
	DiscoveryTimeout time.Duration
	StartImmediately bool
}

type SourceStatusProvider interface {
	SourceStatus() SourceStatus
}

// requestDiagnosticsProvider is intentionally structural so ingest packages do
// not need to depend on the scanner package merely to report HTTP cache usage.
type requestDiagnosticsProvider interface {
	RequestDiagnostics() (
		requests int64,
		notModified int64,
	)
}

// ScheduledSource lets the scanner keep its fast global tick while respecting
// source-specific polling limits. Between polls it returns the last good batch.
type ScheduledSource struct {
	mu              sync.Mutex
	source          DiscoverySource
	meta            SourceMetadata
	now             func() time.Time
	cached          []model.Signal
	attempt         time.Time
	success         time.Time
	next            time.Time
	lastErr         string
	failures        int
	attempts        int64
	successes       int64
	signalsProduced int64
	lastDuration    time.Duration
	totalDuration   time.Duration
	completed       int64
	inFlight        bool
}

func NewScheduledSource(
	source DiscoverySource,
	meta SourceMetadata,
) *ScheduledSource {
	if meta.Cadence <= 0 {
		meta.Cadence = 15 * time.Minute
	}

	if meta.ID == "" {
		meta.ID = source.Name()
	}

	if meta.Name == "" {
		meta.Name = source.Name()
	}

	now := time.Now().UTC()

	next := time.Time{}

	if !meta.StartImmediately &&
		!startupWarmSource(meta) {
		delay := initialSourceDelay(
			meta.ID,
			meta.Cadence,
		)

		if delay > 0 {
			next = now.Add(delay)
		}
	}

	return &ScheduledSource{
		source: source,
		meta:   meta,
		now: func() time.Time {
			return time.Now().UTC()
		},
		next: next,
	}
}

func (s *ScheduledSource) Name() string {
	return s.meta.Name
}

func (s *ScheduledSource) DiscoveryTimeout() time.Duration {
	if s == nil {
		return 0
	}

	if s.meta.DiscoveryTimeout > 0 {
		return s.meta.DiscoveryTimeout
	}

	switch s.meta.ID {
	case "gdelt":
		return 16 * time.Second

	case "newsdata-api":
		return 13 * time.Second

	case "youtube-api":
		return 11 * time.Second

	default:
		return 0
	}
}

func startupWarmSource(meta SourceMetadata) bool {
	if bootstrapDiscoverySource(meta.ID) ||
		meta.Kind == "rss" {
		return true
	}

	switch meta.ID {
	case "gdelt", "newsdata-api", "youtube-api":
		return true

	default:
		return false
	}
}

func (s *ScheduledSource) Discover(
	ctx context.Context,
) ([]model.Signal, error) {
	if s == nil || s.source == nil {
		return nil, nil
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	now := s.now().UTC()

	s.mu.Lock()

	// A previous scan may have stopped waiting for an adapter that
	// has not yet honored cancellation. Never launch a second request
	// against that adapter while the previous one is still active.
	if s.inFlight {
		cached := cloneScheduledSignals(s.cached)
		s.mu.Unlock()

		return cached, nil
	}

	if !s.next.IsZero() && now.Before(s.next) {
		cached := cloneScheduledSignals(s.cached)
		s.mu.Unlock()

		return cached, nil
	}

	s.attempt = now
	s.attempts++
	s.inFlight = true

	s.mu.Unlock()

	started := time.Now()

	values, err := s.source.Discover(ctx)

	duration := time.Since(started)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.inFlight = false
	s.completed++
	s.lastDuration = duration
	s.totalDuration += duration

	// A source that returned after its cancellation deadline must not
	// overwrite the last good batch or manufacture a successful poll.
	if err == nil {
		err = ctx.Err()
	}

	if err != nil {
		s.failures++
		s.lastErr = err.Error()

		// Cancellation/deadline failures may reflect the scanner's
		// shared discovery budget rather than an unhealthy publisher.
		// Retry on a subsequent scan, with a short minimum delay.
		if errors.Is(err, context.Canceled) ||
			errors.Is(err, context.DeadlineExceeded) {
			s.next = s.now().UTC().Add(
				time.Minute,
			)

			return cloneScheduledSignals(s.cached), err
		}

		delay := s.meta.Cadence

		for i := 1; i < s.failures && i < 6; i++ {
			delay *= 2
		}

		if delay > 12*time.Hour {
			delay = 12 * time.Hour
		}

		s.next = now.Add(
			delay + sourceJitter(
				s.meta.ID,
				delay,
			),
		)

		return cloneScheduledSignals(s.cached), err
	}

	s.cached = model.CompactSignals(
		values,
		maxSignalsPerSource,
	)

	s.success = s.now().UTC()
	s.successes++
	s.signalsProduced += int64(len(values))
	s.lastErr = ""
	s.failures = 0

	s.next = now.Add(
		s.meta.Cadence +
			sourceJitter(
				s.meta.ID,
				s.meta.Cadence,
			),
	)

	return cloneScheduledSignals(s.cached), nil
}

func (s *ScheduledSource) SourceStatus() SourceStatus {
	if s == nil {
		return SourceStatus{}
	}

	s.mu.Lock()

	average := time.Duration(0)

	if s.completed > 0 {
		average = time.Duration(
			int64(s.totalDuration) / s.completed,
		)
	}

	status := SourceStatus{
		ID:              s.meta.ID,
		Name:            s.meta.Name,
		Kind:            s.meta.Kind,
		Policy:          s.meta.Policy,
		URL:             s.meta.URL,
		TermsURL:        s.meta.TermsURL,
		Enabled:         s.source != nil,
		Cadence:         s.meta.Cadence,
		LastAttemptAt:   s.attempt,
		LastSuccessAt:   s.success,
		NextRunAt:       s.next,
		LastError:       s.lastErr,
		Failures:        s.failures,
		CachedSignals:   len(s.cached),
		Attempts:        s.attempts,
		Successes:       s.successes,
		SignalsProduced: s.signalsProduced,
		LastDuration:    s.lastDuration,
		AverageDuration: average,
		InFlight:        s.inFlight,
	}

	source := s.source

	// Do not hold the scheduling mutex while querying adapter-specific
	// diagnostics. This avoids nested scheduler/adapter lock acquisition.
	s.mu.Unlock()

	if provider, ok := source.(requestDiagnosticsProvider); ok {
		status.HTTPRequests, status.NotModified =
			provider.RequestDiagnostics()
	}

	return status
}

func SourceStatuses(
	sources []DiscoverySource,
) []SourceStatus {
	out := make(
		[]SourceStatus,
		0,
		len(sources),
	)

	for _, source := range sources {
		if provider, ok := source.(SourceStatusProvider); ok {
			out = append(
				out,
				provider.SourceStatus(),
			)
		}
	}

	return out
}

func sourceHash(id string) uint32 {
	h := fnv.New32a()

	_, _ = h.Write([]byte(id))

	return h.Sum32()
}

func initialSourceDelay(
	id string,
	cadence time.Duration,
) time.Duration {
	if bootstrapDiscoverySource(id) {
		return 0
	}

	if cadence <= 0 {
		return 0
	}

	window := cadence

	if window > 10*time.Minute {
		window = 10 * time.Minute
	}

	if window < time.Minute {
		window = time.Minute
	}

	fraction :=
		float64(sourceHash(id)%10001) / 10000

	return time.Duration(
		float64(window) * fraction,
	)
}

func sourceJitter(
	id string,
	cadence time.Duration,
) time.Duration {
	if cadence <= 0 {
		return 0
	}

	// Stable 0-10% positive jitter prevents every source with the same cadence
	// from drifting back into lockstep after a long-running process.
	fraction :=
		float64(sourceHash(id)%1001) / 10000

	return time.Duration(
		float64(cadence) * fraction,
	)
}

func cloneScheduledSignals(
	values []model.Signal,
) []model.Signal {
	out := make(
		[]model.Signal,
		len(values),
	)

	copy(out, values)

	return out
}
