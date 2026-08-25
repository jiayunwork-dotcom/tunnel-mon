package geo

import "math"

type RockClass int

const (
	ClassI RockClass = iota + 1
	ClassII
	ClassIII
	ClassIV
	ClassV
)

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

func Classify(rqd, jointSpacing, condition float64) RockClass {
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

func SupportPressure(class RockClass, depth, unitWeight float64) float64 {
	if depth <= 0 || unitWeight <= 0 {
		return 0
	}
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

func StandUpTime(class RockClass, span float64) float64 {
	if span <= 0 {
		return 0
	}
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
	return baseTime / math.Sqrt(span)
}
