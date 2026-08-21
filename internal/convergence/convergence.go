// Package convergence 提供隧道结构收敛监测功能。
// 用于分析隧道变形趋势和稳定性评估。
package convergence

import (
	"math"
	"time"
)

// Measurement 表示一次收敛测量记录
type Measurement struct {
	Point     string
	Offset    float64 // 位移量（mm）
	Timestamp time.Time
}

// Rate 计算收敛速率（mm/day）
// 使用最小二乘法拟合线性趋势
func Rate(measurements []Measurement) float64 {
	n := len(measurements)
	if n < 2 {
		return 0
	}

	// 以第一个时间点为基准，将时间转换为天数
	base := measurements[0].Timestamp
	var sumX, sumY, sumXY, sumX2 float64

	for _, m := range measurements {
		x := m.Timestamp.Sub(base).Hours() / 24.0
		y := m.Offset
		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}

	fn := float64(n)
	denom := fn*sumX2 - sumX*sumX
	if math.Abs(denom) < 1e-10 {
		return 0
	}

	// 斜率即为收敛速率 (mm/day)
	slope := (fn*sumXY - sumX*sumY) / denom
	return slope
}

// Predict 预测指定天数后的累计收敛量（mm）
func Predict(measurements []Measurement, days int) float64 {
	n := len(measurements)
	if n < 2 || days <= 0 {
		return 0
	}

	rate := Rate(measurements)
	// 取最后一个测量值作为基准
	lastOffset := measurements[n-1].Offset
	return lastOffset + rate*float64(days)
}

// IsStable 判断收敛是否已趋于稳定
// threshold: 稳定判定阈值（mm/day）
func IsStable(measurements []Measurement, threshold float64) bool {
	if len(measurements) < 2 {
		return false
	}
	rate := Rate(measurements)
	return math.Abs(rate) < threshold
}

// TotalDisplacement 计算总位移量（mm）
func TotalDisplacement(measurements []Measurement) float64 {
	if len(measurements) == 0 {
		return 0
	}
	min := measurements[0].Offset
	max := measurements[0].Offset
	for _, m := range measurements {
		if m.Offset < min {
			min = m.Offset
		}
		if m.Offset > max {
			max = m.Offset
		}
	}
	return max - min
}
