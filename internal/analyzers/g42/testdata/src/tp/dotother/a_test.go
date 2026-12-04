package dotother

import (
	"os"
	"testing"

	. "go.uber.org/goleak"
)

type fake struct{}

func (fake) Error(...any) {}

func TestMain(m *testing.M) {
	code := m.Run()
	VerifyNone(fake{})
	os.Exit(code)
}
