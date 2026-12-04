package noexit

import (
	"io"
	"runtime/pprof"
	"testing"
)

func TestMain(m *testing.M) {
	m.Run()
	p := pprof.Lookup("goroutineleak")
	if err := p.WriteTo(io.Discard, 0); err != nil {
		panic(err)
	}
	if p.Count() > 0 {
		println("leaked")
	}
}
