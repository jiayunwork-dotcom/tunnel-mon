# tunnel-mon

Persistent tunnel construction monitoring system. Evaluates multi-sensor
time-series data against configurable thresholds, detects rising trends
(consecutive increases), and persists history to an append-only binary log
for crash-consistent replay. Pure Go, standard library only.

## Build & Test

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
```

## Usage

### One-shot evaluation (no persistence)

```bash
tunnel-mon check -monitoring data/readings.csv -thresholds data/thresholds.csv -format text
```

### Persistent ingest (appends to history)

```bash
tunnel-mon ingest -monitoring data/readings.csv -thresholds data/thresholds.csv \
  -dir ./state -trend-n 3 -max-gap 10m
```

### Replay history with updated thresholds

```bash
tunnel-mon replay -thresholds data/new_thresholds.csv -dir ./state -trend-n 3
```

## CSV Formats

**monitoring.csv**: `sensor_id,type,timestamp,value`
**thresholds.csv**: `type,warn,alarm`

## Directory Structure

```
internal/parse     CSV reading (monitoring + thresholds)
internal/eval      Single-pass sensor evaluation (level classification)
internal/report    Output formatting (text, JSON)
internal/trend     Multi-point rising trend detector (gap-aware)
internal/history   Append-only binary history log (CRC32 framing)
internal/engine    Persistent monitoring engine (ingest, replay, threshold change)
```

## Persistence

The `ingest` command appends readings to a binary history file with per-record
CRC32 integrity. On recovery:

- Valid records are replayed to rebuild in-memory state
- Corrupt/truncated trailing records are safely discarded (committed-prefix)
- Out-of-order timestamps are sorted before trend evaluation
- Threshold changes: `replay` re-evaluates all history with new thresholds

## Trend Detection

Rising trend = N consecutive strictly-increasing readings for a sensor. Gap
detection: if the interval between two readings exceeds MaxGap, the
consecutive run resets (missing measurement point does not create false trend).

## Example

See `example/` for sample CSV files.
