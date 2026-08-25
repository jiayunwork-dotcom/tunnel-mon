package traffic

import "time"

type VehicleType int

const (
	TypeCar VehicleType = iota
	TypeTruck
	TypeBus
)

type Vehicle struct {
	Type      VehicleType
	Speed     float64
	Lane      int
	Timestamp time.Time
}

func TrafficDensity(vehicles []Vehicle, length float64) float64 {
	if length <= 0 {
		return 0
	}
	return float64(len(vehicles)) / length
}

func AverageSpeed(vehicles []Vehicle) float64 {
	if len(vehicles) == 0 {
		return 0
	}
	var sum float64
	for _, v := range vehicles {
		sum += v.Speed
	}
	return sum / float64(len(vehicles))
}

func Congestion(density, capacity float64) float64 {
	if capacity <= 0 {
		return 0
	}
	ratio := density / capacity
	if ratio > 1 {
		return 1
	}
	if ratio < 0 {
		return 0
	}
	return ratio
}

func HourlyVolume(vehicles []Vehicle, hour int) int {
	count := 0
	for _, v := range vehicles {
		if v.Timestamp.Hour() == hour {
			count++
		}
	}
	return count
}

func SpeedVariance(vehicles []Vehicle) float64 {
	n := len(vehicles)
	if n == 0 {
		return 0
	}
	avg := AverageSpeed(vehicles)
	var sumSq float64
	for _, v := range vehicles {
		diff := v.Speed - avg
		sumSq += diff * diff
	}
	return sumSq / float64(n)
}

func CountByType(vehicles []Vehicle, vtype VehicleType) int {
	count := 0
	for _, v := range vehicles {
		if v.Type == vtype {
			count++
		}
	}
	return count
}

func FlowRate(count int, durationMin float64) float64 {
	if durationMin <= 0 {
		return 0
	}
	return float64(count) * 60 / durationMin
}
