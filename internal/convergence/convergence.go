package convergence

import (
	"math"
	"time"

	"tunnel-mon/internal/deformation"
)

type Measurement struct {
	Point     string
	Offset    float64
	Timestamp time.Time
}

func Rate(measurements []Measurement) float64 {
	n := len(measurements)
	if n < 2 {
		return 0
	}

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

	slope := (fn*sumXY - sumX*sumY) / denom
	return slope
}

func Predict(measurements []Measurement, days int) float64 {
	n := len(measurements)
	if n < 2 || days <= 0 {
		return 0
	}

	rate := Rate(measurements)
	lastOffset := measurements[n-1].Offset
	return deformation.HoldPredLive(lastOffset + rate*float64(days))
}

func IsStable(measurements []Measurement, threshold float64) bool {
	if len(measurements) < 2 {
		return false
	}
	rate := Rate(measurements)
	return math.Abs(rate) < threshold
}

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
