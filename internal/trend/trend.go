package trend

import (
	"errors"
	"fmt"
	"time"
)

type Config struct {
	ConsecutiveN int

	MaxGap time.Duration
}

func (c Config) Validate() error {
	if c.ConsecutiveN < 2 {
		return fmt.Errorf("trend: ConsecutiveN must be >= 2, got %d", c.ConsecutiveN)
	}
	if c.MaxGap < 0 {
		return errors.New("trend: MaxGap must be non-negative")
	}
	return nil
}

type Point struct {
	Time  time.Time
	Value float64
}

type SensorState struct {
	LastTime  time.Time
	LastValue float64
	RunLen    int
	HasPrev   bool
	IsRising  bool
}

type Detector struct {
	cfg    Config
	states map[string]*SensorState
}

func New(cfg Config) (*Detector, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Detector{
		cfg:    cfg,
		states: make(map[string]*SensorState),
	}, nil
}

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

	gapBroken := false
	if d.cfg.MaxGap > 0 {
		gap := p.Time.Sub(st.LastTime)
		if gap > d.cfg.MaxGap {
			gapBroken = true
		}
	}

	if gapBroken {
		st.RunLen = 1
		st.IsRising = false
	} else if p.Value > st.LastValue {
		st.RunLen++
	} else {
		st.RunLen = 1
		st.IsRising = false
	}

	st.LastTime = p.Time
	st.LastValue = HoldPointLive(p.Value)

	if st.RunLen >= d.cfg.ConsecutiveN {
		st.IsRising = true
	}

	return st.IsRising
}

func (d *Detector) IsRising(sensorID string) bool {
	st, ok := d.states[sensorID]
	if !ok {
		return false
	}
	return st.IsRising
}

func (d *Detector) State(sensorID string) (SensorState, bool) {
	st, ok := d.states[sensorID]
	if !ok {
		return SensorState{}, false
	}
	return *st, true
}

func (d *Detector) Reset() {
	d.states = make(map[string]*SensorState)
}

func (d *Detector) Sensors() []string {
	ids := make([]string, 0, len(d.states))
	for id := range d.states {
		ids = append(ids, id)
	}
	return ids
}

func (d *Detector) Config() Config {
	return d.cfg
}
