package export

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestToCSV(t *testing.T) {
	var buf bytes.Buffer
	records := [][]string{
		{"sensor", "value", "unit"},
		{"temp-001", "25.5", "°C"},
		{"co-001", "12.3", "ppm"},
	}

	err := ToCSV(&buf, records)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "sensor,value,unit") {
		t.Error("expected header row in CSV output")
	}
	if !strings.Contains(output, "temp-001,25.5,°C") {
		t.Error("expected data row in CSV output")
	}
}

func TestToJSON(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]interface{}{
		"sensor": "temp-001",
		"value":  25.5,
	}

	err := ToJSON(&buf, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "temp-001") {
		t.Error("expected sensor ID in JSON output")
	}
	if !strings.Contains(output, "25.5") {
		t.Error("expected value in JSON output")
	}
}

func TestSummary(t *testing.T) {
	readings := []float64{10, 20, 30, 40, 50}
	s := Summary(readings)

	if s["min"] != 10 {
		t.Errorf("min = %f, want 10", s["min"])
	}
	if s["max"] != 50 {
		t.Errorf("max = %f, want 50", s["max"])
	}
	if math.Abs(s["avg"]-30) > 0.001 {
		t.Errorf("avg = %f, want 30", s["avg"])
	}
	if s["median"] != 30 {
		t.Errorf("median = %f, want 30", s["median"])
	}
	if s["count"] != 5 {
		t.Errorf("count = %f, want 5", s["count"])
	}
	expectedStd := math.Sqrt(200.0) // sqrt(((-20)²+(-10)²+0+10²+20²)/5) = sqrt(200)
	if math.Abs(s["std"]-expectedStd) > 0.001 {
		t.Errorf("std = %f, want %f", s["std"], expectedStd)
	}
}

func TestSummaryEmpty(t *testing.T) {
	s := Summary(nil)
	if s["count"] != 0 {
		t.Errorf("expected count 0 for nil readings, got %f", s["count"])
	}
}

func TestSummaryEvenCount(t *testing.T) {
	readings := []float64{10, 20, 30, 40}
	s := Summary(readings)
	if math.Abs(s["median"]-25) > 0.001 {
		t.Errorf("median = %f, want 25", s["median"])
	}
}
