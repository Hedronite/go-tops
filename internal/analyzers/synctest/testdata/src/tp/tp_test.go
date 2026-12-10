package tp

import (
	"testing"
	"time"
)

func TestSleep(t *testing.T) {
	time.Sleep(time.Millisecond) // want `synctest.Wait, or wait on a channel`
}
