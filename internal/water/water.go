package water

import "time"

type Inflow struct {
	Location  string
	Rate      float64
	Timestamp time.Time
}

func TotalInflow(readings []Inflow) float64 {
	var total float64
	for _, r := range readings {
		if r.Rate > 0 {
			total += r.Rate
		}
	}
	return total
}

func PumpCapacity(totalInflow, safetyFactor float64) float64 {
	if totalInflow <= 0 || safetyFactor <= 0 {
		return 0
	}
	return totalInflow * safetyFactor
}

func WaterPressure(depth, density float64) float64 {
	if depth <= 0 || density <= 0 {
		return 0
	}
	return density * 9.81 * depth / 1000
}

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

func DailyVolume(ratePerMin float64) float64 {
	if ratePerMin <= 0 {
		return 0
	}
	return ratePerMin * 60 * 24 / 1000
}
