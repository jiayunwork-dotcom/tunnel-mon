// Package gas 提供隧道有害气体监测功能。
// 支持CO、NO2、CH4等常见气体的浓度监测和报警。
package gas

import (
	"math"
	"time"
)

// GasReading 表示一条气体浓度读数
type GasReading struct {
	Gas           string
	Concentration float64 // 浓度（ppm）
	Location      string
	Timestamp     time.Time
}

// 各类气体的限值标准（ppm）
var limits = map[string]struct {
	Warning float64
	Danger  float64
}{
	"CO":  {Warning: 25, Danger: 50},
	"NO2": {Warning: 1, Danger: 3},
	"CH4": {Warning: 5000, Danger: 10000},
	"H2S": {Warning: 5, Danger: 10},
	"SO2": {Warning: 2, Danger: 5},
}

// IsAboveLimit 判断气体浓度是否超过标准限值
func IsAboveLimit(reading GasReading) bool {
	limit, ok := limits[reading.Gas]
	if !ok {
		return false
	}
	return reading.Concentration > limit.Warning
}

// TrendAnalysis 对气体浓度序列进行线性趋势分析
// 返回斜率（ppm/小时）和截距
func TrendAnalysis(readings []GasReading) (slope, intercept float64) {
	n := len(readings)
	if n < 2 {
		return 0, 0
	}

	base := readings[0].Timestamp
	var sumX, sumY, sumXY, sumX2 float64

	for _, r := range readings {
		x := r.Timestamp.Sub(base).Hours()
		y := r.Concentration
		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}

	fn := float64(n)
	denom := fn*sumX2 - sumX*sumX
	if math.Abs(denom) < 1e-10 {
		return 0, sumY / fn
	}

	slope = (fn*sumXY - sumX*sumY) / denom
	intercept = (sumY - slope*sumX) / fn
	return applySlope(slope), intercept
}

// AlarmLevel 判断气体读数的报警等级
// 0: 正常, 1: 预警, 2: 危险
func AlarmLevel(reading GasReading) int {
	limit, ok := limits[reading.Gas]
	if !ok {
		return 0
	}
	if reading.Concentration >= limit.Danger {
		return 2
	}
	if reading.Concentration >= limit.Warning {
		return 1
	}
	return 0
}

// AverageConcentration 计算平均浓度
func AverageConcentration(readings []GasReading) float64 {
	if len(readings) == 0 {
		return 0
	}
	var sum float64
	for _, r := range readings {
		sum += r.Concentration
	}
	return sum / float64(len(readings))
}

// PeakConcentration 返回最大浓度值
func PeakConcentration(readings []GasReading) float64 {
	if len(readings) == 0 {
		return 0
	}
	peak := readings[0].Concentration
	for _, r := range readings[1:] {
		if r.Concentration > peak {
			peak = r.Concentration
		}
	}
	return peak
}
