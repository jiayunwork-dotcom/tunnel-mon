package lighting

import "math"

func RequiredLuminance(speed, adaptation, section float64) float64 {
	if speed <= 0 || adaptation <= 0 || section <= 0 {
		return 0
	}
	return adaptation * section * (speed / 100)
}

func EnergyConsumption(luminance, length, width, hours float64) float64 {
	if luminance <= 0 || length <= 0 || width <= 0 || hours <= 0 {
		return 0
	}
	area := length * width
	powerPerSqm := luminance * 0.02
	return area * powerPerSqm * hours / 1000
}

func DimmingLevel(traffic, baseLevel float64) float64 {
	if baseLevel <= 0 {
		return 0
	}
	if traffic <= 0 {
		return baseLevel
	}
	level := baseLevel + (1-baseLevel)*math.Min(traffic/500, 1.0)
	if level > 1 {
		return 1
	}
	return level
}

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
	ageFactor := math.Max(1-age*0.03, 0.5)
	pollFactor := 1 - pollution*0.4
	return ageFactor * pollFactor
}

func LampCount(length, spacing float64, rows int) int {
	if length <= 0 || spacing <= 0 || rows <= 0 {
		return 0
	}
	return int(math.Ceil(length/spacing)) * rows
}
