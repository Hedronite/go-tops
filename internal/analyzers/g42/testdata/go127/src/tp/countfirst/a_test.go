package countfirst

import (
	"io"
	"os"
	"runtime/pprof"
	"testing"
)

func TestMain(m *testing.M) {
	code := m.Run()
	p := pprof.Lookup("goroutineleak")
	if p.Count() > 0 {
		code = 1
	}
	if err := p.WriteTo(io.Discard, 0); err != nil {
		code = 2
	}
	if p.Count() > 0 {
		code = 1
	}
	os.Exit(code)
}
