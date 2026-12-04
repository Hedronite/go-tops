package otherrun

import (
	"io"
	"os"
	"runtime/pprof"
	"testing"
)

type runner struct{}

func (runner) Run() int { return 0 }

func TestMain(m *testing.M) {
	code := runner{}.Run()
	var r runner
	code += r.Run()
	p := pprof.Lookup("goroutineleak")
	if err := p.WriteTo(io.Discard, 0); err != nil {
		code = 2
	}
	if p.Count() > 0 {
		code = 1
	}
	os.Exit(code)
}
