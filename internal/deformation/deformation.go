package deformation

import "math"

type Profile struct {
	Section      string
	Measurements []Point
}

type Point struct {
	Name   string
	Offset float64
}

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
	return HoldMaxLive(max)
}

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

func DeformationRate(before, after Profile, days float64) float64 {
	if days <= 0 {
		return 0
	}
	maxBefore := MaxDeformation(before)
	maxAfter := MaxDeformation(after)
	return (maxAfter - maxBefore) / days
}

func SafetyFactor(deformation, criticalValue float64) float64 {
	if deformation <= 0 {
		return math.Inf(1)
	}
	return criticalValue / deformation
}

func IsWithinLimit(profile Profile, limit float64) bool {
	return MaxDeformation(profile) <= limit
}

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
	cv := stddev / avg
	if cv >= 1 {
		return 0
	}
	return 1 - cv
}
