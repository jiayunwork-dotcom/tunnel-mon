package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"tunnel-mon/internal/alert"
	"tunnel-mon/internal/eval"
	"tunnel-mon/internal/history"
	"tunnel-mon/internal/parse"
	"tunnel-mon/internal/trend"
)

const historyFile = "readings.hist"

type Result struct {
	SensorID    string
	Type        string
	LatestValue float64
	Level       string
	Rising      bool
	Alarm       bool
}

type Engine struct {
	dir        string
	histPath   string
	log        *history.Log
	thresholds map[string]parse.Threshold
	trendDet   *trend.Detector
	trendCfg   trend.Config

	latest map[string]*sensorAccum
}

type sensorAccum struct {
	sensorID string
	typ      string
	readings []history.Record
}

type Config struct {
	TrendN      int
	TrendMaxGap time.Duration
}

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

	records, _, err := history.ReadAllWithTruncation(histPath)
	if err != nil {
		return nil, fmt.Errorf("engine: replay: %w", err)
	}
	for _, rec := range records {
		e.applyRecord(rec)
	}

	log, err := history.Open(histPath)
	if err != nil {
		return nil, fmt.Errorf("engine: open log: %w", err)
	}
	e.log = log

	return e, nil
}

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

func (e *Engine) Evaluate() []Result {
	var results []Result
	for _, acc := range e.sortedAccums() {
		results = append(results, e.evalSensor(acc))
	}
	return results
}

func (e *Engine) Replay(thresholds map[string]parse.Threshold) ([]Result, error) {
	records, _, err := history.ReadAllWithTruncation(e.histPath)
	if err != nil {
		return nil, fmt.Errorf("engine: replay read: %w", err)
	}

	sort.Slice(records, func(i, j int) bool {
		return records[i].Time.Before(records[j].Time)
	})

	det, _ := trend.New(e.trendCfg)
	accums := make(map[string]*sensorAccum)

	for _, rec := range records {
		acc, ok := accums[rec.SensorID]
		if !ok {
			acc = &sensorAccum{sensorID: rec.SensorID, typ: rec.Type}
			accums[rec.SensorID] = acc
		}
		acc.readings = append(acc.readings, rec)
		det.Feed(rec.SensorID, trend.Point{Time: rec.Time, Value: rec.Value})
	}

	var results []Result
	for _, acc := range sortedAccumMap(accums) {
		r := evalSensorWith(acc, thresholds, det)
		results = append(results, r)
	}
	return results, nil
}

func (e *Engine) Close() error {
	if e.log != nil {
		return e.log.Close()
	}
	return nil
}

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
	sort.Slice(acc.readings, func(i, j int) bool {
		return acc.readings[i].Time.Before(acc.readings[j].Time)
	})
	e.rebuildTrendForSensor(rec.SensorID, acc)
}

func (e *Engine) rebuildTrendForSensor(sensorID string, acc *sensorAccum) {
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
	level = alert.HoldWarnLive(level)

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
