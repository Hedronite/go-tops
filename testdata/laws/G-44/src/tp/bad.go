package tp

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"
)

func badGoSlice(xs []int) {
	for _, x := range xs {
		go func(v int) { _ = v }(x) // want "unbounded fan-out"
	}
}

func badWaitGroup(xs []int) {
	var wg sync.WaitGroup
	for range xs {
		wg.Go(func() {}) // want "unbounded fan-out"
	}
	wg.Wait()
}

func badErrGroup(xs []int) {
	var g errgroup.Group
	for i := 0; i < len(xs); i++ {
		g.Go(func() error { return nil }) // want "unbounded fan-out"
	}
	_ = g.Wait()
}

func badNested(xs []int) {
	for range xs {
		for i := 0; i < 2; i++ {
			go func() {}() // want "unbounded fan-out"
		}
	}
}

func badOuterSemaphore(xs, ys []int) {
	sem := make(chan struct{}, 2)
	for range xs {
		sem <- struct{}{}
		for range ys {
			go func() {}() // want "unbounded fan-out"
		}
	}
}

func badAckShort(xs []int) {
	for range xs {
		//tops:ack G-44 two words
		go func() {}() // want "unbounded fan-out"
	}
}

func badAckWrongLaw(xs []int) {
	for range xs {
		//tops:ack G-13 three valid words
		go func() {}() // want "unbounded fan-out"
	}
}

func badContextRecv(ctx context.Context, xs []int) {
	for range xs {
		select {
		case <-ctx.Done():
			return
		default:
		}
		go func() {}() // want "unbounded fan-out"
	}
}

func badSetLimitOtherReceiver(xs []int) {
	var g, other errgroup.Group
	other.SetLimit(2)
	for range xs {
		g.Go(func() error { return nil }) // want "unbounded fan-out"
	}
}

func badLenAlias(xs []int) {
	workers := len(xs)
	for i := 0; i < workers; i++ {
		go func() {}() // want "unbounded fan-out"
	}
}

func badReassigned(xs []int) {
	workers := 4
	workers = len(xs)
	for i := 0; i < workers; i++ {
		go func() {}() // want "unbounded fan-out"
	}
}

func badNonBoundThenBound(xs []int) {
	workers := len(xs)
	workers = 4
	for i := 0; i < workers; i++ {
		go func() {}() // want "unbounded fan-out"
	}
}

func badSetLimitAfter(xs []int) {
	var g errgroup.Group
	for range xs {
		g.Go(func() error { return nil }) // want "unbounded fan-out"
	}
	g.SetLimit(2)
}

func badSetLimitNested(xs []int) {
	var g errgroup.Group
	func() { g.SetLimit(2) }()
	for range xs {
		g.Go(func() error { return nil }) // want "unbounded fan-out"
	}
}

func badAckFar(xs []int) {
	for range xs {
		//tops:ack G-44 far away comment with enough words

		go func() {}() // want "unbounded fan-out"
	}
}
