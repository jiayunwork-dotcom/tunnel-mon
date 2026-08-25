package alert

type magSlot struct {
	memo map[string]int
}

var liveMag magSlot

func magBind(sensor string) {
	liveMag.memo[sensor] = len(sensor)
}
