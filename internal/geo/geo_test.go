package geo

import (
	"math"
	"testing"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name          string
		rqd           float64
		jointSpacing  float64
		condition     float64
		expectedClass RockClass
	}{
		{"excellent rock", 95, 3.0, 0.95, ClassI},
		{"good rock", 80, 2.0, 0.8, ClassII},
		{"fair rock", 55, 1.0, 0.6, ClassIII},
		{"poor rock", 25, 0.2, 0.3, ClassIV},
		{"very poor rock", 5, 0.05, 0.1, ClassV},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Classify(tt.rqd, tt.jointSpacing, tt.condition)
			if got != tt.expectedClass {
				t.Errorf("Classify(%v, %v, %v) = %v, want %v",
					tt.rqd, tt.jointSpacing, tt.condition, got, tt.expectedClass)
			}
		})
	}
}

func TestSupportPressure(t *testing.T) {
	p := SupportPressure(ClassI, 100, 25)
	if p != 0 {
		t.Errorf("expected 0 for ClassI, got %f", p)
	}

	p = SupportPressure(ClassIV, 100, 25)
	want := 0.4 * 25 * 100.0
	if math.Abs(p-want) > 0.001 {
		t.Errorf("SupportPressure(ClassIV, 100, 25) = %f, want %f", p, want)
	}

	if SupportPressure(ClassIII, -10, 25) != 0 {
		t.Error("expected 0 for negative depth")
	}
}

func TestStandUpTime(t *testing.T) {
	st := StandUpTime(ClassI, 10)
	if st <= 0 {
		t.Error("expected positive stand-up time for ClassI")
	}

	stV := StandUpTime(ClassV, 10)
	if stV >= st {
		t.Error("expected ClassV stand-up time < ClassI")
	}

	if StandUpTime(ClassIII, 0) != 0 {
		t.Error("expected 0 for zero span")
	}
}

func TestRockClassString(t *testing.T) {
	if ClassI.String() == "" {
		t.Error("expected non-empty string for ClassI")
	}
	if ClassV.String() == "" {
		t.Error("expected non-empty string for ClassV")
	}
}
