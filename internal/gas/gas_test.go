package gas

import (
	"math"
	"testing"
	"time"
)

func TestIsAboveLimit(t *testing.T) {
	tests := []struct {
		gas    string
		conc   float64
		expect bool
	}{
		{"CO", 20, false},
		{"CO", 30, true},
		{"NO2", 0.5, false},
		{"NO2", 2, true},
		{"CH4", 3000, false},
		{"CH4", 6000, true},
		{"UNKNOWN", 9999, false},
	}

	for _, tt := range tests {
		reading := GasReading{Gas: tt.gas, Concentration: tt.conc}
		got := IsAboveLimit(reading)
		if got != tt.expect {
			t.Errorf("IsAboveLimit(%s, %f) = %v, want %v", tt.gas, tt.conc, got, tt.expect)
		}
	}
}

func TestAlarmLevel(t *testing.T) {
	tests := []struct {
		gas    string
		conc   float64
		expect int
	}{
		{"CO", 10, 0},
		{"CO", 30, 1},
		{"CO", 60, 2},
		{"H2S", 3, 0},
		{"H2S", 7, 1},
		{"H2S", 12, 2},
	}

	for _, tt := range tests {
		reading := GasReading{Gas: tt.gas, Concentration: tt.conc}
		got := AlarmLevel(reading)
		if got != tt.expect {
			t.Errorf("AlarmLevel(%s, %f) = %d, want %d", tt.gas, tt.conc, got, tt.expect)
		}
	}
}

func TestTrendAnalysis(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	readings := []GasReading{
		{Gas: "CO", Concentration: 10, Timestamp: base},
		{Gas: "CO", Concentration: 12, Timestamp: base.Add(1 * time.Hour)},
		{Gas: "CO", Concentration: 14, Timestamp: base.Add(2 * time.Hour)},
		{Gas: "CO", Concentration: 16, Timestamp: base.Add(3 * time.Hour)},
	}

	slope, intercept := TrendAnalysis(readings)
	if math.Abs(slope-2.0) > 0.01 {
		t.Errorf("slope = %f, want 2.0", slope)
	}
	if math.Abs(intercept-10.0) > 0.01 {
		t.Errorf("intercept = %f, want 10.0", intercept)
	}
}

func TestTrendAnalysisInsufficientData(t *testing.T) {
	slope, _ := TrendAnalysis([]GasReading{{Gas: "CO", Concentration: 10}})
	if slope != 0 {
		t.Errorf("expected 0 slope for single reading, got %f", slope)
	}
}

func TestPeakConcentration(t *testing.T) {
	readings := []GasReading{
		{Concentration: 5},
		{Concentration: 15},
		{Concentration: 8},
	}
	got := PeakConcentration(readings)
	if got != 15 {
		t.Errorf("PeakConcentration = %f, want 15", got)
	}
}
