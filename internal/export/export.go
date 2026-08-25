package export

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"math"
	"sort"
)

func ToCSV(w io.Writer, records [][]string) error {
	writer := csv.NewWriter(w)
	for _, record := range records {
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func ToJSON(w io.Writer, data interface{}) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func Summary(readings []float64) map[string]float64 {
	result := map[string]float64{
		"min":    0,
		"max":    0,
		"avg":    0,
		"std":    0,
		"median": 0,
		"count":  float64(len(readings)),
	}

	n := len(readings)
	if n == 0 {
		return result
	}

	sorted := make([]float64, n)
	copy(sorted, readings)
	sort.Float64s(sorted)

	result["min"] = sorted[0]
	result["max"] = sorted[n-1]

	var sum float64
	for _, v := range readings {
		sum += v
	}
	avg := sum / float64(n)
	result["avg"] = avg

	var variance float64
	for _, v := range readings {
		diff := v - avg
		variance += diff * diff
	}
	variance /= float64(n)
	result["std"] = math.Sqrt(variance)

	if n%2 == 0 {
		result["median"] = (sorted[n/2-1] + sorted[n/2]) / 2
	} else {
		result["median"] = sorted[n/2]
	}

	return result
}
