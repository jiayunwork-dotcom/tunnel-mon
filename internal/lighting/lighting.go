// Package lighting 提供隧道照明管理功能。
// 包括照度计算、能耗评估和调光控制。
package lighting

import "math"

// RequiredLuminance 计算所需照度（cd/m²）
// speed: 设计速度（km/h）
// adaptation: 外部适应亮度（cd/m²）
// section: 隧道区段系数（入口段>过渡段>基本段）
func RequiredLuminance(speed, adaptation, section float64) float64 {
	if speed <= 0 || adaptation <= 0 || section <= 0 {
		return 0
	}
	// 简化公式：L = adaptation × section × (speed/100)
	return adaptation * section * (speed / 100)
}

// EnergyConsumption 计算照明能耗（kWh/day）
// luminance: 照度（cd/m²）
// length: 隧道长度（m）
// width: 隧道宽度（m）
// hours: 每日照明时长（h）
func EnergyConsumption(luminance, length, width, hours float64) float64 {
	if luminance <= 0 || length <= 0 || width <= 0 || hours <= 0 {
		return 0
	}
	// 面积 × 照度 × 每平方米功率系数 × 时间 / 1000 转 kWh
	area := length * width
	powerPerSqm := luminance * 0.02 // 简化的功率密度系数
	return area * powerPerSqm * hours / 1000
}

// DimmingLevel 根据交通量计算调光比例（0-1）
// traffic: 当前交通量（辆/小时）
// baseLevel: 基础亮度比例
func DimmingLevel(traffic, baseLevel float64) float64 {
	if baseLevel <= 0 {
		return 0
	}
	if traffic <= 0 {
		return baseLevel
	}
	// 随交通量增加，亮度逐步上升到全亮
	level := baseLevel + (1-baseLevel)*math.Min(traffic/500, 1.0)
	if level > 1 {
		return 1
	}
	return level
}

// MaintenanceFactor 计算照明维护系数（0-1）
// age: 灯具使用年限（年）
// pollution: 污染程度（0-1，1为最脏）
func MaintenanceFactor(age, pollution float64) float64 {
	if age < 0 {
		age = 0
	}
	if pollution < 0 {
		pollution = 0
	}
	if pollution > 1 {
		pollution = 1
	}
	// 年衰减3%，污染影响最大40%
	ageFactor := math.Max(1-age*0.03, 0.5)
	pollFactor := 1 - pollution*0.4
	return ageFactor * pollFactor
}

// LampCount 计算所需灯具数量
// length: 隧道长度（m）
// spacing: 灯具间距（m）
// rows: 灯具排数
func LampCount(length, spacing float64, rows int) int {
	if length <= 0 || spacing <= 0 || rows <= 0 {
		return 0
	}
	return int(math.Ceil(length/spacing)) * rows
}
