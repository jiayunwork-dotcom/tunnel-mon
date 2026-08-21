package eval

import (
	"testing"
	"time"

	"tunnel-mon/internal/parse"
)

func mustTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestLevel(t *testing.T) {
	th := parse.Threshold{Type: "settlement", Warn: 5, Alarm: 10}
	if Level(3, th) != LevelNormal {
		t.Fatal("3 should be normal")
	}
	if Level(7, th) != LevelWarning {
		t.Fatal("7 should be warning")
	}
	if Level(10, th) != LevelAlarm {
		t.Fatal("10 should be alarm")
	}
	if Level(12, th) != LevelAlarm {
		t.Fatal("12 should be alarm")
	}
}

func TestEvaluateAlarm(t *testing.T) {
	thresholds := map[string]parse.Threshold{"settlement": {Type: "settlement", Warn: 5, Alarm: 10}}
	readings := []parse.Reading{
		{SensorID: "S1", Type: "settlement", Time: mustTime("2024-01-01T08:00:00Z"), Value: 11},
		{SensorID: "S1", Type: "settlement", Time: mustTime("2024-01-01T12:00:00Z"), Value: 12},
	}
	rs := Evaluate(readings, thresholds)
	if len(rs) != 1 {
		t.Fatalf("expected 1 result, got %d", len(rs))
	}
	if !rs[0].Alarm || rs[0].Level != LevelAlarm {
		t.Fatalf("expected alarm, got %+v", rs[0])
	}
}

func TestEvaluateRising(t *testing.T) {
	thresholds := map[string]parse.Threshold{"settlement": {Type: "settlement", Warn: 5, Alarm: 10}}
	readings := []parse.Reading{
		{SensorID: "S1", Type: "settlement", Time: mustTime("2024-01-01T08:00:00Z"), Value: 3},
		{SensorID: "S1", Type: "settlement", Time: mustTime("2024-01-01T10:00:00Z"), Value: 6},
		{SensorID: "S1", Type: "settlement", Time: mustTime("2024-01-01T12:00:00Z"), Value: 8},
	}
	rs := Evaluate(readings, thresholds)
	if !rs[0].Rising {
		t.Fatal("expected rising=true for increasing warning sensor")
	}
	if rs[0].Alarm {
		t.Fatal("expected no alarm")
	}
	if rs[0].Level != LevelWarning {
		t.Fatalf("expected warning level, got %s", rs[0].Level)
	}
}

func TestEvaluateNormal(t *testing.T) {
	thresholds := map[string]parse.Threshold{"settlement": {Type: "settlement", Warn: 5, Alarm: 10}}
	readings := []parse.Reading{
		{SensorID: "S1", Type: "settlement", Time: mustTime("2024-01-01T08:00:00Z"), Value: 1},
		{SensorID: "S1", Type: "settlement", Time: mustTime("2024-01-01T12:00:00Z"), Value: 2},
	}
	rs := Evaluate(readings, thresholds)
	if rs[0].Level != LevelNormal || rs[0].Rising || rs[0].Alarm {
		t.Fatalf("expected normal/non-rising/non-alarm, got %+v", rs[0])
	}
}

func TestEvaluateMultipleSensors(t *testing.T) {
	thresholds := map[string]parse.Threshold{
		"settlement":  {Type: "settlement", Warn: 5, Alarm: 10},
		"temperature": {Type: "temperature", Warn: 35, Alarm: 45},
	}
	readings := []parse.Reading{
		{SensorID: "S1", Type: "settlement", Time: mustTime("2024-01-01T08:00:00Z"), Value: 7},
		{SensorID: "S2", Type: "temperature", Time: mustTime("2024-01-01T08:00:00Z"), Value: 50},
		{SensorID: "S1", Type: "settlement", Time: mustTime("2024-01-01T09:00:00Z"), Value: 8},
	}
	rs := Evaluate(readings, thresholds)
	if len(rs) != 2 {
		t.Fatalf("expected 2 results, got %d", len(rs))
	}
	// S1: warning, rising
	if rs[0].SensorID != "S1" || rs[0].Level != LevelWarning {
		t.Errorf("S1: level = %q, want warning", rs[0].Level)
	}
	// S2: alarm
	if rs[1].SensorID != "S2" || rs[1].Level != LevelAlarm {
		t.Errorf("S2: level = %q, want alarm", rs[1].Level)
	}
}

func TestEvaluateUnknownType(t *testing.T) {
	thresholds := map[string]parse.Threshold{
		"settlement": {Type: "settlement", Warn: 5, Alarm: 10},
	}
	readings := []parse.Reading{
		{SensorID: "S1", Type: "unknown_type", Time: mustTime("2024-01-01T08:00:00Z"), Value: 999},
	}
	rs := Evaluate(readings, thresholds)
	if rs[0].Level != LevelNormal {
		t.Errorf("unknown type should default to normal, got %q", rs[0].Level)
	}
}

func TestEvaluatePreservesOrder(t *testing.T) {
	thresholds := map[string]parse.Threshold{
		"t": {Type: "t", Warn: 5, Alarm: 10},
	}
	readings := []parse.Reading{
		{SensorID: "C", Type: "t", Time: mustTime("2024-01-01T08:00:00Z"), Value: 1},
		{SensorID: "A", Type: "t", Time: mustTime("2024-01-01T08:00:00Z"), Value: 2},
		{SensorID: "B", Type: "t", Time: mustTime("2024-01-01T08:00:00Z"), Value: 3},
	}
	rs := Evaluate(readings, thresholds)
	if rs[0].SensorID != "C" || rs[1].SensorID != "A" || rs[2].SensorID != "B" {
		t.Errorf("order not preserved: %s %s %s", rs[0].SensorID, rs[1].SensorID, rs[2].SensorID)
	}
}

func TestLevelBoundaryValues(t *testing.T) {
	th := parse.Threshold{Type: "t", Warn: 5.0, Alarm: 10.0}
	// exactly at warn boundary
	if Level(5.0, th) != LevelWarning {
		t.Error("value == warn should be warning")
	}
	// exactly at alarm boundary
	if Level(10.0, th) != LevelAlarm {
		t.Error("value == alarm should be alarm")
	}
	// just below warn
	if Level(4.99, th) != LevelNormal {
		t.Error("value < warn should be normal")
	}
}
