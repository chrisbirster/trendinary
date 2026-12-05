package runtimeinfo

import (
	"sync"
	"time"
)

type StreamSnapshot struct {
	Enabled              bool          `json:"enabled"`
	Connected            bool          `json:"connected"`
	Host                 string        `json:"host,omitempty"`
	LastEventAt          time.Time     `json:"last_event_at,omitempty"`
	LastCursor           uint64        `json:"last_cursor,omitempty"`
	LastBatchSize        int           `json:"last_batch_size,omitempty"`
	LastError            string        `json:"last_error,omitempty"`
	RetryIn              time.Duration `json:"retry_in,omitempty"`
	Reconnects           int           `json:"reconnects"`
	LastAttemptAt        time.Time     `json:"last_attempt_at,omitempty"`
	Attempts             int64         `json:"attempts"`
	Successes            int64         `json:"successes"`
	Failures             int           `json:"failures"`
	SignalsProduced      int64         `json:"signals_produced"`
	Batches              int64         `json:"batches"`
	EventsObserved       int64         `json:"events_observed"`
	LastCheckpointCursor uint64        `json:"last_checkpoint_cursor"`
	LastCheckpointAt     time.Time     `json:"last_checkpoint_at,omitempty"`
	CheckpointFailures   int64         `json:"checkpoint_failures"`
	LastCheckpointError  string        `json:"last_checkpoint_error,omitempty"`
}

type ScannerSnapshot struct {
	Enabled       bool      `json:"enabled"`
	Running       bool      `json:"running"`
	LastStartedAt time.Time `json:"last_started_at,omitempty"`
	LastSuccessAt time.Time `json:"last_success_at,omitempty"`
	LastError     string    `json:"last_error,omitempty"`
	Signals       int       `json:"signals"`
	Clusters      int       `json:"clusters"`
	Trends        int       `json:"trends"`
	Warnings      int       `json:"warnings"`
}

type SourceSnapshot struct {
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

type Snapshot struct {
	Stream  StreamSnapshot   `json:"stream"`
	Scanner ScannerSnapshot  `json:"scanner"`
	Sources []SourceSnapshot `json:"sources,omitempty"`
}

type Status struct {
	mu      sync.RWMutex
	stream  StreamSnapshot
	scanner ScannerSnapshot
	sources []SourceSnapshot
}

func New(
	streamEnabled bool,
	scannerEnabled bool,
) *Status {
	return &Status{
		stream: StreamSnapshot{
			Enabled: streamEnabled,
		},
		scanner: ScannerSnapshot{
			Enabled: scannerEnabled,
		},
	}
}

// StreamConnecting records a real subscription attempt.
// It does not imply that a connection has been established.
func (s *Status) StreamConnecting(host string) {
	if s == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.stream.Host = host
	s.stream.Connected = false
	s.stream.RetryIn = 0
	s.stream.Attempts++
	s.stream.LastAttemptAt = time.Now().UTC()
}

// StreamConnected must only be used when a real transport connection
// is known to have been established.
//
// The Jetstream collector uses StreamObserved instead because creating
// a Jetstream client does not establish its network connection.
func (s *Status) StreamConnected(host string) {
	if s == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.stream.Connected {
		s.stream.Successes++
	}

	s.stream.Host = host
	s.stream.Connected = true
	s.stream.LastError = ""
	s.stream.RetryIn = 0
	s.stream.Failures = 0
}

// StreamBatch preserves the existing runtime status interface.
// A cursor-only update must not manufacture a connection or an event.
func (s *Status) StreamBatch(
	cursor uint64,
	batchSize int,
	observedAt time.Time,
) {
	s.StreamObserved(
		cursor,
		batchSize,
		0,
		observedAt,
	)
}

// StreamObserved reports actual event consumption separately from
// durable database checkpointing.
//
// signalsProduced counts normalized upserts, not raw events.
// A batch can contain deletes or other non-signal mutations.
func (s *Status) StreamObserved(
	cursor uint64,
	batchSize int,
	signalsProduced int,
	observedAt time.Time,
) {
	if s == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.stream.LastCursor = cursor
	s.stream.LastBatchSize = batchSize

	if batchSize <= 0 || observedAt.IsZero() {
		return
	}

	if !s.stream.Connected {
		s.stream.Successes++
	}

	s.stream.Connected = true
	s.stream.LastError = ""
	s.stream.RetryIn = 0
	s.stream.Failures = 0

	s.stream.LastEventAt = observedAt.UTC()
	s.stream.Batches++
	s.stream.EventsObserved += int64(batchSize)

	if signalsProduced > 0 {
		s.stream.SignalsProduced += int64(
			signalsProduced,
		)
	}
}

// StreamRestoredCursor records a cursor read from durable storage.
// Loading a cursor is not proof of new stream activity.
func (s *Status) StreamRestoredCursor(cursor uint64) {
	if s == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.stream.LastCheckpointCursor = cursor
}

// StreamCheckpointed records a successful durable cursor write.
func (s *Status) StreamCheckpointed(
	cursor uint64,
	at time.Time,
) {
	if s == nil {
		return
	}

	if at.IsZero() {
		at = time.Now().UTC()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.stream.LastCheckpointCursor = cursor
	s.stream.LastCheckpointAt = at.UTC()
	s.stream.LastCheckpointError = ""
}

// StreamCheckpointFailed preserves the last successfully committed
// cursor while exposing the failure separately from event freshness.
func (s *Status) StreamCheckpointFailed(err error) {
	if s == nil || err == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.stream.CheckpointFailures++
	s.stream.LastCheckpointError = err.Error()
}

func (s *Status) StreamDisconnected(
	err error,
	retryIn time.Duration,
) {
	if s == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.stream.Connected = false
	s.stream.RetryIn = retryIn
	s.stream.Reconnects++

	if err != nil {
		s.stream.LastError = err.Error()
		s.stream.Failures++
	}
}

func (s *Status) StreamFatal(err error) {
	if s == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.stream.Connected = false
	s.stream.RetryIn = 0

	if err != nil {
		s.stream.LastError = err.Error()
		s.stream.Failures++
	}
}

func (s *Status) ScanStarted(at time.Time) {
	if s == nil {
		return
	}

	if at.IsZero() {
		at = time.Now().UTC()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.scanner.Running = true
	s.scanner.LastStartedAt = at.UTC()
}

func (s *Status) ScanSucceeded(
	at time.Time,
	signals int,
	clusters int,
	trends int,
	warnings int,
) {
	if s == nil {
		return
	}

	if at.IsZero() {
		at = time.Now().UTC()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.scanner.Running = false
	s.scanner.LastSuccessAt = at.UTC()
	s.scanner.LastError = ""
	s.scanner.Signals = signals
	s.scanner.Clusters = clusters
	s.scanner.Trends = trends
	s.scanner.Warnings = warnings
}

func (s *Status) ScanFailed(err error) {
	if s == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.scanner.Running = false

	if err != nil {
		s.scanner.LastError = err.Error()
	}
}

func (s *Status) SetSources(
	values []SourceSnapshot,
) {
	if s == nil {
		return
	}

	copyValues := append(
		[]SourceSnapshot(nil),
		values...,
	)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.sources = copyValues
}

func (s *Status) Snapshot() Snapshot {
	if s == nil {
		return Snapshot{}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	return Snapshot{
		Stream:  s.stream,
		Scanner: s.scanner,
		Sources: append(
			[]SourceSnapshot(nil),
			s.sources...,
		),
	}
}
