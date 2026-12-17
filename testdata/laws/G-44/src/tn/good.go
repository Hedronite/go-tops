package tn

import (
	"runtime"
	"sync"
)

func workers(xs []int) {
	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for _, x := range xs {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			_ = x
		})
	}
	wg.Wait()
}

func fixedPool() {
	for range 2 {
		go func() {}()
	}
}
