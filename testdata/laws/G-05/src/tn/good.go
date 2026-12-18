package tn

import "context"

func goodBufferedLiteral() {
	ch := make(chan int, 1)
	go func() {
		ch <- 1
	}()
	_ = ch
}

const bufferCap = 1

func goodBufferedConst() {
	ch := make(chan int, bufferCap)
	go func() {
		ch <- 2
	}()
	_ = ch
}

func goodBufferedDynamic(n int) {
	ch := make(chan int, n)
	go func() {
		ch <- 3
	}()
	_ = ch
}

type box struct{ ch chan int }

func goodBufferedStruct() {
	b := box{ch: make(chan int, 1)}
	go func() {
		b.ch <- 4
	}()
	_ = b
}

func goodSelectCtxDone(ctx context.Context) {
	ch := make(chan int)
	go func() {
		select {
		case ch <- 5:
		case <-ctx.Done():
		}
	}()
	_ = ch
}

func goodSelectNamedDone() {
	ch := make(chan int)
	done := make(chan struct{})
	stop := make(chan struct{})
	quit := make(chan struct{})
	cancel := make(chan struct{})
	shutdown := make(chan struct{})
	go func() {
		select {
		case ch <- 6:
		case <-done:
		}
		select {
		case ch <- 7:
		case <-stop:
		}
		select {
		case ch <- 8:
		case <-quit:
		}
		select {
		case ch <- 9:
		case <-cancel:
		}
		select {
		case ch <- 10:
		case <-shutdown:
		}
	}()
	_ = ch
	_ = done
	_ = stop
	_ = quit
	_ = cancel
	_ = shutdown
}

type holder struct{ done, stop chan struct{} }

func goodSelectFieldDone(h holder) {
	ch := make(chan int)
	go func() {
		select {
		case ch <- 11:
		case <-h.done:
		}
		select {
		case ch <- 12:
		case <-h.stop:
		}
	}()
	_ = ch
}

func goodSelectAssignRecv() {
	ch := make(chan int)
	done := make(chan struct{})
	go func() {
		select {
		case ch <- 13:
		case _, ok := <-done:
			_ = ok
		}
	}()
	_ = ch
	_ = done
}

func goodSelectDefault() {
	ch := make(chan int)
	go func() {
		select {
		case ch <- 14:
		default:
		}
	}()
	_ = ch
}

func goodCloseOnly() {
	ch := make(chan int)
	go func() {
		close(ch)
	}()
	_ = ch
}

func goodAck() {
	ch := make(chan int)
	go func() {
		ch <- 15 //tops:ack G-05 deliberate single-receiver handoff before return
	}()
	_ = ch
}

func goodAckPreviousLine() {
	ch := make(chan int)
	go func() {
		//tops:ack G-05 closing handshake always has live receiver
		ch <- 16
	}()
	_ = ch
}

func sendSaved(ch chan int) { ch <- 1 }

func goodNamedGo() {
	ch := make(chan int)
	go sendSaved(ch)
	_ = ch
}

func pair() (chan int, chan int) { return make(chan int), make(chan int) }

func goodUnknownPair() {
	a, b := pair()
	go func() {
		a <- 17
		b <- 18
	}()
	_ = a
	_ = b
}

func goodUnknownVarSpec() {
	var a, b = pair()
	go func() {
		a <- 19
		b <- 20
	}()
	_ = a
	_ = b
}

func goodMixedReassignment() {
	ch := make(chan int)
	ch = make(chan int, 1)
	go func() {
		ch <- 21
	}()
	_ = ch
}

func goodClosureParamBuffered() {
	ch := make(chan int, 1)
	go func(c chan int) {
		c <- 22
	}(ch)
	_ = ch
}
