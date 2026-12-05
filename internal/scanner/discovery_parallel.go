package scanner

import (
	"context"
	"fmt"
	"time"

	"github.com/chrisbirster/trendinary/internal/model"
)

const (
	maxConcurrentDiscoverySources = 4
	perSourceDiscoveryTimeout     = 8 * time.Second
	maxSignalsPerSource           = 250
	maxExtraDiscoverySignals      = 3000
)

// Process-wide slots also bound adapters left running by a cancelled scan.
var discoverySlots = make(chan struct{}, maxConcurrentDiscoverySources)

type discoveryResult struct {
	index  int
	name   string
	values []model.Signal
	err    error
}

type discoveryTimeoutProvider interface {
	DiscoveryTimeout() time.Duration
}

func discoveryTimeout(source DiscoverySource) time.Duration {
	if provider, ok := source.(discoveryTimeoutProvider); ok {
		if timeout := provider.DiscoveryTimeout(); timeout > 0 {
			return timeout
		}
	}
	return perSourceDiscoveryTimeout
}

// discoverExtraSources polls independent adapters concurrently while preserving
// deterministic source order in the combined discovery slice. A slow publisher
// gets its own timeout instead of consuming the scanner's entire run budget.
// ScheduledSource still owns cadence/cache behavior, so sources that are not due
// return their cached batch immediately without making a network request.
//
// The parent scanner deadline is also authoritative. We must not wait forever
// for an adapter that ignores context cancellation; otherwise a single bad
// source can leave the scanner permanently marked running.
func discoverExtraSources(ctx context.Context, sources []DiscoverySource) ([]model.Signal, []string) {
	if len(sources) == 0 {
		return nil, nil
	}

	results := make([]discoveryResult, len(sources))
	completed := make([]bool, len(sources))
	resultCh := make(chan discoveryResult, len(sources))
	jobs := make(chan int, len(sources))
	pending := 0
	for index, source := range sources {
		if source != nil {
			jobs <- index
			pending++
		}
	}
	close(jobs)

	for worker := 0; worker < min(pending, maxConcurrentDiscoverySources); worker++ {
		go func() {
			for index := range jobs {
				if ctx.Err() != nil {
					return
				}
				select {
				case discoverySlots <- struct{}{}:
				case <-ctx.Done():
					return
				}
				if ctx.Err() != nil {
					<-discoverySlots
					return
				}
				result := func() discoveryResult {
					defer func() { <-discoverySlots }()
					source := sources[index]
					result := discoveryResult{index: index, name: source.Name()}
					sourceCtx, cancel := context.WithTimeout(ctx, discoveryTimeout(source))
					defer cancel()
					result.values, result.err = source.Discover(sourceCtx)
					result.values = model.CompactSignals(result.values, maxSignalsPerSource)
					return result
				}()
				// The channel has room for every source even after a deadline.
				resultCh <- result
			}
		}()
	}

	received := 0
	for received < pending {
		select {
		case result := <-resultCh:
			results[result.index] = result
			completed[result.index] = true
			received++
		case <-ctx.Done():
			// Preserve any results already waiting in the buffered channel before
			// returning partial discovery data at the scanner deadline.
			for {
				select {
				case result := <-resultCh:
					if !completed[result.index] {
						results[result.index] = result
						completed[result.index] = true
						received++
					}
				default:
					values, warnings := collectDiscoveryResults(results, completed)
					warnings = append(warnings, fmt.Sprintf("discovery deadline: %v (%d source(s) unfinished)", ctx.Err(), pending-received))
					return values, warnings
				}
			}
		}
	}

	return collectDiscoveryResults(results, completed)
}

func collectDiscoveryResults(results []discoveryResult, completed []bool) ([]model.Signal, []string) {
	values := make([]model.Signal, 0)
	warnings := make([]string, 0)
	total := 0
	for index, result := range results {
		if index >= len(completed) || !completed[index] {
			continue
		}
		total += len(result.values)
		if result.err != nil {
			name := result.name
			if name == "" {
				name = fmt.Sprintf("source-%d", result.index+1)
			}
			warnings = append(warnings, fmt.Sprintf("%s discovery: %v", name, result.err))
		}
	}
	if total <= maxExtraDiscoverySignals {
		for index, result := range results {
			if index < len(completed) && completed[index] {
				values = append(values, result.values...)
			}
		}
		return values, warnings
	}

	// When the budget is exhausted, take one item per source per round
	// rather than allowing early feeds to crowd out later publishers.
	for offset := 0; len(values) < maxExtraDiscoverySignals; offset++ {
		for index, result := range results {
			if index < len(completed) && completed[index] && offset < len(result.values) {
				values = append(values, result.values[offset])
				if len(values) == maxExtraDiscoverySignals {
					break
				}
			}
		}
	}
	warnings = append(warnings, fmt.Sprintf("discovery budget retained %d of %d signals", len(values), total))
	return values, warnings
}
