package mutate_test

import (
	"testing"

	"go.uber.org/goleak"
)

// The overlay runner starts worker goroutines (G-42), so the package's tests
// end with a leak check.
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
