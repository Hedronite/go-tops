package ts

func compositeKinds() {
	m := map[chan int]int{make(chan int): 1}
	s := []chan int{make(chan int, 1)}
	_ = m
	_ = s
}

func badAnonymousStruct() {
	b := struct{ ch chan int }{ch: make(chan int)}
	go func() {
		b.ch <- 1 // want "unbuffered channel send in goroutine"
	}()
	_ = b
}

type chanOfInt chan int

func badNamedChan() {
	ch := make(chanOfInt)
	go func() {
		ch <- 2 // want "unbuffered channel send in goroutine"
	}()
	_ = ch
}

func goodParamChan(ch chan int) {
	go func() {
		ch <- 3
	}()
}
