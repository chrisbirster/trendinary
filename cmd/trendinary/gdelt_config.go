package main

import "os"

// GDELT remains opt-in while its production failure is investigated.
// The emergency disable switch always takes precedence.
func gdeltEnabled() bool {
	return os.Getenv("TRENDINARY_GDELT_ENABLED") == "1" &&
		os.Getenv("TRENDINARY_GDELT_DISABLED") != "1"
}
