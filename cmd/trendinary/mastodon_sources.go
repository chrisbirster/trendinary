package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/chrisbirster/trendinary/internal/ingest/mastodon"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/scanner"
)

const mastodonDiscoveryTimeout = 2*mastodon.RequestTimeout + time.Second

type mastodonRegistration struct {
	source scanner.DiscoverySource
	meta   scanner.SourceMetadata
}

// mastodonApprovedOrigins accepts either an HTTPS origin
// or a bare hostname, then delegates actual validation
// to the existing Mastodon adapter.
//
// Invalid configurations fail closed.
func mastodonApprovedOrigins(
	raw string,
) ([]string, error) {
	if len(raw) > 1024 {
		return nil, fmt.Errorf(
			"Mastodon configuration exceeds byte budget",
		)
	}

	var origins []string

	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)

		if part == "" {
			continue
		}

		if !strings.Contains(part, "://") {
			if strings.ContainsAny(
				part,
				"/?#@:\\ \t\r\n",
			) {
				return nil, fmt.Errorf(
					"invalid Mastodon hostname",
				)
			}

			part = "https://" + part
		}

		origins = append(origins, part)
	}

	return mastodon.ApprovedInstances(
		strings.Join(origins, ","),
	)
}

// mastodonPollGuard enforces a minimum process-local
// interval between actual adapter invocations.
//
// ScheduledSource normally handles polling, caching and
// backoff. This additional guard prevents canceled
// discovery attempts from shortening the minimum remote
// request interval.
//
// This is not a distributed rate limiter and does not
// persist the polling timestamp across process restarts.
type mastodonPollGuard struct {
	source *mastodon.Source

	mu       sync.Mutex
	next     time.Time
	inFlight bool

	now func() time.Time
}

func newMastodonPollGuard(
	source *mastodon.Source,
) *mastodonPollGuard {
	return &mastodonPollGuard{
		source: source,
		now:    time.Now,
	}
}

func (g *mastodonPollGuard) Name() string {
	return g.source.Name()
}

func (g *mastodonPollGuard) RequestDiagnostics() (
	int64,
	int64,
) {
	return g.source.RequestDiagnostics()
}

func (g *mastodonPollGuard) Discover(
	ctx context.Context,
) ([]model.Signal, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	g.mu.Lock()

	now := g.now()

	if g.inFlight {
		g.mu.Unlock()

		return nil, fmt.Errorf(
			"Mastodon poll already in flight",
		)
	}

	if !g.next.IsZero() && now.Before(g.next) {
		g.mu.Unlock()

		return nil, fmt.Errorf(
			"Mastodon minimum polling interval not elapsed",
		)
	}

	// Consume the polling opportunity before any HTTP
	// request starts, including unsuccessful attempts.
	g.next = now.Add(mastodon.PollInterval)
	g.inFlight = true

	g.mu.Unlock()

	defer func() {
		g.mu.Lock()
		g.inFlight = false
		g.mu.Unlock()
	}()

	return g.source.Discover(ctx)
}

func configuredMastodonSources(
	raw string,
	disabled bool,
	currentMachine string,
	selectedMachine string,
	client *http.Client,
) ([]mastodonRegistration, error) {
	if disabled || strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	if selectedMachine != "" &&
		currentMachine != selectedMachine {
		return nil, nil
	}

	instances, err := mastodonApprovedOrigins(raw)

	if err != nil {
		return nil, err
	}

	if len(instances) == 0 {
		return nil, nil
	}

	out := make(
		[]mastodonRegistration,
		0,
		len(instances)*3,
	)

	for _, instance := range instances {
		for _, kind := range []mastodon.Kind{
			mastodon.Tags,
			mastodon.Statuses,
			mastodon.Links,
		} {
			source, err := mastodon.New(
				client,
				instance,
				kind,
			)

			if err != nil {
				// Do not partially enable an invalid
				// configuration.
				return nil, err
			}

			id := source.Name()

			out = append(
				out,
				mastodonRegistration{
					source: newMastodonPollGuard(
						source,
					),

					meta: scanner.SourceMetadata{
						ID: id,
						Name: "Mastodon " +
							string(kind) +
							" · " +
							strings.TrimPrefix(
								instance,
								"https://",
							),

						Kind:   "api",
						Policy: "operator-approved-public-api",

						URL: source.Endpoint(),

						TermsURL: instance +
							"/terms",

						Cadence: mastodon.PollInterval,

						DiscoveryTimeout: mastodonDiscoveryTimeout,

						// Preserve startup spreading.
						// Do not launch all pilot
						// requests immediately.
						StartImmediately: false,
					},
				},
			)
		}
	}

	return out, nil
}

// registerMastodonSources uses the application's
// existing scheduled discovery registration path.
func registerMastodonSources(
	add func(
		scanner.DiscoverySource,
		scanner.SourceMetadata,
	),
) {
	registrations, err := configuredMastodonSources(
		os.Getenv(
			"TRENDINARY_MASTODON_INSTANCES",
		),

		os.Getenv(
			"TRENDINARY_MASTODON_DISABLED",
		) == "1",

		strings.TrimSpace(
			os.Getenv("FLY_MACHINE_ID"),
		),

		strings.TrimSpace(
			os.Getenv(
				"TRENDINARY_MASTODON_MACHINE_ID",
			),
		),

		nil,
	)

	if err != nil {
		slog.Warn(
			"Mastodon pilot disabled: invalid configuration",
			"error", err,
		)

		return
	}

	for _, registration := range registrations {
		add(
			registration.source,
			registration.meta,
		)

		slog.Info(
			"Mastodon pilot source registered",
			"source", registration.meta.ID,
			"cadence", registration.meta.Cadence,
			"timeout", registration.meta.DiscoveryTimeout,
		)
	}
}
