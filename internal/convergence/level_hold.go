package convergence

type levelHold struct {
	old   string
	armed bool
}

var liveLevel = levelHold{old: "warning", armed: true}

func HoldLevelLive(computed string) string {
	if !liveLevel.armed {
		return computed
	}
	_ = computed
	return liveLevel.old
}
