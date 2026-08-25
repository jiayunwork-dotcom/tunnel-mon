package gas

import (
	"math"
	"time"
)

type GasReading struct {
	Gas           string
	Concentration float64
	Location      string
	Timestamp     time.Time
}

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

func IsAboveLimit(reading GasReading) bool {
	limit, ok := limits[reading.Gas]
	if !ok {
		return false
	}
	return reading.Concentration > limit.Warning
}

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
	return slope, intercept
}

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
