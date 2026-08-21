package report

import (
	"strings"
	"testing"

	"tunnel-mon/internal/eval"
)

func TestFormatText(t *testing.T) {
	rs := []eval.SensorResult{{SensorID: "S1", Type: "settlement", LatestValue: 12, Level: eval.LevelAlarm, Rising: true, Alarm: true}}
	out, err := Format(rs, "text")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "S1") || !strings.Contains(out, "ALARM") {
		t.Fatalf("bad output: %q", out)
	}
}

func TestFormatJSON(t *testing.T) {
	rs := []eval.SensorResult{{SensorID: "S1", Type: "settlement", Level: eval.LevelNormal}}
	out, err := Format(rs, "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "\"SensorID\": \"S1\"") {
		t.Fatalf("bad output: %q", out)
	}
}

func TestFormatUnsupported(t *testing.T) {
	if _, err := Format(nil, "yaml"); err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

func TestFormatTextMultiple(t *testing.T) {
	rs := []eval.SensorResult{
		{SensorID: "S1", Type: "displacement", LatestValue: 7, Level: eval.LevelWarning, Rising: true, Alarm: false},
		{SensorID: "S2", Type: "temperature", LatestValue: 50, Level: eval.LevelAlarm, Rising: false, Alarm: true},
	}
	out, err := Format(rs, "text")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	if !strings.Contains(lines[0], "rising") {
		t.Error("first line should contain 'rising'")
	}
	if !strings.Contains(lines[1], "ALARM") {
		t.Error("second line should contain 'ALARM'")
	}
}

func TestFormatJSONRoundTrip(t *testing.T) {
	rs := []eval.SensorResult{
		{SensorID: "X", Type: "t", LatestValue: 3.14, Level: eval.LevelNormal},
	}
	out, err := Format(rs, "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "3.14") {
		t.Errorf("JSON should contain value 3.14: %q", out)
	}
	if !strings.Contains(out, "\"Level\": \"normal\"") {
		t.Errorf("JSON should contain level: %q", out)
	}
}

func TestFormatEmptyResults(t *testing.T) {
	out, err := Format(nil, "text")
	if err != nil {
		t.Fatal(err)
	}
	if out != "" {
		t.Errorf("empty results should produce empty text, got %q", out)
	}

	out, err = Format(nil, "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "null") && !strings.Contains(out, "[]") {
		t.Errorf("empty JSON results: %q", out)
	}
}
