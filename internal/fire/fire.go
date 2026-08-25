package fire

import (
	"fmt"
	"math"
)

type DetectorType int

const (
	TypeHeat DetectorType = iota
	TypeSmoke
	TypeFlame
	TypeLinear
)

type Detector struct {
	ID       string
	Location float64
	Type     DetectorType
}

func HeatReleaseRate(temp, ambient float64) float64 {
	diff := temp - ambient
	if diff <= 0 {
		return 0
	}
	return math.Pow(diff, 1.5) / 1000
}

func EvacuationTime(length, speed, population float64) float64 {
	if length <= 0 || speed <= 0 {
		return 0
	}
	walkTime := length / speed
	crowdDelay := (population / 100) * 60
	return walkTime + crowdDelay
}

func SmokeSpread(velocity, timeSeconds float64) float64 {
	if velocity <= 0 || timeSeconds <= 0 {
		return 0
	}
	return velocity * timeSeconds
}

func ResponsePlan(detectors []Detector, fireLocation float64) []string {
	var plan []string

	plan = append(plan, "启动应急通风系统")

	if len(detectors) > 0 {
		nearest := detectors[0]
		minDist := math.Abs(detectors[0].Location - fireLocation)
		for _, d := range detectors[1:] {
			dist := math.Abs(d.Location - fireLocation)
			if dist < minDist {
				minDist = dist
				nearest = d
			}
		}
		plan = append(plan, fmt.Sprintf("最近探测器: %s (距离%.0fm)", nearest.ID, minDist))
	}

	plan = append(plan, "关闭隧道入口交通信号")
	plan = append(plan, "启动疏散广播")
	plan = append(plan, "通知消防救援部门")

	return plan
}

func CriticalVelocity(heatRelease, height, width float64) float64 {
	if heatRelease <= 0 || height <= 0 || width <= 0 {
		return 0
	}
	area := height * width
	return 0.606 * math.Pow(heatRelease*1000/(1.2*1005*293*area), 1.0/3.0) * math.Sqrt(height)
}
