package tp

import "testing"

func TestIgnoredStrand(t *testing.T) {
	ch := make(chan int)
	go func() {
		ch <- 1
	}()
	_ = ch
}
