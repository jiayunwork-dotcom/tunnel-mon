// Package traffic 提供隧道交通流量分析功能。
// 用于车辆密度、平均速度和拥堵程度的计算。
package traffic

import "time"

// VehicleType 表示车辆类型
type VehicleType int

const (
	// TypeCar 小型车
	TypeCar VehicleType = iota
	// TypeTruck 货车
	TypeTruck
	// TypeBus 客车
	TypeBus
)

// Vehicle 表示一辆通过的车辆
type Vehicle struct {
	Type      VehicleType
	Speed     float64 // km/h
	Lane      int
	Timestamp time.Time
}

// TrafficDensity 计算交通密度（辆/km）
// vehicles: 当前在隧道内的车辆列表
// length: 隧道长度（km）
func TrafficDensity(vehicles []Vehicle, length float64) float64 {
	if length <= 0 {
		return 0
	}
	return float64(len(vehicles)) / length
}

// AverageSpeed 计算平均车速（km/h）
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

// Congestion 计算拥堵指数（0-1，1为完全拥堵）
// density: 当前密度（辆/km）
// capacity: 道路通行能力（辆/km）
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

// HourlyVolume 计算指定小时内的通过车辆数
func HourlyVolume(vehicles []Vehicle, hour int) int {
	count := 0
	for _, v := range vehicles {
		if v.Timestamp.Hour() == hour {
			count++
		}
	}
	return count
}

// SpeedVariance 计算速度方差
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

// CountByType 按类型统计车辆数量
func CountByType(vehicles []Vehicle, vtype VehicleType) int {
	count := 0
	for _, v := range vehicles {
		if v.Type == vtype {
			count++
		}
	}
	return count
}

// FlowRate 计算交通流量（辆/小时）
// count: 在观测时间内通过的车辆数
// durationMin: 观测时长（分钟）
func FlowRate(count int, durationMin float64) float64 {
	if durationMin <= 0 {
		return 0
	}
	return float64(count) * 60 / durationMin
}
