package tp

import (
	"errors"
	"regexp"
)

var counter int // want "package-level mutable var"

var table = map[string]int{"a": 1} // want "package-level mutable var"

var slice = []string{"x"} // want "package-level mutable var"

var errVal = errors.New("x")

var badErr = errVal // want "package-level mutable var"

var noValues bool // want "package-level mutable var"

var a, b = regexp.Compile("x") // want "package-level mutable var"

var computed = compute() // want "package-level mutable var"

var (
	okSentinel = errors.New("ok")
	mutable    = make(chan int) // want "package-level mutable var"
	compiled   = regexp.Compile   // want "package-level mutable var"
)

func compute() int { return 1 }
