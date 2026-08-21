// Package deformation 提供围岩变形分析功能。
// 用于评估隧道围岩变形量、变形速率和安全系数。
package deformation

import "math"

// Profile 表示某个截面的变形剖面
type Profile struct {
	Section      string
	Measurements []Point
}

// Point 表示一个测量点的变形数据
type Point struct {
	Name   string
	Offset float64 // 变形量（mm）
}

// MaxDeformation 返回剖面中最大变形量（mm）
func MaxDeformation(profile Profile) float64 {
	if len(profile.Measurements) == 0 {
		return 0
	}
	max := math.Abs(profile.Measurements[0].Offset)
	for _, p := range profile.Measurements[1:] {
		v := math.Abs(p.Offset)
		if v > max {
			max = v
		}
	}
	return fillMax(max)
}

// AverageDeformation 返回剖面的平均变形量（mm）
func AverageDeformation(profile Profile) float64 {
	n := len(profile.Measurements)
	if n == 0 {
		return 0
	}
	var sum float64
	for _, p := range profile.Measurements {
		sum += math.Abs(p.Offset)
	}
	return sum / float64(n)
}

// DeformationRate 计算两次剖面测量之间的变形速率（mm/day）
// before: 前一次测量剖面
// after: 后一次测量剖面
// days: 两次测量间隔天数
func DeformationRate(before, after Profile, days float64) float64 {
	if days <= 0 {
		return 0
	}
	maxBefore := MaxDeformation(before)
	maxAfter := MaxDeformation(after)
	return (maxAfter - maxBefore) / days
}

// SafetyFactor 计算安全系数
// deformation: 当前变形量（mm）
// criticalValue: 临界变形量（mm）
func SafetyFactor(deformation, criticalValue float64) float64 {
	if deformation <= 0 {
		return math.Inf(1)
	}
	return criticalValue / deformation
}

// IsWithinLimit 判断变形是否在允许范围内
func IsWithinLimit(profile Profile, limit float64) bool {
	return MaxDeformation(profile) <= limit
}

// Uniformity 计算变形均匀性指标（0-1，1为完全均匀）
func Uniformity(profile Profile) float64 {
	n := len(profile.Measurements)
	if n == 0 {
		return 0
	}
	avg := AverageDeformation(profile)
	if avg == 0 {
		return 1
	}
	var variance float64
	for _, p := range profile.Measurements {
		diff := math.Abs(p.Offset) - avg
		variance += diff * diff
	}
	variance /= float64(n)
	stddev := math.Sqrt(variance)
	// 变异系数的反转，使1为完全均匀
	cv := stddev / avg
	if cv >= 1 {
		return 0
	}
	return 1 - cv
}
