package tp

import (
	"context"
	"database/sql"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"
)

func badMutexFile(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	_, _ = f.Write(nil) // want "lock held across blocking operation os.File.Write"
	mu.Unlock()
}

func badDeferUnlock(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = os.Stat("x") // want "lock held across blocking operation os.Stat"
	time.Sleep(time.Second)
	_ = f.Close()
}

func badRWMutexRLock(mu *sync.RWMutex) {
	ch := make(chan int)
	mu.RLock()
	defer mu.RUnlock()
	ch <- 1 // want "lock held across blocking operation channel send"
}

func badChannelRecv(mu *sync.Mutex) {
	ch := make(chan struct{})
	mu.Lock()
	defer mu.Unlock()
	<-ch // want "lock held across blocking operation channel receive"
}

func badChannelRange(mu *sync.Mutex, ch <-chan int) {
	mu.Lock()
	defer mu.Unlock()
	for range ch { // want "lock held across blocking operation channel range"
	}
}

func badSelectComm(mu *sync.Mutex, ch <-chan int) {
	mu.Lock()
	defer mu.Unlock()
	select {
	case <-ch: // want "lock held across blocking operation channel receive"
	default:
	}
}

func badOSRoot(mu *sync.Mutex, root *os.Root) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = root.Open("x") // want "lock held across blocking operation os.Root.Open"
}

func badIOReadAll(mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = io.ReadAll(os.Stdin) // want "lock held across blocking operation io.ReadAll"
}

func badIOInterface(mu *sync.Mutex) {
	var rc io.ReadCloser
	mu.Lock()
	defer mu.Unlock()
	_ = rc.Close() // want "lock held across blocking operation io.Closer.Close"
}

func badIOCopy(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = io.Copy(f, os.Stdin) // want "lock held across blocking operation io.Copy"
}

func badNetDial(mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = net.Dial("tcp", "example.invalid:80") // want "lock held across blocking operation net.Dial"
}

func badNetListen(mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = net.Listen("tcp", "127.0.0.1:0") // want "lock held across blocking operation net.Listen"
}

func badNetDialer(mu *sync.Mutex) {
	var d net.Dialer
	mu.Lock()
	defer mu.Unlock()
	_, _ = d.Dial("tcp", "example.invalid:80") // want "lock held across blocking operation net.Dialer.Dial"
}

func badNetDialerContext(mu *sync.Mutex) {
	var d net.Dialer
	mu.Lock()
	defer mu.Unlock()
	_, _ = d.DialContext(context.Background(), "tcp", "example.invalid:80") // want "lock held across blocking operation net.Dialer.DialContext"
}

func badNetResolver(mu *sync.Mutex) {
	var r net.Resolver
	mu.Lock()
	defer mu.Unlock()
	_, _ = r.LookupHost(context.Background(), "example.invalid") // want "lock held across blocking operation net.Resolver.LookupHost"
}

func badNetConn(mu *sync.Mutex, c net.Conn) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = c.Read(make([]byte, 1)) // want "lock held across blocking operation net.Conn.Read"
}

func badHTTPGet(mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = http.Get("http://example.invalid/") // want "lock held across blocking operation http.Get"
}

func badHTTPClientDo(mu *sync.Mutex) {
	var c http.Client
	mu.Lock()
	defer mu.Unlock()
	_, _ = c.Do(&http.Request{}) // want "lock held across blocking operation http.Client.Do"
}

func badHTTPTransportRoundTrip(mu *sync.Mutex) {
	var t http.Transport
	mu.Lock()
	defer mu.Unlock()
	_, _ = t.RoundTrip(&http.Request{}) // want "lock held across blocking operation http.Transport.RoundTrip"
}

func badSQL(mu *sync.Mutex, db *sql.DB) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = db.Query("SELECT 1") // want "lock held across blocking operation sql.DB.Query"
}

func badSQLExec(mu *sync.Mutex, stmt *sql.Stmt) {
	mu.Lock()
	defer mu.Unlock()
	_, _ = stmt.Exec() // want "lock held across blocking operation sql.Stmt.Exec"
}

func badSQLCommit(mu *sync.Mutex, tx *sql.Tx) {
	mu.Lock()
	defer mu.Unlock()
	_ = tx.Commit() // want "lock held across blocking operation sql.Tx.Commit"
}

func badExec(mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()
	_ = exec.Command("true").Run() // want "lock held across blocking operation exec.Cmd.Run"
}

func badSleep(mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()
	time.Sleep(time.Second) // want "lock held across blocking operation time.Sleep"
}

func badTwoRegions(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	_ = f.Close() // want "lock held across blocking operation os.File.Close"
	mu.Unlock()
	mu.Lock()
	_, _ = f.Stat() // want "lock held across blocking operation os.File.Stat"
	mu.Unlock()
}

func badRWMutexLock(mu *sync.RWMutex) {
	mu.Lock()
	defer mu.Unlock()
	_ = os.Mkdir("x", 0o755) // want "lock held across blocking operation os.Mkdir"
}

type holder struct {
	mu sync.Mutex
}

func (h *holder) badField(f *os.File) {
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = f.Sync() // want "lock held across blocking operation os.File.Sync"
}

func badAckShort(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	defer mu.Unlock()
	//tops:ack G-06 two words
	_ = f.Close() // want "lock held across blocking operation os.File.Close"
}

func badAckWrongLaw(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	defer mu.Unlock()
	//tops:ack G-13 three valid words
	_ = f.Close() // want "lock held across blocking operation os.File.Close"
}

func badAckFar(mu *sync.Mutex, f *os.File) {
	mu.Lock()
	defer mu.Unlock()
	//tops:ack G-06 far away comment with enough words

	_ = f.Close() // want "lock held across blocking operation os.File.Close"
}

func badNestedFuncLitOwnLock(f *os.File) {
	func() {
		var mu sync.Mutex
		mu.Lock()
		defer mu.Unlock()
		_ = f.Close() // want "lock held across blocking operation os.File.Close"
	}()
}

func badIndexExpr(mu []sync.Mutex, f *os.File, i int) {
	mu[i].Lock()
	defer mu[i].Unlock()
	_, _ = f.Stat() // want "lock held across blocking operation os.File.Stat"
}

func badStarExpr(p *sync.Mutex, f *os.File) {
	(*p).Lock()
	defer (*p).Unlock()
	_ = f.Close() // want "lock held across blocking operation os.File.Close"
}
