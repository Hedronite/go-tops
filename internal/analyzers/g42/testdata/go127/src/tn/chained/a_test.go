package chained

import (
	"io"
	"os"
	"runtime/pprof"
	"testing"
)

func TestMain(m *testing.M) {
	code := m.Run()
	if err := pprof.Lookup("goroutineleak").WriteTo(io.Discard, 0); err != nil {
		os.Exit(2)
	}
	if n := pprof.Lookup("goroutineleak").Count(); n > 0 {
		os.Exit(1)
	}
	os.Exit(code)
}
