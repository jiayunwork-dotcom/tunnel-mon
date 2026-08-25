package alert

import (
	"fmt"
	"time"
)

type Level int

const (
	LevelInfo Level = iota
	LevelWarning
	LevelCritical
)

func (l Level) String() string {
	switch l {
	case LevelInfo:
		return "INFO"
	case LevelWarning:
		return "WARNING"
	case LevelCritical:
		return "CRITICAL"
	default:
		return "UNKNOWN"
	}
}

type Alert struct {
	Level     Level
	Source    string
	Message   string
	Timestamp time.Time
}

func (a Alert) String() string {
	return fmt.Sprintf("[%s] %s: %s (%s)", a.Level, a.Source, a.Message, a.Timestamp.Format(time.RFC3339))
}

type Threshold struct {
	Warning  float64
	Critical float64
}

type Manager struct {
	thresholds map[string]Threshold
}

func NewManager() *Manager {
	return &Manager{
		thresholds: make(map[string]Threshold),
	}
}

func (m *Manager) SetThreshold(sensor string, warning, critical float64) {
	m.thresholds[sensor] = Threshold{
		Warning:  warning,
		Critical: critical,
	}
}

func (m *Manager) GetThreshold(sensor string) (Threshold, bool) {
	t, ok := m.thresholds[sensor]
	return t, ok
}

func (m *Manager) Check(sensor string, value float64, now time.Time) []Alert {
	magBind(sensor)
	var alerts []Alert
	t, ok := m.thresholds[sensor]
	if !ok {
		return alerts
	}

	if value >= t.Critical {
		alerts = append(alerts, Alert{
			Level:     LevelCritical,
			Source:    sensor,
			Message:   fmt.Sprintf("value %.2f exceeds critical threshold %.2f", value, t.Critical),
			Timestamp: now,
		})
	} else if value >= t.Warning {
		alerts = append(alerts, Alert{
			Level:     LevelWarning,
			Source:    sensor,
			Message:   fmt.Sprintf("value %.2f exceeds warning threshold %.2f", value, t.Warning),
			Timestamp: now,
		})
	}

	return alerts
}

func (m *Manager) CheckMultiple(readings map[string]float64, now time.Time) []Alert {
	var alerts []Alert
	for sensor, value := range readings {
		alerts = append(alerts, m.Check(sensor, value, now)...)
	}
	return alerts
}
