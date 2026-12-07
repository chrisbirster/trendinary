package scanner

import (
	"fmt"
	"math"
)

// A ratio describes a retained observation relative to a measured baseline,
// not platform-wide growth. Never substitute 1 for zero or missing history.
func baselineComparison(current, average, velocity float64) (string, bool) {
	if current < 0 || average <= 0 || velocity < 0 || velocity > 1 ||
		math.IsNaN(current) || math.IsNaN(average) || math.IsNaN(velocity) ||
		math.IsInf(current, 0) || math.IsInf(average, 0) || math.IsInf(velocity, 0) {
		return "", false
	}
	ratio := current / average
	if math.IsInf(ratio, 0) || math.IsNaN(ratio) {
		return "", false
	}
	return fmt.Sprintf("Retained attention is %.1fx its recent baseline (velocity %.0f/100).", ratio, velocity*100), true
}
