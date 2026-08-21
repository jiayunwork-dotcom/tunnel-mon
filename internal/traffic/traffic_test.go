package traffic

import (
	"math"
	"testing"
	"time"
)

func TestTrafficDensity(t *testing.T) {
	vehicles := make([]Vehicle, 50)
	for i := range vehicles {
		vehicles[i] = Vehicle{Speed: 80, Lane: 1}
	}
	got := TrafficDensity(vehicles, 2.0)
	want := 25.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("TrafficDensity = %f, want %f", got, want)
	}

	if TrafficDensity(vehicles, 0) != 0 {
		t.Error("expected 0 for zero length")
	}
}

func TestAverageSpeed(t *testing.T) {
	vehicles := []Vehicle{
		{Speed: 60},
		{Speed: 80},
		{Speed: 100},
	}
	got := AverageSpeed(vehicles)
	want := 80.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("AverageSpeed = %f, want %f", got, want)
	}

	if AverageSpeed(nil) != 0 {
		t.Error("expected 0 for empty list")
	}
}

func TestCongestion(t *testing.T) {
	got := Congestion(50, 100)
	if math.Abs(got-0.5) > 0.001 {
		t.Errorf("Congestion = %f, want 0.5", got)
	}

	if Congestion(150, 100) != 1 {
		t.Error("expected 1 for over capacity")
	}

	if Congestion(50, 0) != 0 {
		t.Error("expected 0 for zero capacity")
	}
}

func TestHourlyVolume(t *testing.T) {
	base := time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC)
	vehicles := []Vehicle{
		{Timestamp: base},
		{Timestamp: base.Add(10 * time.Minute)},
		{Timestamp: base.Add(30 * time.Minute)},
		{Timestamp: base.Add(90 * time.Minute)},
	}

	got := HourlyVolume(vehicles, 8)
	if got != 3 {
		t.Errorf("HourlyVolume(8) = %d, want 3", got)
	}

	got = HourlyVolume(vehicles, 9)
	if got != 1 {
		t.Errorf("HourlyVolume(9) = %d, want 1", got)
	}
}

func TestCountByType(t *testing.T) {
	vehicles := []Vehicle{
		{Type: TypeCar},
		{Type: TypeCar},
		{Type: TypeTruck},
		{Type: TypeBus},
	}
	if CountByType(vehicles, TypeCar) != 2 {
		t.Error("expected 2 cars")
	}
	if CountByType(vehicles, TypeTruck) != 1 {
		t.Error("expected 1 truck")
	}
}

func TestFlowRate(t *testing.T) {
	got := FlowRate(30, 15)
	want := 120.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("FlowRate = %f, want %f", got, want)
	}
}
