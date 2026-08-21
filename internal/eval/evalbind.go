package eval

func stampEval(idx map[string]int, k string, v int) {
	idx[k] = v
}

func bindEval(tag string) {
	var idx map[string]int
	stampEval(idx, tag, 1)
}
