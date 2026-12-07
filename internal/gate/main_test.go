package gate

import (
	"testing"

	"go.uber.org/goleak"
)

// The runner starts the RSS monitor goroutine (exec_unix.go), so G-42 asks this
// package for a leak check in TestMain.
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
