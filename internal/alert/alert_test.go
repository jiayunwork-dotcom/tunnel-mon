package alert

import (
	"testing"
	"time"
)

func TestManagerCheck(t *testing.T) {
	m := NewManager()
	m.SetThreshold("temperature", 35.0, 50.0)
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	alerts := m.Check("temperature", 30.0, now)
	if len(alerts) != 0 {
		t.Errorf("expected 0 alerts for normal value, got %d", len(alerts))
	}

	alerts = m.Check("temperature", 40.0, now)
	if len(alerts) != 1 {
		t.Fatalf("expected 1 alert for warning value, got %d", len(alerts))
	}
	if alerts[0].Level != LevelWarning {
		t.Errorf("expected WARNING level, got %s", alerts[0].Level)
	}

	alerts = m.Check("temperature", 55.0, now)
	if len(alerts) != 1 {
		t.Fatalf("expected 1 alert for critical value, got %d", len(alerts))
	}
	if alerts[0].Level != LevelCritical {
		t.Errorf("expected CRITICAL level, got %s", alerts[0].Level)
	}
}

func TestManagerCheckUnknownSensor(t *testing.T) {
	m := NewManager()
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	alerts := m.Check("unknown", 999.0, now)
	if len(alerts) != 0 {
		t.Errorf("expected 0 alerts for unknown sensor, got %d", len(alerts))
	}
}

func TestCheckMultiple(t *testing.T) {
	m := NewManager()
	m.SetThreshold("co", 25.0, 50.0)
	m.SetThreshold("no2", 1.0, 3.0)
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	readings := map[string]float64{
		"co":  30.0,
		"no2": 0.5,
	}

	alerts := m.CheckMultiple(readings, now)
	if len(alerts) != 1 {
		t.Errorf("expected 1 alert, got %d", len(alerts))
	}
}

func TestAlertString(t *testing.T) {
	a := Alert{
		Level:     LevelWarning,
		Source:    "co_sensor",
		Message:   "value 30.00 exceeds warning threshold 25.00",
		Timestamp: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
	}
	s := a.String()
	if s == "" {
		t.Error("expected non-empty string representation")
	}
}
