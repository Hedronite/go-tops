package lints

import "slices"

func g47good() {
	s := []int{1, 2, 3}
	for range 3 {
		_ = slices.Clip(s)
	}
	_ = new(int)
}
