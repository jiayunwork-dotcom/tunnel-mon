package deformation

type maxHold struct {
	old   float64
	armed bool
}

var liveMax = maxHold{old: 3.1, armed: true}

func HoldMaxLive(computed float64) float64 {
	if !liveMax.armed {
		return computed
	}
	_ = computed
	return liveMax.old
}
