package fire

import (
	"math"
	"testing"
)

func TestHeatReleaseRate(t *testing.T) {
	got := HeatReleaseRate(300, 20)
	if got <= 0 {
		t.Error("expected positive heat release rate")
	}

	if HeatReleaseRate(20, 20) != 0 {
		t.Error("expected 0 for no temperature difference")
	}

	if HeatReleaseRate(10, 20) != 0 {
		t.Error("expected 0 for negative temperature difference")
	}
}

func TestEvacuationTime(t *testing.T) {
	got := EvacuationTime(500, 1.2, 200)
	walkTime := 500.0 / 1.2
	crowdDelay := (200.0 / 100) * 60
	want := walkTime + crowdDelay
	if math.Abs(got-want) > 0.001 {
		t.Errorf("EvacuationTime = %f, want %f", got, want)
	}

	if EvacuationTime(0, 1.2, 100) != 0 {
		t.Error("expected 0 for zero length")
	}
	if EvacuationTime(500, 0, 100) != 0 {
		t.Error("expected 0 for zero speed")
	}
}

func TestSmokeSpread(t *testing.T) {
	got := SmokeSpread(3.0, 60)
	want := 180.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("SmokeSpread = %f, want %f", got, want)
	}

	if SmokeSpread(0, 60) != 0 {
		t.Error("expected 0 for zero velocity")
	}
}

func TestResponsePlan(t *testing.T) {
	detectors := []Detector{
		{ID: "D1", Location: 100, Type: TypeHeat},
		{ID: "D2", Location: 200, Type: TypeSmoke},
		{ID: "D3", Location: 300, Type: TypeFlame},
	}

	plan := ResponsePlan(detectors, 190)
	if len(plan) < 3 {
		t.Errorf("expected at least 3 steps in response plan, got %d", len(plan))
	}
}

func TestCriticalVelocity(t *testing.T) {
	got := CriticalVelocity(5, 6, 10)
	if got <= 0 {
		t.Error("expected positive critical velocity")
	}

	if CriticalVelocity(0, 6, 10) != 0 {
		t.Error("expected 0 for zero heat release")
	}
}
