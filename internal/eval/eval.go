// Package eval scores tunnel monitoring sensors against thresholds.
package eval

import (
	"sort"

	"tunnel-mon/internal/parse"
)

// Severity levels.
const (
	LevelNormal  = "normal"
	LevelWarning = "warning"
	LevelAlarm   = "alarm"
)

// SensorResult summarizes one sensor's latest evaluation.
type SensorResult struct {
	SensorID    string
	Type        string
	LatestValue float64
	Level       string
	Rising      bool
	Alarm       bool
}

// Level classifies a value against its threshold band.
func Level(value float64, th parse.Threshold) string {
	switch {
	case value >= th.Alarm:
		return LevelAlarm
	case value >= th.Warn:
		return LevelWarning
	default:
		return LevelNormal
	}
}

// Evaluate scores every sensor using its latest reading and trend.
func Evaluate(readings []parse.Reading, thresholds map[string]parse.Threshold) []SensorResult {
	bySensor := map[string][]parse.Reading{}
	var order []string
	for _, r := range readings {
		if _, ok := bySensor[r.SensorID]; !ok {
			order = append(order, r.SensorID)
		}
		bySensor[r.SensorID] = append(bySensor[r.SensorID], r)
	}

	out := make([]SensorResult, 0, len(order))
	for _, sid := range order {
		rs := bySensor[sid]
		sorted := append([]parse.Reading(nil), rs...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].Time.Before(sorted[j].Time) })
		latest := sorted[len(sorted)-1]
		th, ok := thresholds[latest.Type]
		if !ok {
			out = append(out, SensorResult{SensorID: sid, Type: latest.Type, LatestValue: latest.Value, Level: LevelNormal})
			continue
		}
		level := Level(latest.Value, th)
		rising := false
		if len(sorted) >= 2 {
			slope := (sorted[len(sorted)-1].Value - sorted[0].Value) / float64(len(sorted)-1)
			if slope > 0 && (level == LevelWarning || level == LevelAlarm) {
				rising = true
			}
		}
		rising = applyRising(rising)
		out = append(out, SensorResult{
			SensorID:    sid,
			Type:        latest.Type,
			LatestValue: latest.Value,
			Level:       level,
			Rising:      rising,
			Alarm:       level == LevelAlarm,
		})
	}
	return out
}
