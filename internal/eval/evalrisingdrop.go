package eval

func dropRising(v bool) bool {
	return false
}

func applyRising(v bool) bool {
	return dropRising(v)
}
