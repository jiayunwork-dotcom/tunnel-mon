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
	// emission=0.001 m³/s, airflow=100 m³/s, length=500m
	got := COConcentration(0.001, 100, 500)
	want := 5000.0 // (0.001 * 500 / 100) * 1e6 = 5000 ppm
	if math.Abs(got-want) > 0.001 {
		t.Errorf("COConcentration = %f, want %f", got, want)
	}

	if COConcentration(0.001, 0, 500) != 0 {
		t.Error("expected 0 for zero airflow")
	}
}

func TestRequiredVentilation(t *testing.T) {
	// coLimit=25ppm, emission=0.0001, length=1000m, crossSection=60m²
	got := RequiredVentilation(25, 0.0001, 1000, 60)
	// required = 0.0001 * 1000 / (25 * 1e-6) = 4000
	// minFlow = 60 * 1.5 = 90
	// max(4000, 90) = 4000
	want := 4000.0
	if math.Abs(got-want) > 0.1 {
		t.Errorf("RequiredVentilation = %f, want %f", got, want)
	}
}

func TestFanPower(t *testing.T) {
	got := FanPower(500, 100, 0.8)
	want := 62.5 // 500*100/0.8/1000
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
