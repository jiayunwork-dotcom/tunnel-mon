package lighting

import (
	"math"
	"testing"
)

func TestRequiredLuminance(t *testing.T) {
	got := RequiredLuminance(100, 4000, 0.05)
	// 4000 * 0.05 * (100/100) = 200
	want := 200.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("RequiredLuminance = %f, want %f", got, want)
	}

	if RequiredLuminance(0, 4000, 0.05) != 0 {
		t.Error("expected 0 for zero speed")
	}
}

func TestEnergyConsumption(t *testing.T) {
	got := EnergyConsumption(100, 1000, 10, 24)
	// 1000*10 * 100*0.02 * 24 / 1000 = 480
	want := 480.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("EnergyConsumption = %f, want %f", got, want)
	}

	if EnergyConsumption(0, 1000, 10, 24) != 0 {
		t.Error("expected 0 for zero luminance")
	}
}

func TestDimmingLevel(t *testing.T) {
	got := DimmingLevel(0, 0.3)
	if math.Abs(got-0.3) > 0.001 {
		t.Errorf("DimmingLevel(0, 0.3) = %f, want 0.3", got)
	}

	got = DimmingLevel(600, 0.3)
	if math.Abs(got-1.0) > 0.001 {
		t.Errorf("DimmingLevel(600, 0.3) = %f, want 1.0", got)
	}

	got = DimmingLevel(250, 0.3)
	want := 0.3 + (1-0.3)*0.5
	if math.Abs(got-want) > 0.001 {
		t.Errorf("DimmingLevel(250, 0.3) = %f, want %f", got, want)
	}
}

func TestMaintenanceFactor(t *testing.T) {
	got := MaintenanceFactor(0, 0)
	if math.Abs(got-1.0) > 0.001 {
		t.Errorf("MaintenanceFactor(0, 0) = %f, want 1.0", got)
	}

	got = MaintenanceFactor(5, 0.5)
	ageFactor := 1 - 5*0.03 // 0.85
	pollFactor := 1 - 0.5*0.4 // 0.8
	want := ageFactor * pollFactor
	if math.Abs(got-want) > 0.001 {
		t.Errorf("MaintenanceFactor(5, 0.5) = %f, want %f", got, want)
	}
}

func TestLampCount(t *testing.T) {
	got := LampCount(1000, 5, 2)
	want := 400
	if got != want {
		t.Errorf("LampCount = %d, want %d", got, want)
	}

	if LampCount(0, 5, 2) != 0 {
		t.Error("expected 0 for zero length")
	}
}
