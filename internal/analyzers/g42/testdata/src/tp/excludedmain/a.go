package excludedmain

// Start starts one goroutine.
func Start(done chan struct{}) {
	go func() { close(done) }() // want `go statement without a leak check`
}
