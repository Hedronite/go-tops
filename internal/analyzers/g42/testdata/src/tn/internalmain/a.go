package internalmain

// Start starts one goroutine.
func Start(done chan struct{}) {
	go func() { close(done) }()
}
