package tp

import (
	"math/rand"
	"net/http"
	"time"
)

func productionIgnored() {
	_, _ = http.Get("https://example.com/")
	_ = rand.Intn(3)
	for time.Now().Before(time.Now()) {
	}
}
