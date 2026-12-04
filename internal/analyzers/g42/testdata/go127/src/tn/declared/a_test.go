package declared

import (
	"io"
	"log"
	"os"
	"runtime/pprof"
	"testing"
)

func TestMain(m *testing.M) {
	code := m.Run()
	var p = pprof.Lookup("goroutineleak")
	err := p.WriteTo(io.Discard, 0)
	leaked := p.Count()
	if err != nil || leaked > 0 {
		log.Fatalf("leaked %d: %v", leaked, err)
	}
	os.Exit(code)
}
