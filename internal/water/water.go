// Package water 提供隧道涌水监测分析功能。
// 包括涌水量计算、泵站容量估算和排水效率评估。
package water

import "time"

// Inflow 表示一条涌水记录
type Inflow struct {
	Location  string
	Rate      float64 // 涌水速率（L/min）
	Timestamp time.Time
}

// TotalInflow 计算总涌水量（L/min）
func TotalInflow(readings []Inflow) float64 {
	var total float64
	for _, r := range readings {
		if r.Rate > 0 {
			total += r.Rate
		}
	}
	return total
}

// PumpCapacity 计算所需泵站容量（L/min）
// totalInflow: 总涌水量（L/min）
// safetyFactor: 安全系数（通常1.2-1.5）
func PumpCapacity(totalInflow, safetyFactor float64) float64 {
	if totalInflow <= 0 || safetyFactor <= 0 {
		return 0
	}
	return totalInflow * safetyFactor
}

// WaterPressure 计算静水压力（kPa）
// depth: 水头高度（m）
// density: 水的密度（kg/m³），通常为1000
func WaterPressure(depth, density float64) float64 {
	if depth <= 0 || density <= 0 {
		return 0
	}
	// P = ρ × g × h / 1000 转换为 kPa
	return density * 9.81 * depth / 1000
}

// DrainageEfficiency 计算排水效率（0-1）
// inflow: 涌水量（L/min）
// pumped: 排出量（L/min）
func DrainageEfficiency(inflow, pumped float64) float64 {
	if inflow <= 0 {
		return 0
	}
	eff := pumped / inflow
	if eff > 1 {
		return 1
	}
	if eff < 0 {
		return 0
	}
	return eff
}

// MaxInflow 返回最大涌水点信息
func MaxInflow(readings []Inflow) (Inflow, bool) {
	if len(readings) == 0 {
		return Inflow{}, false
	}
	max := readings[0]
	for _, r := range readings[1:] {
		if r.Rate > max.Rate {
			max = r
		}
	}
	return max, true
}

// DailyVolume 估算日涌水总量（m³）
func DailyVolume(ratePerMin float64) float64 {
	if ratePerMin <= 0 {
		return 0
	}
	// L/min → m³/day: × 60 × 24 / 1000
	return ratePerMin * 60 * 24 / 1000
}
