package engine

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"tunnel-mon/internal/parse"
)

var t0 = time.Date(2025, 6, 1, 10, 0, 0, 0, time.UTC)

func thresholds() map[string]parse.Threshold {
	return map[string]parse.Threshold{
		"displacement": {Type: "displacement", Warn: 5.0, Alarm: 10.0},
		"temperature":  {Type: "temperature", Warn: 35.0, Alarm: 45.0},
	}
}

func TestEngineIngestAndCheckpoint(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{TrendN: 3, TrendMaxGap: 10 * time.Minute}

	eng, err := Open(dir, thresholds(), cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	// ingest some readings
	eng.Ingest("S1", "displacement", t0, 2.0)
	eng.Ingest("S1", "displacement", t0.Add(time.Minute), 3.0)
	eng.Ingest("S2", "temperature", t0, 30.0)

	results := eng.Evaluate()
	eng.Close()

	if len(results) != 2 {
		t.Fatalf("results len = %d, want 2", len(results))
	}

	// reopen and verify history was persisted
	eng2, err := Open(dir, thresholds(), cfg)
	if err != nil {
		t.Fatalf("Open2: %v", err)
	}
	defer eng2.Close()

	if eng2.HistoryCount() != 3 {
		t.Errorf("history count after reopen = %d, want 3", eng2.HistoryCount())
	}

	results2 := eng2.Evaluate()
	if len(results2) != 2 {
		t.Fatalf("results2 len = %d, want 2", len(results2))
	}

	// verify conclusions match
	for i, r := range results2 {
		if r.SensorID != results[i].SensorID {
			t.Errorf("[%d] SensorID mismatch", i)
		}
		if r.Level != results[i].Level {
			t.Errorf("[%d] Level = %q, want %q", i, r.Level, results[i].Level)
		}
		if r.Rising != results[i].Rising {
			t.Errorf("[%d] Rising = %v, want %v", i, r.Rising, results[i].Rising)
		}
	}
}

func TestEngineReplayMatchesOriginal(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{TrendN: 3, TrendMaxGap: 10 * time.Minute}
	th := thresholds()

	eng, _ := Open(dir, th, cfg)
	// ingest rising trend for S1
	for i := 0; i < 5; i++ {
		eng.Ingest("S1", "displacement", t0.Add(time.Duration(i)*time.Minute), float64(i+1))
	}
	originalResults := eng.Evaluate()
	eng.Close()

	// reopen and replay with same thresholds
	eng2, _ := Open(dir, th, cfg)
	defer eng2.Close()

	replayResults, err := eng2.Replay(th)
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}

	if len(replayResults) != len(originalResults) {
		t.Fatalf("replay len = %d, original len = %d", len(replayResults), len(originalResults))
	}
	for i, r := range replayResults {
		if r.Level != originalResults[i].Level {
			t.Errorf("[%d] Level = %q, want %q", i, r.Level, originalResults[i].Level)
		}
		if r.Rising != originalResults[i].Rising {
			t.Errorf("[%d] Rising = %v, want %v", i, r.Rising, originalResults[i].Rising)
		}
		if r.LatestValue != originalResults[i].LatestValue {
			t.Errorf("[%d] LatestValue = %f, want %f", i, r.LatestValue, originalResults[i].LatestValue)
		}
	}
}

func TestEngineThresholdChangeReplay(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{TrendN: 3, TrendMaxGap: 10 * time.Minute}

	// original thresholds: alarm at 10
	origTh := map[string]parse.Threshold{
		"displacement": {Type: "displacement", Warn: 5.0, Alarm: 10.0},
	}
	eng, _ := Open(dir, origTh, cfg)
	eng.Ingest("S1", "displacement", t0, 7.0)   // warning
	eng.Ingest("S1", "displacement", t0.Add(time.Minute), 8.0) // warning
	eng.Ingest("S1", "displacement", t0.Add(2*time.Minute), 9.0) // warning
	origResults := eng.Evaluate()
	eng.Close()

	// verify original: level should be warning (9 < 10)
	if origResults[0].Level != "warning" {
		t.Fatalf("original level = %q, want warning", origResults[0].Level)
	}
	if origResults[0].Alarm {
		t.Fatal("original should not be alarm")
	}

	// replay with lowered threshold: alarm at 8
	newTh := map[string]parse.Threshold{
		"displacement": {Type: "displacement", Warn: 4.0, Alarm: 8.0},
	}
	eng2, _ := Open(dir, origTh, cfg)
	defer eng2.Close()

	replayResults, err := eng2.Replay(newTh)
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}

	// with new threshold, 9.0 >= 8.0 alarm -> should be alarm
	if replayResults[0].Level != "alarm" {
		t.Errorf("replay level = %q, want alarm", replayResults[0].Level)
	}
	if !replayResults[0].Alarm {
		t.Error("replay should flag alarm with lowered threshold")
	}
}

func TestEngineOutOfOrderTimestamps(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{TrendN: 3, TrendMaxGap: 10 * time.Minute}
	th := thresholds()

	eng, _ := Open(dir, th, cfg)

	// ingest out-of-order: 3rd point arrives before 2nd in wall time
	eng.Ingest("S1", "displacement", t0.Add(2*time.Minute), 3.0)
	eng.Ingest("S1", "displacement", t0, 1.0)
	eng.Ingest("S1", "displacement", t0.Add(time.Minute), 2.0)
	// also add a gap (missing point scenario)
	eng.Ingest("S1", "displacement", t0.Add(20*time.Minute), 4.0) // gap > MaxGap
	eng.Ingest("S1", "displacement", t0.Add(21*time.Minute), 5.0)
	eng.Ingest("S1", "displacement", t0.Add(22*time.Minute), 6.0)

	results := eng.Evaluate()
	eng.Close()

	if len(results) != 1 {
		t.Fatalf("results len = %d, want 1", len(results))
	}

	// the first 3 points (sorted: 1,2,3) form a rising trend
	// but then gap breaks it; after gap: 4,5,6 forms a new trend
	if !results[0].Rising {
		t.Error("expected Rising=true (3 consecutive after gap: 4,5,6)")
	}

	// replay should produce identical result
	eng2, _ := Open(dir, th, cfg)
	defer eng2.Close()

	replayResults, _ := eng2.Replay(th)
	if replayResults[0].Rising != results[0].Rising {
		t.Errorf("replay Rising = %v, want %v", replayResults[0].Rising, results[0].Rising)
	}
	if replayResults[0].LatestValue != results[0].LatestValue {
		t.Errorf("replay LatestValue = %f, want %f", replayResults[0].LatestValue, results[0].LatestValue)
	}

	// now replay with different thresholds where 6.0 crosses alarm
	newTh := map[string]parse.Threshold{
		"displacement": {Type: "displacement", Warn: 3.0, Alarm: 5.5},
	}
	replayNew, _ := eng2.Replay(newTh)
	if replayNew[0].Level != "alarm" {
		t.Errorf("replay with new threshold: level = %q, want alarm (6.0 >= 5.5)", replayNew[0].Level)
	}
}

func TestEngineCorruptHistoryStartsFresh(t *testing.T) {
	dir := t.TempDir()
	histPath := filepath.Join(dir, historyFile)

	// write garbage
	os.WriteFile(histPath, []byte("corrupt garbage data"), 0644)

	cfg := Config{TrendN: 3}
	th := thresholds()

	eng, err := Open(dir, th, cfg)
	if err != nil {
		t.Fatalf("Open with corrupt: %v", err)
	}
	defer eng.Close()

	// should have 0 history (corrupt data skipped)
	if eng.HistoryCount() != 0 {
		t.Errorf("history count = %d, want 0", eng.HistoryCount())
	}

	// should still work
	eng.Ingest("S1", "displacement", t0, 1.0)
	if eng.HistoryCount() != 1 {
		t.Error("should have 1 record after ingest")
	}
}

func TestEngineTrendWithAlarmLevel(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{TrendN: 3, TrendMaxGap: 10 * time.Minute}
	th := map[string]parse.Threshold{
		"displacement": {Type: "displacement", Warn: 2.0, Alarm: 5.0},
	}

	eng, _ := Open(dir, th, cfg)
	defer eng.Close()

	// rising trend that crosses alarm threshold
	eng.Ingest("S1", "displacement", t0, 3.0)
	eng.Ingest("S1", "displacement", t0.Add(time.Minute), 4.0)
	eng.Ingest("S1", "displacement", t0.Add(2*time.Minute), 6.0)

	results := eng.Evaluate()
	if len(results) != 1 {
		t.Fatalf("results len = %d, want 1", len(results))
	}

	if results[0].Level != "alarm" {
		t.Errorf("Level = %q, want alarm (6.0 >= 5.0)", results[0].Level)
	}
	if !results[0].Rising {
		t.Error("should be Rising (3 consecutive increases)")
	}
	if !results[0].Alarm {
		t.Error("should be Alarm")
	}
}

func TestEngineEmptyDir(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{TrendN: 3}

	eng, err := Open(dir, thresholds(), cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()

	results := eng.Evaluate()
	if len(results) != 0 {
		t.Errorf("results = %v, want empty", results)
	}
}
