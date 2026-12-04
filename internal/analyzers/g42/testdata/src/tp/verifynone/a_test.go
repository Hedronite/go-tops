package verifynone

import (
	"go.uber.org/goleak"
	"os"
	"testing"
)

type fake struct{}

func (fake) Error(...any) {}

func TestMain(m *testing.M) {
	code := m.Run()
	goleak.VerifyNone(fake{})
	os.Exit(code)
}
