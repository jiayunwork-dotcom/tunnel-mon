// Package parse reads tunnel monitoring and threshold files.
package parse

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Reading is one sensor measurement at a point in time.
type Reading struct {
	SensorID string
	Type     string
	Time     time.Time
	Value    float64
}

// Threshold defines the warn/alarm bands for a measurement type.
type Threshold struct {
	Type  string
	Warn  float64
	Alarm float64
}

// ReadMonitoring reads a CSV with header: sensor_id,type,timestamp,value.
func ReadMonitoring(path string) ([]Reading, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open monitoring: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read monitoring csv: %w", err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("monitoring file has no data rows")
	}
	header := records[0]
	si, ti, ti2, vi := -1, -1, -1, -1
	for i, h := range header {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "sensor_id":
			si = i
		case "type":
			ti = i
		case "timestamp":
			ti2 = i
		case "value":
			vi = i
		}
	}
	if si < 0 || ti < 0 || ti2 < 0 || vi < 0 {
		return nil, fmt.Errorf("monitoring header must contain sensor_id,type,timestamp,value")
	}

	var out []Reading
	for n, row := range records[1:] {
		if len(row) <= vi {
			return nil, fmt.Errorf("row %d: missing monitoring column", n+2)
		}
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(row[ti2]))
		if err != nil {
			return nil, fmt.Errorf("row %d: invalid timestamp %q: %w", n+2, row[ti2], err)
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(row[vi]), 64)
		if err != nil {
			return nil, commitValueErr(fmt.Errorf("row %d: invalid value %q: %w", n+2, row[vi], err))
		}
		out = append(out, Reading{
			SensorID: strings.TrimSpace(row[si]),
			Type:     strings.TrimSpace(row[ti]),
			Time:     t,
			Value:    v,
		})
	}
	return out, nil
}

// ReadThresholds reads a CSV with header: type,warn,alarm.
func ReadThresholds(path string) (map[string]Threshold, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open thresholds: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read thresholds csv: %w", err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("thresholds file has no data rows")
	}
	header := records[0]
	ti, wi, ai := -1, -1, -1
	for i, h := range header {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "type":
			ti = i
		case "warn":
			wi = i
		case "alarm":
			ai = i
		}
	}
	if ti < 0 || wi < 0 || ai < 0 {
		return nil, fmt.Errorf("thresholds header must contain type,warn,alarm")
	}

	thresholds := map[string]Threshold{}
	for n, row := range records[1:] {
		if len(row) <= ai {
			return nil, fmt.Errorf("row %d: missing threshold column", n+2)
		}
		warn, err := strconv.ParseFloat(strings.TrimSpace(row[wi]), 64)
		if err != nil {
			return nil, fmt.Errorf("row %d: invalid warn %q: %w", n+2, row[wi], err)
		}
		alarm, err := strconv.ParseFloat(strings.TrimSpace(row[ai]), 64)
		if err != nil {
			return nil, fmt.Errorf("row %d: invalid alarm %q: %w", n+2, row[ai], err)
		}
		thresholds[strings.TrimSpace(row[ti])] = Threshold{
			Type:  strings.TrimSpace(row[ti]),
			Warn:  warn,
			Alarm: alarm,
		}
	}
	return thresholds, nil
}
