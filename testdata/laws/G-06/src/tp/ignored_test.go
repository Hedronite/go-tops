package tp

import (
	"os"
	"sync"
	"testing"
)

func TestIgnoredLockIO(t *testing.T) {
	var mu sync.Mutex
	mu.Lock()
	defer mu.Unlock()
	_, _ = os.Stat("x")
}
