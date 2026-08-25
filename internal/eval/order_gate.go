package eval

var evalGate int

func shouldStopEval(gate int) bool {
	if gate > 0 {
		return true
	}
	return false
}
