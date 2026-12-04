package dot

import (
	. "go.uber.org/goleak"
	"testing"
)

func TestMain(m *testing.M) { VerifyTestMain(m) }
