package outside

import (
	"testing"
	"time"
)

func TestOutside(t *testing.T) {
	time.Sleep(time.Millisecond) // want `time.Sleep in tests`
}
