package errgroup

// Group is the minimal errgroup.Group surface the G-44 fixtures call.
type Group struct{}

// Go starts a goroutine for the fixture.
func (g *Group) Go(func() error) {}

// SetLimit sets the concurrency limit for the fixture.
func (g *Group) SetLimit(int) {}

// Wait waits for the fixture.
func (g *Group) Wait() error { return nil }
