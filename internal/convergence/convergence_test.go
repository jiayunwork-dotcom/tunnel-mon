package convergence

import (
	"math"
	"testing"
	"time"
)

func TestRate(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	measurements := []Measurement{
		{Point: "A", Offset: 0, Timestamp: base},
		{Point: "A", Offset: 2, Timestamp: base.Add(24 * time.Hour)},
		{Point: "A", Offset: 4, Timestamp: base.Add(48 * time.Hour)},
		{Point: "A", Offset: 6, Timestamp: base.Add(72 * time.Hour)},
	}

	rate := Rate(measurements)
	if math.Abs(rate-2.0) > 0.01 {
		t.Errorf("expected rate ~2.0, got %f", rate)
	}
}

func TestRateInsufficientData(t *testing.T) {
	rate := Rate([]Measurement{{Point: "A", Offset: 1}})
	if rate != 0 {
		t.Errorf("expected 0 for insufficient data, got %f", rate)
	}
}

func TestPredict(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	measurements := []Measurement{
		{Point: "A", Offset: 0, Timestamp: base},
		{Point: "A", Offset: 1, Timestamp: base.Add(24 * time.Hour)},
		{Point: "A", Offset: 2, Timestamp: base.Add(48 * time.Hour)},
	}

	// rate=1mm/day, lastOffset=2, predict 5 days => 2 + 1*5 = 7
	predicted := Predict(measurements, 5)
	if math.Abs(predicted-7.0) > 0.01 {
		t.Errorf("expected predicted ~7.0, got %f", predicted)
	}
}

func TestIsStable(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	stable := []Measurement{
		{Point: "B", Offset: 10.0, Timestamp: base},
		{Point: "B", Offset: 10.01, Timestamp: base.Add(24 * time.Hour)},
		{Point: "B", Offset: 10.02, Timestamp: base.Add(48 * time.Hour)},
	}
	if !IsStable(stable, 0.1) {
		t.Error("expected stable for small rate")
	}

	unstable := []Measurement{
		{Point: "C", Offset: 0, Timestamp: base},
		{Point: "C", Offset: 5, Timestamp: base.Add(24 * time.Hour)},
		{Point: "C", Offset: 10, Timestamp: base.Add(48 * time.Hour)},
	}
	if IsStable(unstable, 0.1) {
		t.Error("expected unstable for large rate")
	}
}

func TestTotalDisplacement(t *testing.T) {
	measurements := []Measurement{
		{Point: "A", Offset: 1},
		{Point: "A", Offset: 5},
		{Point: "A", Offset: 3},
	}
	got := TotalDisplacement(measurements)
	if math.Abs(got-4.0) > 0.001 {
		t.Errorf("expected 4.0, got %f", got)
	}
}
