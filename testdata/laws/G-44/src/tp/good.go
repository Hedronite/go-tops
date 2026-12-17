package tp

import (
	"context"
	"runtime"
	"sync"

	"golang.org/x/sync/errgroup"
)

type customLauncher struct{}

func (customLauncher) Go(func()) {}

type groupHolder struct{ g errgroup.Group }

type acquireStub struct{}

func (*acquireStub) Acquire(context.Context, int) error { return nil }

const workers = 4

func goodConstant() {
	for i := 0; i < workers; i++ {
		go func() {}()
	}
}

func goodLiteral() {
	for i := 0; i < 4; i++ {
		go func() {}()
	}
}

func goodLocalConstant() {
	n := 3
	for range n {
		go func() {}()
	}
}

func goodNumCPU() {
	for i := 0; i < runtime.NumCPU(); i++ {
		go func() {}()
	}
}

func goodGOMAXPROCS() {
	for range runtime.GOMAXPROCS(0) {
		go func() {}()
	}
}

func goodCountdown() {
	for i := 3; i > 0; i-- {
		go func() {}()
	}
}

func goodNestedFixed() {
	for i := 0; i < 2; i++ {
		for j := 0; j < 3; j++ {
			go func() {}()
		}
	}
}

func goodSemaphoreSend(xs []int) {
	sem := make(chan struct{}, 4)
	for _, x := range xs {
		sem <- struct{}{}
		go func(v int) {
			defer func() { <-sem }()
			_ = v
		}(x)
	}
}

func goodSemaphoreSelect(xs []int) {
	slots := make(chan struct{}, 4)
	for _, x := range xs {
		select {
		case slots <- struct{}{}:
		}
		go func(v int) {
			defer func() { <-slots }()
			_ = v
		}(x)
	}
}

func goodSemaphoreRecv(xs []int) {
	tokens := make(chan struct{}, 2)
	tokens <- struct{}{}
	tokens <- struct{}{}
	for range xs {
		<-tokens
		go func() { tokens <- struct{}{} }()
	}
}

func goodSetLimit(xs []int) {
	var g errgroup.Group
	g.SetLimit(4)
	for _, x := range xs {
		g.Go(func() error { return nil })
		_ = x
	}
	_ = g.Wait()
}

func goodAck(xs []int) {
	for range xs {
		//tops:ack G-44 bounded by caller context and the deferred wait
		go func() {}()
	}
}

func goodWaitGroupGo(xs []int) {
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Go(func() {})
	}
	wg.Wait()
	_ = xs
}

func goodSemaphoreHelper(xs []int) {
	sem := make(chan struct{}, 2)
	acquire := func(ctx context.Context, ch chan struct{}) bool {
		select {
		case ch <- struct{}{}:
			return ctx.Err() == nil
		default:
			return false
		}
	}
	for _, x := range xs {
		if !acquire(context.Background(), sem) {
			continue
		}
		go func(v int) {
			defer func() { <-sem }()
			_ = v
		}(x)
	}
}

func goodWorkerParam(workers int, xs []int) {
	for i := 0; i < workers; i++ {
		go func() {}()
	}
	_ = xs
}

type poolConfig struct{ Concurrency int }

func goodConfigCap(cfg poolConfig, xs []int) {
	for i := 0; i < min(cfg.Concurrency, len(xs)); i++ {
		go func() {}()
	}
}

func goodLocalConst() {
	const localWorkers = 2
	for i := 0; i < localWorkers; i++ {
		go func() {}()
	}
}

func goodMinRuntime(xs []int) {
	for range min(runtime.NumCPU(), len(xs)) {
		go func() {}()
	}
}

func goodMinConst(xs []int) {
	for range min(2, len(xs)) {
		go func() {}()
	}
}

func goodMinVar(xs []int) {
	n := 2
	for range min(n, len(xs)) {
		go func() {}()
	}
}

func goodClosure() func() {
	return func() {
		for i := 0; i < 3; i++ {
			go func() {}()
		}
	}
}

func goodSelectorSetLimit(xs []int) {
	h := &groupHolder{}
	h.g.SetLimit(2)
	for range xs {
		h.g.Go(func() error { return nil })
	}
	_ = h.g.Wait()
}

func goodAckSameLine(xs []int) {
	for range xs {
		go func() {}() //tops:ack G-44 same line ack with enough words
	}
}

func goodCustomGo(xs []int) {
	var l customLauncher
	for range xs {
		l.Go(func() {})
	}
}

func goodAcquireMethod(xs []int) {
	var sem acquireStub
	for range xs {
		_ = sem.Acquire(context.Background(), 1)
		go func() {}()
	}
}

func goodReassignBound(xs []int) {
	workers := 2
	workers = runtime.NumCPU()
	for i := 0; i < workers; i++ {
		go func() {}()
	}
	_ = xs
}

func goodReversedComparison() {
	for i := 0; 2 > i; i++ {
		go func() {}()
	}
}
