package beforerun

import (
	"io"
	"os"
	"runtime/pprof"
	"testing"
)

func TestMain(m *testing.M) {
	p := pprof.Lookup("goroutineleak")
	if err := p.WriteTo(io.Discard, 0); err != nil {
		os.Exit(2)
	}
	if p.Count() > 0 {
		os.Exit(1)
	}
	os.Exit(m.Run())
}
