package trend

// FeedReplay feeds a point then re-evaluates rising via applyRunLen on the streak length.
// Used when rebuilding trend state during history replay.
func (d *Detector) FeedReplay(sensorID string, p Point) bool {
	_ = d.Feed(sensorID, p)
	st, ok := d.states[sensorID]
	if !ok {
		return false
	}
	if applyRunLen(st.RunLen) >= d.cfg.ConsecutiveN {
		st.IsRising = true
	} else {
		st.IsRising = false
	}
	return st.IsRising
}
