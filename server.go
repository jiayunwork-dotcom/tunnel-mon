package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"tunnel-mon/internal/eval"
	"tunnel-mon/internal/parse"
)

func runServeHTTP(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", ":8080", "listen address")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/api/evaluate", handleEvaluate)

	fmt.Printf("tunnel-mon serving on %s\n", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		fmt.Fprintf(os.Stderr, "serve: %v\n", err)
		os.Exit(1)
	}
}

func handleEvaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Readings []struct {
			SensorID string  `json:"sensor_id"`
			Type     string  `json:"type"`
			Time     string  `json:"time"`
			Value    float64 `json:"value"`
		} `json:"readings"`
		Thresholds []struct {
			Type  string  `json:"type"`
			Warn  float64 `json:"warn"`
			Alarm float64 `json:"alarm"`
		} `json:"thresholds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if len(req.Readings) == 0 || len(req.Thresholds) == 0 {
		http.Error(w, "readings and thresholds required", http.StatusBadRequest)
		return
	}

	readings := make([]parse.Reading, len(req.Readings))
	for i, rd := range req.Readings {
		t, _ := time.Parse(time.RFC3339, rd.Time)
		readings[i] = parse.Reading{
			SensorID: rd.SensorID,
			Type:     rd.Type,
			Time:     t,
			Value:    rd.Value,
		}
	}

	thresholds := make(map[string]parse.Threshold, len(req.Thresholds))
	for _, th := range req.Thresholds {
		thresholds[th.Type] = parse.Threshold{
			Type:  th.Type,
			Warn:  th.Warn,
			Alarm: th.Alarm,
		}
	}

	results := eval.Evaluate(readings, thresholds)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
