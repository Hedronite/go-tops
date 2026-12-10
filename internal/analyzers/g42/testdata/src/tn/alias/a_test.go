package alias

import (
	leaks "go.uber.org/goleak"
	"testing"
)

func TestMain(main *testing.M) { leaks.VerifyTestMain(main) }
