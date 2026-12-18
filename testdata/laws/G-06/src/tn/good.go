package tn

import (
	"bytes"
	"database/sql"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

func goodInMemory(mu *sync.Mutex, req *http.Request, h http.Header, b *bytes.Buffer, sr *bytes.Reader, sb *strings.Builder, u *url.URL, vals url.Values) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = b.WriteString("x")
	_ = b.Len()
	_, _ = b.ReadFrom(bytes.NewReader([]byte("x")))
	_, _ = sr.Read(make([]byte, 1))
	_, _ = sb.WriteString("x")
	_ = h.Get("X")
	h.Set("X", "y")
	h.Del("X")
	_ = h.Values("X")
	_ = req.UserAgent()
	_ = req.Context()
	_ = u.Query()
	_ = vals.Get("x")
	_, _ = io.WriteString(b, "x")
	_, _ = io.ReadAll(sr)
	_, _ = io.Copy(b, bytes.NewReader(nil))
}

func goodAck(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	defer mu.Unlock()
	_ = f.Close() //tops:ack G-06 short lock region audited by owner
}

func goodAckPreviousLine(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	defer mu.Unlock()
	//tops:ack G-06 closing file before unlock is deliberate
	_ = f.Sync()
}

func goodReleasedBeforeIO(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	x := 1
	mu.Unlock()
	_, _ = f.Stat()
	_ = x
}

func goodUnmatchedUnlock(mu *sync.Mutex, f *os.File) {
	mu.Unlock()
	_, _ = f.Stat()
}

func goodUnmatchedLock(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	_, _ = f.Stat()
}

func goodDuplicateLock(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	mu.Lock()
	mu.Unlock()
	_, _ = f.Stat()
}

func goodNestedFuncLit(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	defer mu.Unlock()
	func() {
		_, _ = f.Stat()
	}()
}

func getMutex() *sync.Mutex { return new(sync.Mutex) }

func goodCallReceiver(f *os.File) {
	getMutex().Lock()
	_, _ = f.Stat()
	getMutex().Unlock()
}

func goodOtherReceiverUnlocked(mu, other *sync.Mutex, f *os.File) {
	mu.Lock()
	mu.Unlock()
	other.Lock()
	other.Unlock()
	_, _ = f.Stat()
}

func goodNonBlockingCalls(mu *sync.Mutex, c *exec.Cmd, db *sql.DB) {
	mu.Lock()
	defer mu.Unlock()
	_ = time.Now()
	_ = c.Environ()
	_ = db.Stats()
}

func goodTryLock(mu *sync.Mutex, f *os.File) {
	_ = mu.TryLock()
	_, _ = f.Stat()
}
