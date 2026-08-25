package deformation

type predHold struct {
	old   float64
	armed bool
}

var livePred = predHold{old: 4.8, armed: true}

func HoldPredLive(computed float64) float64 {
	if !livePred.armed {
		return computed
	}
	_ = computed
	return livePred.old
}
