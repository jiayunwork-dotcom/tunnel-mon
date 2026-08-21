// Package geo 提供地质条件分析功能。
// 包括围岩分类（RMR/Q系统简化）和支护压力计算。
package geo

import "math"

// RockClass 表示围岩等级（I-V级）
type RockClass int

const (
	// ClassI 坚硬完整岩体
	ClassI RockClass = iota + 1
	// ClassII 较坚硬较完整岩体
	ClassII
	// ClassIII 较软较破碎岩体
	ClassIII
	// ClassIV 软弱破碎岩体
	ClassIV
	// ClassV 极软极破碎岩体
	ClassV
)

// String 返回围岩等级的中文描述
func (c RockClass) String() string {
	switch c {
	case ClassI:
		return "I级（坚硬完整）"
	case ClassII:
		return "II级（较坚硬）"
	case ClassIII:
		return "III级（较软）"
	case ClassIV:
		return "IV级（软弱）"
	case ClassV:
		return "V级（极软）"
	default:
		return "未知等级"
	}
}

// Classify 根据简化指标对围岩进行分类
// rqd: 岩石质量指标 (0-100)
// jointSpacing: 节理间距 (m)
// condition: 节理面状态系数 (0-1，1为最好)
func Classify(rqd, jointSpacing, condition float64) RockClass {
	// 简化评分系统
	score := rqd*0.4 + jointSpacing*20*0.3 + condition*100*0.3

	switch {
	case score >= 80:
		return ClassI
	case score >= 60:
		return ClassII
	case score >= 40:
		return ClassIII
	case score >= 20:
		return ClassIV
	default:
		return ClassV
	}
}

// SupportPressure 计算所需支护压力（kPa）
// class: 围岩等级
// depth: 隧道埋深（m）
// unitWeight: 围岩容重（kN/m³）
func SupportPressure(class RockClass, depth, unitWeight float64) float64 {
	if depth <= 0 || unitWeight <= 0 {
		return 0
	}
	// 简化松散荷载法，系数随围岩等级递增
	var factor float64
	switch class {
	case ClassI:
		factor = 0.0
	case ClassII:
		factor = 0.1
	case ClassIII:
		factor = 0.2
	case ClassIV:
		factor = 0.4
	case ClassV:
		factor = 0.6
	default:
		factor = 0.5
	}
	return factor * unitWeight * depth
}

// StandUpTime 估算围岩自稳时间（小时）
// class: 围岩等级
// span: 开挖跨度（m）
func StandUpTime(class RockClass, span float64) float64 {
	if span <= 0 {
		return 0
	}
	// 不同等级的基础自稳时间参数
	var baseTime float64
	switch class {
	case ClassI:
		baseTime = 10000
	case ClassII:
		baseTime = 1000
	case ClassIII:
		baseTime = 100
	case ClassIV:
		baseTime = 10
	case ClassV:
		baseTime = 1
	default:
		baseTime = 1
	}
	// 跨度越大，自稳时间越短
	return baseTime / math.Sqrt(span)
}
