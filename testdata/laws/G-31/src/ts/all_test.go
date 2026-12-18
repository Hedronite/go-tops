package ts

import (
	"testing"
	"testing/synctest"
	"time"
)

func waitHelper(deadline time.Time) {
	for time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
}

func TestAllSynctestHelper(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		waitHelper(time.Now().Add(time.Second))
	})
}
