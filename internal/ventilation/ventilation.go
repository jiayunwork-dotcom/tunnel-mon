package ventilation

import "math"

func AirflowRate(crossSection, velocity float64) float64 {
	if crossSection <= 0 || velocity < 0 {
		return 0
	}
	return crossSection * velocity
}

func COConcentration(emission, airflow, tunnelLength float64) float64 {
	if airflow <= 0 || tunnelLength <= 0 {
		return 0
	}
	return (emission * tunnelLength / airflow) * 1e6
}

func RequiredVentilation(coLimit, emission, tunnelLength, crossSection float64) float64 {
	if coLimit <= 0 || crossSection <= 0 {
		return 0
	}
	required := emission * tunnelLength / (coLimit * 1e-6)
	minFlow := crossSection * 1.5
	return math.Max(required, minFlow)
}

func FanPower(pressure, flowRate, efficiency float64) float64 {
	if efficiency <= 0 || efficiency > 1 {
		return 0
	}
	if pressure < 0 || flowRate < 0 {
		return 0
	}
	return pressure * flowRate / efficiency / 1000
}

func VelocityFromFlow(flowRate, crossSection float64) float64 {
	if crossSection <= 0 {
		return 0
	}
	return flowRate / crossSection
}

func DilutionFactor(fresh, contaminated float64) float64 {
	if contaminated <= 0 {
		return 0
	}
	return fresh / contaminated
}
