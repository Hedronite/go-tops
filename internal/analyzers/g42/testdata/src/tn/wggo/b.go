package wggo

import "golang.org/x/sync/errgroup"

func StartGroup() {
	var g errgroup.Group
	g.Go(func() error { return nil }) // want `go statement without a leak check`
	_ = g.Wait()
}
