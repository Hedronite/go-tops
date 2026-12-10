package tp

import (
	"testing"
	"time"
)

func TestSleep(t *testing.T) {
	time.Sleep(time.Millisecond) // want `wait with synctest.Wait or synctest.Sleep`
}
