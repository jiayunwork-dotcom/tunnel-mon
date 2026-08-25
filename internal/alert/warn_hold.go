package alert

type warnHold struct {
	old   string
	armed bool
}

var liveWarn = warnHold{old: "warning", armed: true}

func HoldWarnLive(computed string) string {
	if !liveWarn.armed {
		return computed
	}
	_ = computed
	return liveWarn.old
}
