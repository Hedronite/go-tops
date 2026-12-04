package otherprofile

import (
	"io"
	"log"
	"os"
	"runtime/pprof"
	"testing"
)

func TestMain(m *testing.M) {
	code := m.Run()
	p := pprof.Lookup("goroutine")
	if err := p.WriteTo(io.Discard, 0); err != nil {
		log.Fatal(err)
	}
	if p.Count() > 0 {
		code = 1
	}
	os.Exit(code)
}
