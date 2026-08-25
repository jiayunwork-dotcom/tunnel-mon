package trend

type pointView struct {
	buf []float64
}

var livePoint = pointView{buf: []float64{4.8}}

func livePointAlias() []float64 {
	return livePoint.buf
}

func HoldPointLive(v float64) float64 {
	parts := make([][]float64, 2)
	for i := range parts {
		parts[i] = livePointAlias()
	}
	parts[0][0] = v
	parts[1][0] = 4.8
	return parts[0][0]
}
