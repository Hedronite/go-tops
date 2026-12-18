package tp

const zeroCap = 0

func badUnbufferedBare() {
	ch := make(chan int)
	go func() {
		ch <- 1 // want "unbuffered channel send in goroutine"
	}()
	_ = ch
}

func badCapZeroLiteral() {
	ch := make(chan int, 0)
	go func() {
		ch <- 2 // want "unbuffered channel send in goroutine"
	}()
	_ = ch
}

func badCapConstZero() {
	ch := make(chan int, zeroCap)
	go func() {
		ch <- 3 // want "unbuffered channel send in goroutine"
	}()
	_ = ch
}

func badCapConstantExpr() {
	ch := make(chan int, 1-1)
	go func() {
		ch <- 4 // want "unbuffered channel send in goroutine"
	}()
	_ = ch
}

func badVarAssigned() {
	var ch chan int
	ch = make(chan int)
	go func() {
		ch <- 5 // want "unbuffered channel send in goroutine"
	}()
	_ = ch
}

func badAlias() {
	ch := make(chan int)
	alias := ch
	go func() {
		alias <- 6 // want "unbuffered channel send in goroutine"
	}()
	_ = ch
	_ = alias
}

type box struct{ ch chan int }

func badStructLiteral() {
	b := box{ch: make(chan int)}
	go func() {
		b.ch <- 7 // want "unbuffered channel send in goroutine"
	}()
	_ = b
}

func badStructPositional() {
	b := box{make(chan int)}
	go func() {
		b.ch <- 8 // want "unbuffered channel send in goroutine"
	}()
	_ = b
}

func badStructPointer() {
	b := &box{ch: make(chan int)}
	go func() {
		b.ch <- 9 // want "unbuffered channel send in goroutine"
	}()
	_ = b
}

func badStructFieldAssign() {
	var b box
	b.ch = make(chan int)
	go func() {
		b.ch <- 10 // want "unbuffered channel send in goroutine"
	}()
	_ = b
}

func badFieldAlias() {
	b := box{ch: make(chan int)}
	alias := b.ch
	go func() {
		alias <- 11 // want "unbuffered channel send in goroutine"
	}()
	_ = b
	_ = alias
}

func badSelectNoGuard(other chan int) {
	ch := make(chan int)
	go func() {
		select {
		case ch <- 12: // want "unbuffered channel send in goroutine"
		case <-other:
		}
	}()
	_ = ch
}

func badNearestSelect(done chan struct{}, other chan int) {
	ch := make(chan int)
	go func() {
		select {
		case <-done:
		default:
		}
		select {
		case ch <- 13: // want "unbuffered channel send in goroutine"
		case <-other:
		}
	}()
	_ = ch
}

func badClosureParam() {
	ch := make(chan int)
	go func(c chan int) {
		c <- 14 // want "unbuffered channel send in goroutine"
	}(ch)
	_ = ch
}

func badUnnamedThenNamedArg() {
	ch := make(chan int)
	go func(_ chan int, c chan int) {
		c <- 15 // want "unbuffered channel send in goroutine"
	}(make(chan int, 1), ch)
	_ = ch
}

func badNestedFuncLitSend() {
	ch := make(chan int)
	go func() {
		send := func() {
			ch <- 16 // want "unbuffered channel send in goroutine"
		}
		send()
	}()
	_ = ch
}

func badNestedGoSend() {
	ch := make(chan int)
	go func() {
		go func() {
			ch <- 17 // want "unbuffered channel send in goroutine"
		}()
	}()
	_ = ch
}

func badAckShort() {
	ch := make(chan int)
	go func() {
		//tops:ack G-05 two words
		ch <- 18 // want "unbuffered channel send in goroutine"
	}()
	_ = ch
}

func badAckWrongLaw() {
	ch := make(chan int)
	go func() {
		//tops:ack G-06 three valid words
		ch <- 19 // want "unbuffered channel send in goroutine"
	}()
	_ = ch
}

func badAckFar() {
	ch := make(chan int)
	go func() {
		//tops:ack G-05 far away comment with enough words

		ch <- 20 // want "unbuffered channel send in goroutine"
	}()
	_ = ch
}

func badDirectMakeSend() {
	go func() {
		make(chan int) <- 21 // want "unbuffered channel send in goroutine"
	}()
}

func badSendInSelectCaseBody(other chan int, done chan struct{}) {
	ch := make(chan int)
	go func() {
		select {
		case <-other:
			ch <- 22 // want "unbuffered channel send in goroutine"
		case <-done:
			return
		}
	}()
	_ = ch
}
