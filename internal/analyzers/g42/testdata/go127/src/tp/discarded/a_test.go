package discarded

import (
	"io"
	"os"
	"runtime/pprof"
	"testing"
)

func TestMain(m *testing.M) {
	code := m.Run()
	p := pprof.Lookup("goroutineleak")
	err := p.WriteTo(io.Discard, 0)
	p.Count()
	_ = p.Count()
	if err != nil {
		code = 2
	}
	os.Exit(code)
}
