package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

var t0 = time.Date(2025, 6, 1, 10, 0, 0, 0, time.UTC)

func TestAppendAndReadAll(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.hist")

	log, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	records := []Record{
		{SensorID: "S1", Type: "displacement", Time: t0, Value: 1.5},
		{SensorID: "S2", Type: "temperature", Time: t0.Add(time.Minute), Value: 22.3},
		{SensorID: "S1", Type: "displacement", Time: t0.Add(2 * time.Minute), Value: 2.1},
	}
	for _, r := range records {
		if err := log.Append(r); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}
	log.Close()

	loaded, err := ReadAll(path)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if len(loaded) != len(records) {
		t.Fatalf("got %d records, want %d", len(loaded), len(records))
	}
	for i, r := range loaded {
		if r.SensorID != records[i].SensorID {
			t.Errorf("[%d] SensorID = %q, want %q", i, r.SensorID, records[i].SensorID)
		}
		if r.Type != records[i].Type {
			t.Errorf("[%d] Type = %q, want %q", i, r.Type, records[i].Type)
		}
		if !r.Time.Equal(records[i].Time) {
			t.Errorf("[%d] Time = %v, want %v", i, r.Time, records[i].Time)
		}
		if r.Value != records[i].Value {
			t.Errorf("[%d] Value = %f, want %f", i, r.Value, records[i].Value)
		}
	}
}

func TestCorruptRecordStopsReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "corrupt.hist")

	log, _ := Open(path)
	log.Append(Record{SensorID: "A", Type: "x", Time: t0, Value: 1.0})
	log.Append(Record{SensorID: "B", Type: "y", Time: t0.Add(time.Minute), Value: 2.0})
	log.Close()

	// corrupt the second record
	data, _ := os.ReadFile(path)
	// flip byte in second record's payload area
	if len(data) > 20 {
		data[len(data)-5] ^= 0xFF
	}
	os.WriteFile(path, data, 0644)

	records, truncated, err := ReadAllWithTruncation(path)
	if err != nil {
		t.Fatalf("ReadAllWithTruncation: %v", err)
	}
	if !truncated {
		t.Error("expected truncation=true")
	}
	if len(records) != 1 {
		t.Errorf("got %d records, want 1 (only first valid)", len(records))
	}
	if records[0].SensorID != "A" {
		t.Errorf("first record SensorID = %q, want A", records[0].SensorID)
	}
}

func TestTruncatedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trunc.hist")

	log, _ := Open(path)
	log.Append(Record{SensorID: "S1", Type: "t", Time: t0, Value: 10.0})
	log.Append(Record{SensorID: "S2", Type: "t", Time: t0.Add(time.Minute), Value: 20.0})
	log.Close()

	// chop last 3 bytes
	data, _ := os.ReadFile(path)
	os.WriteFile(path, data[:len(data)-3], 0644)

	records, truncated, err := ReadAllWithTruncation(path)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !truncated {
		t.Error("expected truncated=true")
	}
	if len(records) != 1 {
		t.Errorf("got %d records, want 1", len(records))
	}
}

func TestReadAllNonExistent(t *testing.T) {
	records, err := ReadAll("/nonexistent/file.hist")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(records) != 0 {
		t.Errorf("got %d records, want 0", len(records))
	}
}

func TestAppendAfterClose(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "closed.hist")

	log, _ := Open(path)
	log.Close()

	err := log.Append(Record{SensorID: "X", Type: "t", Time: t0, Value: 1.0})
	if err == nil {
		t.Error("expected error on append after close")
	}
}

func TestSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "size.hist")

	log, _ := Open(path)
	if log.Size() != 0 {
		t.Errorf("initial size = %d, want 0", log.Size())
	}
	log.Append(Record{SensorID: "S", Type: "t", Time: t0, Value: 1.0})
	if log.Size() == 0 {
		t.Error("size should be > 0 after append")
	}
	log.Close()

	info, _ := os.Stat(path)
	if info.Size() != log.Size() {
		t.Errorf("file size = %d, reported = %d", info.Size(), log.Size())
	}
}
