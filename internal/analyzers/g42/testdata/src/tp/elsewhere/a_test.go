package elsewhere

import (
	"go.uber.org/goleak"
	"os"
	"testing"
)

func helper(m *testing.M) { goleak.VerifyTestMain(m) }

func TestMain(m *testing.M) { os.Exit(m.Run()) }
