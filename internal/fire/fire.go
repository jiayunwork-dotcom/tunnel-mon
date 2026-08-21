// Package fire 提供隧道火灾检测与应急响应功能。
// 包括热释放率计算、疏散时间估算和烟雾扩散分析。
package fire

import (
	"fmt"
	"math"
)

// DetectorType 表示探测器类型
type DetectorType int

const (
	// TypeHeat 热感探测器
	TypeHeat DetectorType = iota
	// TypeSmoke 烟感探测器
	TypeSmoke
	// TypeFlame 火焰探测器
	TypeFlame
	// TypeLinear 线型感温探测器
	TypeLinear
)

// Detector 表示一个火灾探测器
type Detector struct {
	ID       string
	Location float64 // 里程桩号（m）
	Type     DetectorType
}

// HeatReleaseRate 估算热释放率（MW）
// temp: 当前检测温度（°C）
// ambient: 环境温度（°C）
func HeatReleaseRate(temp, ambient float64) float64 {
	diff := temp - ambient
	if diff <= 0 {
		return 0
	}
	// 简化经验公式：Q ∝ ΔT^1.5 / 1000
	return math.Pow(diff, 1.5) / 1000
}

// EvacuationTime 估算疏散时间（秒）
// length: 疏散距离（m）
// speed: 人员步行速度（m/s），通常1.0-1.5
// population: 疏散人数
func EvacuationTime(length, speed, population float64) float64 {
	if length <= 0 || speed <= 0 {
		return 0
	}
	// 行走时间 + 人群延迟（每100人增加60秒）
	walkTime := length / speed
	crowdDelay := (population / 100) * 60
	return walkTime + crowdDelay
}

// SmokeSpread 估算烟雾扩散距离（m）
// velocity: 烟雾流动速度（m/s）
// timeSeconds: 时间（s）
func SmokeSpread(velocity, timeSeconds float64) float64 {
	if velocity <= 0 || timeSeconds <= 0 {
		return 0
	}
	return velocity * timeSeconds
}

// ResponsePlan 根据探测器位置和火灾位置生成应急响应计划
func ResponsePlan(detectors []Detector, fireLocation float64) []string {
	var plan []string

	// 启动通风
	plan = append(plan, "启动应急通风系统")

	// 确定最近的探测器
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

	// 交通管制
	plan = append(plan, "关闭隧道入口交通信号")
	plan = append(plan, "启动疏散广播")
	plan = append(plan, "通知消防救援部门")

	return plan
}

// CriticalVelocity 计算防止烟气回流的临界风速（m/s）
// heatRelease: 热释放率（MW）
// height: 隧道高度（m）
// width: 隧道宽度（m）
func CriticalVelocity(heatRelease, height, width float64) float64 {
	if heatRelease <= 0 || height <= 0 || width <= 0 {
		return 0
	}
	area := height * width
	// 简化Thomas公式
	return 0.606 * math.Pow(heatRelease*1000/(1.2*1005*293*area), 1.0/3.0) * math.Sqrt(height)
}
