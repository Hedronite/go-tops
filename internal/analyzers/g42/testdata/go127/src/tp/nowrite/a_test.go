package nowrite

import (
	"os"
	"runtime/pprof"
	"testing"
)

func TestMain(m *testing.M) {
	code := m.Run()
	if pprof.Lookup("goroutineleak").Count() > 0 {
		code = 1
	}
	os.Exit(code)
}
