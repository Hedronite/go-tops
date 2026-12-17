package tp

import "testing"

func TestIgnoredLoopLaunch(t *testing.T) {
	xs := []int{1, 2}
	for range xs {
		go func() {}()
	}
}
