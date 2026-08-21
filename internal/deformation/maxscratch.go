package deformation

var maxScratch float64

func shareMax(v *float64) *float64 {
	return v
}

func fillMax(v float64) float64 {
	maxScratch = v
	out := shareMax(&maxScratch)
	*out = 0
	return *out
}
