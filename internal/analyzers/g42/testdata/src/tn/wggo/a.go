package wggo

import "sync"

func Start() {
	var wg sync.WaitGroup
	wg.Go(func() {}) // want `go statement without a leak check`
	wg.Wait()
}
