package engine

type LifecycleThresholds struct {
	Breaking int `json:"breaking"`
	Peaking int `json:"peaking"`
	Rising int `json:"rising"`
	Resurface int `json:"resurface"`
}

func DefaultLifecycleThresholds() LifecycleThresholds {
	return LifecycleThresholds{Breaking:85, Peaking:75, Rising:60, Resurface:55}
}

// Invalid or insufficient calibration evidence cannot change thresholds.
func CalibratedThresholds(observations, scoreP75, scoreP90 int) LifecycleThresholds {
	t := DefaultLifecycleThresholds()
	if observations < 50 || scoreP75 < 0 || scoreP90 > 100 || scoreP75 > scoreP90 {
		return t
	}
	t.Breaking = max(t.Breaking, scoreP90)
	t.Peaking = max(t.Peaking, min(scoreP75, t.Breaking-5))
	t.Rising = max(t.Rising, min(scoreP75, t.Peaking))
	return t
}

func LifecycleWithThresholds(input LifecycleInput, t LifecycleThresholds) string {
	// A missing prior score is not an observed zero. Breaking may be
	// supported by current evidence; other temporal labels need history.
	if input.HistoryUnknown {
		if input.Score >= t.Breaking && input.Velocity >= .75 && input.SourceBreadth >= .6 {
			return "BREAKING"
		}
		return "EMERGING"
	}
	delta := input.Score-input.PreviousScore
	if input.PreviouslyCold && input.Score>=t.Resurface && input.Velocity>=.65 {return "RESURFACING"}
	if input.Score>=t.Breaking && input.Velocity>=.75 && input.SourceBreadth>=.6 {return "BREAKING"}
	if input.Score>=t.Peaking && delta>=-3 && delta<=3 && input.Velocity<.55 {return "PEAKING"}
	if delta<=-10 || (input.Score<t.Rising && input.Velocity<.35) {return "COOLING"}
	if input.Score>=t.Rising && (delta>=5 || input.Velocity>=.6) {return "RISING"}
	return "EMERGING"
}
