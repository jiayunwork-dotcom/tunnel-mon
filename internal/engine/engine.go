// Package engine provides a persistent monitoring engine that integrates
// sensor evaluation, trend detection, and history persistence.
//
// The engine:
//   - Ingests readings and appends them to an append-only history file
//   - Evaluates each reading against thresholds (level classification)
//   - Tracks rising trends per sensor via the trend detector
//   - Supports replay: re-evaluates all history from disk with potentially
//     different thresholds, producing deterministic results
//   - Handles out-of-order timestamps by sorting before trend evaluation
//   - Handles missing measurement points via gap detection in trends
//
// Invariant: Replay(newThresholds) on the persisted history produces the same
// result as if all readings had been ingested from scratch with newThresholds.
package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"tunnel-mon/internal/eval"
	"tunnel-mon/internal/history"
	"tunnel-mon/internal/parse"
	"tunnel-mon/internal/trend"
)

const historyFile = "readings.hist"

// Result is the evaluation outcome for a single sensor after processing.
type Result struct {
	SensorID    string
	Type        string
	LatestValue float64
	Level       string
	Rising      bool
	Alarm       bool
}

// Engine is the persistent monitoring engine.
type Engine struct {
	dir        string
	histPath   string
	log        *history.Log
	thresholds map[string]parse.Threshold
	trendDet   *trend.Detector
	trendCfg   trend.Config

	// per-sensor latest state (built during ingest)
	latest map[string]*sensorAccum
}

type sensorAccum struct {
	sensorID string
	typ      string
	readings []history.Record // sorted by time
}

// Config for the engine.
type Config struct {
	// TrendN is the consecutive rising points to trigger trend alarm.
	TrendN int
	// TrendMaxGap is the max gap between readings before breaking trend.
	TrendMaxGap time.Duration
}

// Open creates or opens a persistent monitoring engine in dir.
// It replays the history file to rebuild in-memory state.
func Open(dir string, thresholds map[string]parse.Threshold, cfg Config) (*Engine, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("engine: mkdir: %w", err)
	}

	histPath := filepath.Join(dir, historyFile)

	trendCfg := trend.Config{
		ConsecutiveN: cfg.TrendN,
		MaxGap:       cfg.TrendMaxGap,
	}
	if trendCfg.ConsecutiveN < 2 {
		trendCfg.ConsecutiveN = 3
	}

	det, err := trend.New(trendCfg)
	if err != nil {
		return nil, fmt.Errorf("engine: trend: %w", err)
	}

	e := &Engine{
		dir:        dir,
		histPath:   histPath,
		thresholds: thresholds,
		trendDet:   det,
		trendCfg:   trendCfg,
		latest:     make(map[string]*sensorAccum),
	}

	// replay existing history
	records, _, err := history.ReadAllWithTruncation(histPath)
	if err != nil {
		return nil, fmt.Errorf("engine: replay: %w", err)
	}
	for _, rec := range records {
		e.applyRecord(rec)
	}

	// open log for future appends
	log, err := history.Open(histPath)
	if err != nil {
		return nil, fmt.Errorf("engine: open log: %w", err)
	}
	e.log = log

	return e, nil
}

// Ingest adds a reading, persists it, and updates evaluation state.
func (e *Engine) Ingest(sensorID, typ string, ts time.Time, value float64) error {
	rec := history.Record{
		SensorID: sensorID,
		Type:     typ,
		Time:     ts,
		Value:    value,
	}
	if err := e.log.Append(rec); err != nil {
		return fmt.Errorf("engine: append: %w", err)
	}
	e.applyRecord(rec)
	return nil
}

// Evaluate returns the current evaluation results for all known sensors.
func (e *Engine) Evaluate() []Result {
	var results []Result
	for _, acc := range e.sortedAccums() {
		results = append(results, e.evalSensor(acc))
	}
	return results
}

// Replay re-evaluates all persisted history from disk using the provided
// thresholds and trend config. This allows threshold changes to be reflected
// without losing history. The result is deterministic and equivalent to
// ingesting all readings from scratch with the new thresholds.
func (e *Engine) Replay(thresholds map[string]parse.Threshold) ([]Result, error) {
	records, _, err := history.ReadAllWithTruncation(e.histPath)
	if err != nil {
		return nil, fmt.Errorf("engine: replay read: %w", err)
	}

	// sort all records by time for deterministic evaluation
	sort.Slice(records, func(i, j int) bool {
		return records[i].Time.Before(records[j].Time)
	})

	// rebuild from scratch with new thresholds
	det, _ := trend.New(e.trendCfg)
	accums := make(map[string]*sensorAccum)

	for _, rec := range records {
		acc, ok := accums[rec.SensorID]
		if !ok {
			acc = &sensorAccum{sensorID: rec.SensorID, typ: rec.Type}
			accums[rec.SensorID] = acc
		}
		acc.readings = append(acc.readings, rec)
		det.FeedReplay(rec.SensorID, trend.Point{Time: rec.Time, Value: rec.Value})
	}

	// evaluate each sensor
	var results []Result
	for _, acc := range sortedAccumMap(accums) {
		r := evalSensorWith(acc, thresholds, det)
		r.LatestValue = applyLatest(r.LatestValue)
		results = append(results, r)
	}
	return results, nil
}

// Close closes the engine's history log.
func (e *Engine) Close() error {
	if e.log != nil {
		return e.log.Close()
	}
	return nil
}

// HistoryCount returns the number of readings held in memory.
func (e *Engine) HistoryCount() int {
	count := 0
	for _, acc := range e.latest {
		count += len(acc.readings)
	}
	return count
}

func (e *Engine) applyRecord(rec history.Record) {
	acc, ok := e.latest[rec.SensorID]
	if !ok {
		acc = &sensorAccum{sensorID: rec.SensorID, typ: rec.Type}
		e.latest[rec.SensorID] = acc
	}
	acc.readings = append(acc.readings, rec)
	// sort to handle out-of-order ingestion
	sort.Slice(acc.readings, func(i, j int) bool {
		return acc.readings[i].Time.Before(acc.readings[j].Time)
	})
	// re-feed trend detector for this sensor (reset and replay sensor history)
	e.rebuildTrendForSensor(rec.SensorID, acc)
}

func (e *Engine) rebuildTrendForSensor(sensorID string, acc *sensorAccum) {
	// the trend detector doesn't support per-sensor reset, so we rebuild
	// the Feed calls. Since Feed is called with sorted data, this is correct.
	// We use a simple approach: feed all points again.
	// For efficiency in production, we'd track state differently, but for
	// correctness this works.
	det, _ := trend.New(e.trendCfg)
	for _, sid := range e.sortedSensorIDs() {
		a := e.latest[sid]
		for _, r := range a.readings {
			det.Feed(sid, trend.Point{Time: r.Time, Value: r.Value})
		}
	}
	e.trendDet = det
}

func (e *Engine) evalSensor(acc *sensorAccum) Result {
	return evalSensorWith(acc, e.thresholds, e.trendDet)
}

func evalSensorWith(acc *sensorAccum, thresholds map[string]parse.Threshold, det *trend.Detector) Result {
	if len(acc.readings) == 0 {
		return Result{SensorID: acc.sensorID, Type: acc.typ, Level: eval.LevelNormal}
	}

	latest := acc.readings[len(acc.readings)-1]
	th, ok := thresholds[acc.typ]
	level := eval.LevelNormal
	if ok {
		level = eval.Level(latest.Value, th)
	}

	rising := det.IsRising(acc.sensorID)

	return Result{
		SensorID:    acc.sensorID,
		Type:        acc.typ,
		LatestValue: latest.Value,
		Level:       level,
		Rising:      rising,
		Alarm:       level == eval.LevelAlarm,
	}
}

func (e *Engine) sortedAccums() []*sensorAccum {
	return sortedAccumMap(e.latest)
}

func sortedAccumMap(m map[string]*sensorAccum) []*sensorAccum {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]*sensorAccum, len(ids))
	for i, id := range ids {
		out[i] = m[id]
	}
	return out
}

func (e *Engine) sortedSensorIDs() []string {
	ids := make([]string, 0, len(e.latest))
	for id := range e.latest {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
