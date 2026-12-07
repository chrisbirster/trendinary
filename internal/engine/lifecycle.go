package engine

type LifecycleInput struct {
	Score          int     `json:"score"`
	PreviousScore  int     `json:"previous_score"`
	Velocity       float64 `json:"velocity"`
	SourceBreadth  float64 `json:"source_breadth"`
	PreviouslyCold bool    `json:"previously_cold"`
	// HistoryUnknown is opt-in for callers without a valid prior observation.
	HistoryUnknown bool `json:"history_unknown,omitempty"`
}

// Lifecycle converts score movement into product language. The thresholds are
// intentionally explicit and versionable; they are a starting point that can
// later be calibrated against historical outcomes.
func Lifecycle(input LifecycleInput) string {
	return LifecycleWithThresholds(input, DefaultLifecycleThresholds())
}
