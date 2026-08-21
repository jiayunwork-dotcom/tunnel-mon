package main

import (
	"flag"
	"fmt"
	"os"

	"tunnel-mon/internal/engine"
	"tunnel-mon/internal/eval"
	"tunnel-mon/internal/parse"
	"tunnel-mon/internal/report"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "check":
		runCheck(os.Args[2:])
	case "ingest":
		runIngest(os.Args[2:])
	case "replay":
		runReplay(os.Args[2:])
	case "help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: tunnel-mon <command> [flags]

commands:
  check   one-shot evaluation (no persistence)
  ingest  append readings to history and evaluate
  replay  re-evaluate history with (possibly new) thresholds

flags:
  -monitoring  path to monitoring CSV
  -thresholds  path to thresholds CSV
  -format      output format: text or json (default text)
  -dir         data directory for persistent history (ingest/replay)
  -trend-n     consecutive rising points for trend alarm (default 3)
  -max-gap     max gap between readings as duration (default 0 = no limit)`)
}

func runCheck(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	monPath := fs.String("monitoring", "", "path to monitoring CSV")
	thPath := fs.String("thresholds", "", "path to thresholds CSV")
	format := fs.String("format", "text", "output format: text or json")
	fs.Parse(args)

	if *monPath == "" || *thPath == "" {
		fmt.Fprintln(os.Stderr, "check requires -monitoring and -thresholds")
		os.Exit(2)
	}

	readings, err := parse.ReadMonitoring(*monPath)
	if err != nil {
		fatal(err)
	}
	thresholds, err := parse.ReadThresholds(*thPath)
	if err != nil {
		fatal(err)
	}

	results := eval.Evaluate(readings, thresholds)
	out, err := report.Format(results, *format)
	if err != nil {
		fatal(err)
	}
	fmt.Print(out)

	if hasAlarm(results) {
		os.Exit(1)
	}
}

func runIngest(args []string) {
	fs := flag.NewFlagSet("ingest", flag.ExitOnError)
	monPath := fs.String("monitoring", "", "path to monitoring CSV")
	thPath := fs.String("thresholds", "", "path to thresholds CSV")
	dir := fs.String("dir", "", "data directory for history")
	format := fs.String("format", "text", "output format: text or json")
	trendN := fs.Int("trend-n", 3, "consecutive rising points")
	maxGap := fs.Duration("max-gap", 0, "max gap between readings")
	fs.Parse(args)

	if *monPath == "" || *thPath == "" || *dir == "" {
		fmt.Fprintln(os.Stderr, "ingest requires -monitoring, -thresholds, and -dir")
		os.Exit(2)
	}

	readings, err := parse.ReadMonitoring(*monPath)
	if err != nil {
		fatal(err)
	}
	thresholds, err := parse.ReadThresholds(*thPath)
	if err != nil {
		fatal(err)
	}

	cfg := engine.Config{TrendN: *trendN, TrendMaxGap: *maxGap}
	eng, err := engine.Open(*dir, thresholds, cfg)
	if err != nil {
		fatal(err)
	}
	defer eng.Close()

	for _, r := range readings {
		if err := eng.Ingest(r.SensorID, r.Type, r.Time, r.Value); err != nil {
			fatal(err)
		}
	}

	results := eng.Evaluate()
	out, err := formatEngineResults(results, *format)
	if err != nil {
		fatal(err)
	}
	fmt.Print(out)

	if hasEngineAlarm(results) {
		os.Exit(1)
	}
}

func runReplay(args []string) {
	fs := flag.NewFlagSet("replay", flag.ExitOnError)
	thPath := fs.String("thresholds", "", "path to thresholds CSV")
	dir := fs.String("dir", "", "data directory with history")
	format := fs.String("format", "text", "output format: text or json")
	trendN := fs.Int("trend-n", 3, "consecutive rising points")
	maxGap := fs.Duration("max-gap", 0, "max gap between readings")
	fs.Parse(args)

	if *thPath == "" || *dir == "" {
		fmt.Fprintln(os.Stderr, "replay requires -thresholds and -dir")
		os.Exit(2)
	}

	thresholds, err := parse.ReadThresholds(*thPath)
	if err != nil {
		fatal(err)
	}

	cfg := engine.Config{TrendN: *trendN, TrendMaxGap: *maxGap}
	eng, err := engine.Open(*dir, thresholds, cfg)
	if err != nil {
		fatal(err)
	}
	defer eng.Close()

	results, err := eng.Replay(thresholds)
	if err != nil {
		fatal(err)
	}

	out, err := formatEngineResults(results, *format)
	if err != nil {
		fatal(err)
	}
	fmt.Print(out)

	if hasEngineAlarm(results) {
		os.Exit(1)
	}
}

func formatEngineResults(results []engine.Result, format string) (string, error) {
	// convert to eval.SensorResult for the report package
	evalResults := make([]eval.SensorResult, len(results))
	for i, r := range results {
		evalResults[i] = eval.SensorResult{
			SensorID:    r.SensorID,
			Type:        r.Type,
			LatestValue: r.LatestValue,
			Level:       r.Level,
			Rising:      r.Rising,
			Alarm:       r.Alarm,
		}
	}
	return report.Format(evalResults, format)
}

func hasAlarm(results []eval.SensorResult) bool {
	for _, r := range results {
		if r.Alarm {
			return true
		}
	}
	return false
}

func hasEngineAlarm(results []engine.Result) bool {
	for _, r := range results {
		if r.Alarm {
			return true
		}
	}
	return false
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
