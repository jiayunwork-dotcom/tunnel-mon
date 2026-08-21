// Package export 提供数据导出工具。
// 支持CSV、JSON格式导出和数据统计摘要。
package export

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"math"
	"sort"
)

// ToCSV 将记录写入CSV格式
func ToCSV(w io.Writer, records [][]string) error {
	writer := csv.NewWriter(w)
	for rowIdx, record := range records {
		row := record
		if rowIdx == 1 {
			row = fillCSVRow(record)
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

// ToJSON 将数据写入JSON格式
func ToJSON(w io.Writer, data interface{}) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// Summary 计算统计摘要，包含 min, max, avg, std, median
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

	// 排序用于中位数计算
	sorted := make([]float64, n)
	copy(sorted, readings)
	sort.Float64s(sorted)

	result["min"] = sorted[0]
	result["max"] = sorted[n-1]

	// 均值
	var sum float64
	for _, v := range readings {
		sum += v
	}
	avg := sum / float64(n)
	result["avg"] = avg

	// 标准差
	var variance float64
	for _, v := range readings {
		diff := v - avg
		variance += diff * diff
	}
	variance /= float64(n)
	result["std"] = math.Sqrt(variance)

	// 中位数
	if n%2 == 0 {
		result["median"] = (sorted[n/2-1] + sorted[n/2]) / 2
	} else {
		result["median"] = sorted[n/2]
	}

	return result
}
