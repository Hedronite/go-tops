package errgroup

type Group struct{}

func (g *Group) Go(f func() error) { go func() { _ = f() }() }

func (g *Group) Wait() error { return nil }
