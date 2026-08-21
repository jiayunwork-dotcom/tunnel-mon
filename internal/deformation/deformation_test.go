package deformation

import (
	"math"
	"testing"
)

func TestMaxDeformation(t *testing.T) {
	profile := Profile{
		Section: "K0+100",
		Measurements: []Point{
			{Name: "top", Offset: -5.2},
			{Name: "left", Offset: 3.1},
			{Name: "right", Offset: -8.0},
			{Name: "bottom", Offset: 2.0},
		},
	}
	got := MaxDeformation(profile)
	want := 8.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("MaxDeformation = %f, want %f", got, want)
	}

	empty := Profile{Section: "empty"}
	if MaxDeformation(empty) != 0 {
		t.Error("expected 0 for empty profile")
	}
}

func TestDeformationRate(t *testing.T) {
	before := Profile{
		Section:      "K0+100",
		Measurements: []Point{{Name: "top", Offset: 5.0}},
	}
	after := Profile{
		Section:      "K0+100",
		Measurements: []Point{{Name: "top", Offset: 8.0}},
	}

	rate := DeformationRate(before, after, 3.0)
	want := 1.0 // (8-5)/3
	if math.Abs(rate-want) > 0.001 {
		t.Errorf("DeformationRate = %f, want %f", rate, want)
	}

	if DeformationRate(before, after, 0) != 0 {
		t.Error("expected 0 for zero days")
	}
}

func TestSafetyFactor(t *testing.T) {
	got := SafetyFactor(10, 30)
	want := 3.0
	if math.Abs(got-want) > 0.001 {
		t.Errorf("SafetyFactor = %f, want %f", got, want)
	}

	if !math.IsInf(SafetyFactor(0, 30), 1) {
		t.Error("expected +Inf for zero deformation")
	}
}

func TestIsWithinLimit(t *testing.T) {
	profile := Profile{
		Section:      "K0+200",
		Measurements: []Point{{Name: "A", Offset: 5.0}},
	}
	if !IsWithinLimit(profile, 10.0) {
		t.Error("expected within limit")
	}
	if IsWithinLimit(profile, 3.0) {
		t.Error("expected exceeding limit")
	}
}

func TestUniformity(t *testing.T) {
	uniform := Profile{
		Section: "K0+300",
		Measurements: []Point{
			{Name: "A", Offset: 5.0},
			{Name: "B", Offset: 5.0},
			{Name: "C", Offset: 5.0},
		},
	}
	got := Uniformity(uniform)
	if math.Abs(got-1.0) > 0.001 {
		t.Errorf("expected uniformity 1.0 for uniform profile, got %f", got)
	}
}
