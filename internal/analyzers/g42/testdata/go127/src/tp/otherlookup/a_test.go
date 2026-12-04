package otherlookup

import (
	"io"
	"os"
	"runtime/pprof"
	"testing"
)

type registry struct{}

func (registry) Lookup(string) *pprof.Profile { return pprof.Lookup("goroutine") }

func TestMain(m *testing.M) {
	code := m.Run()
	var r registry
	p := r.Lookup("goroutineleak")
	if err := p.WriteTo(io.Discard, 0); err != nil {
		code = 2
	}
	if p.Count() > 0 {
		code = 1
	}
	os.Exit(code)
}
