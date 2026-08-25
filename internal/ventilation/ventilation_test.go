package ventilation

import (
	"math"
	"testing"
)

func TestAirflowRate(t *testing.T) {
	got := AirflowRate(50.0, 3.0)
	want := 150.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("AirflowRate(50, 3) = %f, want %f", got, want)
	}

	if AirflowRate(-1, 3) != 0 {
		t.Error("expected 0 for negative cross section")
	}
	if AirflowRate(50, -1) != 0 {
		t.Error("expected 0 for negative velocity")
	}
}

func TestCOConcentration(t *testing.T) {
	got := COConcentration(0.001, 100, 500)
	want := 5000.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("COConcentration = %f, want %f", got, want)
	}

	if COConcentration(0.001, 0, 500) != 0 {
		t.Error("expected 0 for zero airflow")
	}
}

func TestRequiredVentilation(t *testing.T) {
	got := RequiredVentilation(25, 0.0001, 1000, 60)
	want := 4000.0
	if math.Abs(got-want) > 0.1 {
		t.Errorf("RequiredVentilation = %f, want %f", got, want)
	}
}

func TestFanPower(t *testing.T) {
	got := FanPower(500, 100, 0.8)
	want := 62.5
	if math.Abs(got-want) > 0.001 {
		t.Errorf("FanPower = %f, want %f", got, want)
	}

	if FanPower(500, 100, 0) != 0 {
		t.Error("expected 0 for zero efficiency")
	}
	if FanPower(500, 100, 1.5) != 0 {
		t.Error("expected 0 for efficiency > 1")
	}
}

func TestVelocityFromFlow(t *testing.T) {
	got := VelocityFromFlow(150, 50)
	want := 3.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("VelocityFromFlow = %f, want %f", got, want)
	}
}
