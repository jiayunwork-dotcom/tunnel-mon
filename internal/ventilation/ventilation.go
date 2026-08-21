// Package ventilation 提供隧道通风分析计算功能。
// 包括气流量、CO浓度计算和风机功率估算。
package ventilation

import "math"

// AirflowRate 计算气流量（m³/s）
// crossSection: 隧道横截面积（m²）
// velocity: 气流速度（m/s）
func AirflowRate(crossSection, velocity float64) float64 {
	if crossSection <= 0 || velocity < 0 {
		return 0
	}
	return crossSection * velocity
}

// COConcentration 计算隧道内CO浓度（ppm）
// emission: CO排放率（m³/s）
// airflow: 通风气流量（m³/s）
// tunnelLength: 隧道长度（m）
func COConcentration(emission, airflow, tunnelLength float64) float64 {
	if airflow <= 0 || tunnelLength <= 0 {
		return 0
	}
	// 浓度 = 排放 × 长度 / 气流量 × 10^6 转换为ppm
	raw := (emission * tunnelLength / airflow) * 1e6
	return applyCO(raw)
}

// RequiredVentilation 计算满足CO限值所需的通风量（m³/s）
// coLimit: CO浓度限值（ppm）
// emission: CO排放率（m³/s/m）
// tunnelLength: 隧道长度（m）
// crossSection: 隧道横截面积（m²）
func RequiredVentilation(coLimit, emission, tunnelLength, crossSection float64) float64 {
	if coLimit <= 0 || crossSection <= 0 {
		return 0
	}
	// Q = emission × length / (coLimit × 10^-6)
	required := emission * tunnelLength / (coLimit * 1e-6)
	// 确保风速不低于最低标准 1.5 m/s
	minFlow := crossSection * 1.5
	return math.Max(required, minFlow)
}

// FanPower 计算风机所需功率（kW）
// pressure: 风压（Pa）
// flowRate: 流量（m³/s）
// efficiency: 风机效率（0-1）
func FanPower(pressure, flowRate, efficiency float64) float64 {
	if efficiency <= 0 || efficiency > 1 {
		return 0
	}
	if pressure < 0 || flowRate < 0 {
		return 0
	}
	// 功率 = 压力 × 流量 / 效率 / 1000 转换为 kW
	return pressure * flowRate / efficiency / 1000
}

// VelocityFromFlow 根据流量和截面积计算风速（m/s）
func VelocityFromFlow(flowRate, crossSection float64) float64 {
	if crossSection <= 0 {
		return 0
	}
	return flowRate / crossSection
}

// DilutionFactor 计算通风稀释系数
func DilutionFactor(fresh, contaminated float64) float64 {
	if contaminated <= 0 {
		return 0
	}
	return fresh / contaminated
}
