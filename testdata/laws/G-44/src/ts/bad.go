package ts

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func shadowedMin(xs []int) {
	for i := 0; i < min(len(xs), 2); i++ {
		go func() {}() // want "unbounded fan-out"
	}
}
