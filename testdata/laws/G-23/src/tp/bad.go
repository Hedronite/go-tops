package tp

import (
	"database/sql"
	"net/http"
	"os"
	"os/exec"
	"time"
)

func init() {
	os.Open("config")             // want "non-registration call in init"
	_ = os.Getenv("MODE")         // want "non-registration call in init"
	http.Get("http://example")    // want "non-registration call in init"
	_ = exec.Command("true")      // want "non-registration call in init"
	time.Sleep(time.Second)       // want "non-registration call in init"
	sql.Open("x", "dsn")          // want "non-registration call in init"
	go worker()                   // want "goroutine started in init"
	work()                        // want "non-registration call in init"
}

func worker() {}

func work() {}
