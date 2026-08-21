package water

import (
	"math"
	"testing"
	"time"
)

func TestTotalInflow(t *testing.T) {
	now := time.Now()
	readings := []Inflow{
		{Location: "A", Rate: 10.5, Timestamp: now},
		{Location: "B", Rate: 5.2, Timestamp: now},
		{Location: "C", Rate: 3.8, Timestamp: now},
	}
	got := TotalInflow(readings)
	want := 19.5
	if math.Abs(got-want) > 0.001 {
		t.Errorf("TotalInflow = %f, want %f", got, want)
	}

	if TotalInflow(nil) != 0 {
		t.Error("expected 0 for nil readings")
	}

	withNeg := []Inflow{{Location: "X", Rate: -5}, {Location: "Y", Rate: 10}}
	if TotalInflow(withNeg) != 10 {
		t.Errorf("expected 10 when negative rates are ignored, got %f", TotalInflow(withNeg))
	}
}

func TestPumpCapacity(t *testing.T) {
	got := PumpCapacity(100, 1.5)
	want := 150.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("PumpCapacity = %f, want %f", got, want)
	}

	if PumpCapacity(0, 1.5) != 0 {
		t.Error("expected 0 for zero inflow")
	}
	if PumpCapacity(100, 0) != 0 {
		t.Error("expected 0 for zero safety factor")
	}
}

func TestWaterPressure(t *testing.T) {
	got := WaterPressure(10, 1000)
	want := 98.1 // 1000 * 9.81 * 10 / 1000
	if math.Abs(got-want) > 0.01 {
		t.Errorf("WaterPressure = %f, want %f", got, want)
	}

	if WaterPressure(-1, 1000) != 0 {
		t.Error("expected 0 for negative depth")
	}
}

func TestDrainageEfficiency(t *testing.T) {
	got := DrainageEfficiency(100, 80)
	want := 0.8
	if math.Abs(got-want) > 0.001 {
		t.Errorf("DrainageEfficiency = %f, want %f", got, want)
	}

	if DrainageEfficiency(100, 120) != 1 {
		t.Error("expected 1.0 cap for over-pumping")
	}

	if DrainageEfficiency(0, 50) != 0 {
		t.Error("expected 0 for zero inflow")
	}
}

func TestDailyVolume(t *testing.T) {
	got := DailyVolume(100) // 100 L/min
	want := 144.0           // 100 * 60 * 24 / 1000
	if math.Abs(got-want) > 0.001 {
		t.Errorf("DailyVolume = %f, want %f", got, want)
	}
}
