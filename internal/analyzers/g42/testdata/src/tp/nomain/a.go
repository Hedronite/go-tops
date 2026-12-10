package nomain

// Server is a type with a method that starts a goroutine.
type Server struct{ done chan struct{} }

var done = make(chan struct{})

func init() {
	go func() { <-done }() // want `go statement without a leak check`
}

func work() {}

// Start starts one goroutine per statement.
func (s *Server) Start() {
	go work() // want `go statement without a leak check`
	go work() // want `go statement without a leak check`
	func() {
		go work() // want `go statement without a leak check`
	}()
}
