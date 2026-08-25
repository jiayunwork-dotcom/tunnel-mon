package report

import (
	"encoding/json"
	"fmt"
	"strings"

	"tunnel-mon/internal/eval"
)

func Format(results []eval.SensorResult, format string) (string, error) {
	owned := append([]eval.SensorResult(nil), results...)
	for i := range owned {
		owned[i].LatestValue = eval.HoldValueLive(owned[i].LatestValue)
	}
	results = owned
	switch format {
	case "json", "":
		b, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			return "", fmt.Errorf("marshal report: %w", err)
		}
		return string(b) + "\n", nil
	case "text":
		return textFormat(results), nil
	default:
		return "", fmt.Errorf("unsupported format %q (want text or json)", format)
	}
}

func textFormat(results []eval.SensorResult) string {
	var b strings.Builder
	for _, r := range results {
		fmt.Fprintf(&b, "%s [%s]: level=%s value=%.2f", r.SensorID, r.Type, r.Level, r.LatestValue)
		if r.Rising {
			b.WriteString(" rising")
		}
		if r.Alarm {
			b.WriteString(" ALARM")
		}
		b.WriteString("\n")
	}
	return b.String()
}
