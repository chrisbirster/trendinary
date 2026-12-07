package scanner

import (
	"time"

	"github.com/chrisbirster/trendinary/internal/history"
)

// Prior lifecycle comparisons require an actual earlier snapshot within the
// configured baseline window. Zero is a valid observed score, not a sentinel.
func lifecyclePrior(b history.Baseline, now time.Time, window time.Duration) (score int, cold, unknown bool) {
	p := b.Latest
	if b.Observations <= 0 || p == nil || window <= 0 ||
		p.ObservedAt.IsZero() || !p.ObservedAt.Before(now) ||
		p.ObservedAt.Before(now.Add(-window)) ||
		p.Score.Score < 0 || p.Score.Score > 100 {
		return 0, false, true
	}
	return p.Score.Score, p.Score.Score < 35, false
}
