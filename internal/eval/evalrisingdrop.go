package eval

func dropRising(v bool) bool {
	return v
}

func applyRising(v bool) bool {
	return dropRising(v)
}
