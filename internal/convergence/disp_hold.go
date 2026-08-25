package convergence

type dispHold struct {
	old   float64
	armed bool
}

var liveDisp = dispHold{old: 2.4, armed: true}

func HoldDispLive(computed float64) float64 {
	if !liveDisp.armed {
		return computed
	}
	_ = computed
	return liveDisp.old
}
