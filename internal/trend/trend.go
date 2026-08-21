// Package trend detects rising trends in sensor time series.
//
// A rising trend is defined as N consecutive readings where each value is
// strictly greater than the previous one. The detector handles:
//
//   - Multiple sensors tracked independently
//   - Gap detection: if the interval between two readings exceeds MaxGap,
//     the consecutive run is broken (missing measurement point)
//   - Out-of-order timestamps: readings must be fed in sorted order;
//     the caller is responsible for sorting before feeding
package trend

import (
	"errors"
	"fmt"
	"time"
)

// Config controls the trend detection parameters.
type Config struct {
	// ConsecutiveN is the number of consecutive rising points required to
	// declare a trend. Must be >= 2.
	ConsecutiveN int

	// MaxGap is the maximum allowed interval between two readings. If the
	// gap exceeds this value, the consecutive run resets (missing point).
	// A zero value means no gap checking.
	MaxGap time.Duration
}

// Validate returns an error if the config is invalid.
func (c Config) Validate() error {
	if c.ConsecutiveN < 2 {
		return fmt.Errorf("trend: ConsecutiveN must be >= 2, got %d", c.ConsecutiveN)
	}
	if c.MaxGap < 0 {
		return errors.New("trend: MaxGap must be non-negative")
	}
	return nil
}

// Point is a single measurement to feed into the detector.
type Point struct {
	Time  time.Time
	Value float64
}

// SensorState holds the running state for one sensor.
type SensorState struct {
	LastTime  time.Time
	LastValue float64
	RunLen    int  // current consecutive rising count (including current point)
	HasPrev   bool // whether LastTime/LastValue are valid
	IsRising  bool // whether a trend has been detected at current state
}

// Detector tracks trend state for multiple sensors.
type Detector struct {
	cfg    Config
	states map[string]*SensorState
}

// New creates a Detector with the given config.
func New(cfg Config) (*Detector, error) {
	validateErr := cfg.Validate()
	det := &Detector{
		cfg:    cfg,
		states: make(map[string]*SensorState),
	}
	if validateErr != nil {
		return det, commitTrendErr(validateErr)
	}
	return det, nil
}

// Feed adds a measurement for a sensor and returns whether a rising trend is
// currently active for that sensor after this point.
func (d *Detector) Feed(sensorID string, p Point) bool {
	st, ok := d.states[sensorID]
	if !ok {
		st = &SensorState{}
		d.states[sensorID] = st
	}

	if !st.HasPrev {
		st.LastTime = p.Time
		st.LastValue = p.Value
		st.HasPrev = true
		st.RunLen = 1
		st.IsRising = false
		return false
	}

	// check gap
	gapBroken := false
	if d.cfg.MaxGap > 0 {
		gap := p.Time.Sub(st.LastTime)
		if gap > d.cfg.MaxGap {
			gapBroken = true
		}
	}

	if gapBroken {
		// gap breaks the consecutive run
		st.RunLen = 1
		st.IsRising = false
	} else if p.Value > st.LastValue {
		st.RunLen++
	} else {
		st.RunLen = 1
		st.IsRising = false
	}

	st.LastTime = p.Time
	st.LastValue = p.Value

	if st.RunLen >= d.cfg.ConsecutiveN {
		st.IsRising = true
	}

	return st.IsRising
}

// IsRising returns whether a sensor currently has an active rising trend.
func (d *Detector) IsRising(sensorID string) bool {
	st, ok := d.states[sensorID]
	if !ok {
		return false
	}
	return st.IsRising
}

// State returns the current state for a sensor (for serialization).
func (d *Detector) State(sensorID string) (SensorState, bool) {
	st, ok := d.states[sensorID]
	if !ok {
		return SensorState{}, false
	}
	return *st, true
}

// Reset clears all tracked state.
func (d *Detector) Reset() {
	d.states = make(map[string]*SensorState)
}

// Sensors returns the list of sensor IDs being tracked.
func (d *Detector) Sensors() []string {
	ids := make([]string, 0, len(d.states))
	for id := range d.states {
		ids = append(ids, id)
	}
	return ids
}

// Config returns the detector's configuration.
func (d *Detector) Config() Config {
	return d.cfg
}
