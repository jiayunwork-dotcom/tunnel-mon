package parse

import (
	"os"
	"path/filepath"
	"testing"
)

const monCSV = `sensor_id,type,timestamp,value
S1,settlement,2024-01-01T08:00:00Z,3
S1,settlement,2024-01-01T12:00:00Z,6
`

const thCSV = `type,warn,alarm
settlement,5,10
`

func TestReadMonitoringValid(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "mon.csv")
	if err := os.WriteFile(p, []byte(monCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	rs, err := ReadMonitoring(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rs) != 2 || rs[0].SensorID != "S1" || rs[0].Value != 3 {
		t.Fatalf("unexpected readings: %+v", rs)
	}
}

func TestReadMonitoringMissingFile(t *testing.T) {
	if _, err := ReadMonitoring(filepath.Join(t.TempDir(), "nope.csv")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestReadMonitoringBadValue(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "mon.csv")
	if err := os.WriteFile(p, []byte("sensor_id,type,timestamp,value\nS1,settlement,2024-01-01T08:00:00Z,abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadMonitoring(p); err == nil {
		t.Fatal("expected error for invalid value")
	}
}

func TestReadThresholdsValid(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "th.csv")
	if err := os.WriteFile(p, []byte(thCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err := ReadThresholds(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if th["settlement"].Warn != 5 || th["settlement"].Alarm != 10 {
		t.Fatalf("unexpected threshold: %+v", th["settlement"])
	}
}
