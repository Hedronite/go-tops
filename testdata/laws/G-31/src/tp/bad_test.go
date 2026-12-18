package tp

import (
	"context"
	"math/rand"
	randv2 "math/rand/v2"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestLiveHTTPGet(t *testing.T) {
	resp, err := http.Get("https://example.com/") // want "live non-loopback network http.Get"
	_ = resp
	_ = err
}

func TestLiveHTTPPackageFuncs(t *testing.T) {
	_, _ = http.Post("https://example.com/post", "text/plain", nil) // want "live non-loopback network http.Post"
	_, _ = http.PostForm("https://example.com/form", nil)           // want "live non-loopback network http.PostForm"
	_, _ = http.Head("https://example.com/head")                    // want "live non-loopback network http.Head"
}

func TestLiveHTTPClient(t *testing.T) {
	c := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, "https://example.com/api", nil)
	_ = err
	_, _ = c.Get("https://example.com/get")            // want "live non-loopback network http.Client.Get"
	_, _ = c.Post("https://example.com/post", "", nil) // want "live non-loopback network http.Client.Post"
	_, _ = c.PostForm("https://example.com/form", nil) // want "live non-loopback network http.Client.PostForm"
	_, _ = c.Head("https://example.com/head")          // want "live non-loopback network http.Client.Head"
	_, _ = c.Do(req)                                   // want "live non-loopback network http.Client.Do"
}

func TestLiveNetDial(t *testing.T) {
	_, _ = net.Dial("tcp", "example.com:80")                       // want "live non-loopback network net.Dial"
	_, _ = net.DialTimeout("tcp", "203.0.113.10:443", time.Second) // want "live non-loopback network net.DialTimeout"
	_, _ = net.Listen("tcp", "example.com:80")                     // want "live non-loopback network net.Listen"
	_, _ = net.LookupHost("example.com")                           // want "live non-loopback network net.LookupHost"
	_, _ = net.LookupIP("203.0.113.10")                            // want "live non-loopback network net.LookupIP"
	var d net.Dialer
	_, _ = d.Dial("tcp", "example.com:81")                               // want "live non-loopback network net.Dialer.Dial"
	_, _ = d.DialContext(context.Background(), "tcp", "203.0.113.10:80") // want "live non-loopback network net.Dialer.DialContext"
	var r net.Resolver
	_, _ = r.LookupHost(context.Background(), "example.com") // want "live non-loopback network net.Resolver.LookupHost"
}

var (
	badPkgURL         = "https://example.com/pkg"
	badReq, badReqErr = http.NewRequest(http.MethodGet, "https://example.com/pkg-req", nil)
)

func TestLiveNetworkVariables(t *testing.T) {
	targetURL := "https://example.com/via-var"
	_, _ = http.Get(targetURL) // want "live non-loopback network http.Get"
	addr := "example.com:443"
	_, _ = net.Dial("tcp", addr)       // want "live non-loopback network net.Dial"
	_, _ = http.Get(badPkgURL)         // want "live non-loopback network http.Get"
	_, _ = (&http.Client{}).Do(badReq) // want "live non-loopback network http.Client.Do"
	_ = badReqErr
	ctxReq, ctxErr := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.com/ctx", nil)
	_ = ctxErr
	_, _ = (&http.Client{}).Do(ctxReq) // want "live non-loopback network http.Client.Do"
}

func TestUnseededGlobalRand(t *testing.T) {
	_ = rand.Intn(10)                  // want "unseeded global randomness math/rand.Intn"
	rand.Seed(1)                       // want "unseeded global randomness math/rand.Seed"
	rand.Shuffle(2, func(i, j int) {}) // want "unseeded global randomness math/rand.Shuffle"
	_ = randv2.IntN(10)                // want "unseeded global randomness math/rand/v2.IntN"
}

func TestTimeSeededRand(t *testing.T) {
	_ = rand.NewSource(time.Now().UnixNano())           // want "seeds a random source from the wall clock math/rand.NewSource"
	_ = rand.New(rand.NewSource(time.Now().Unix()))     // want "seeds a random source from the wall clock math/rand.NewSource"
	_ = randv2.NewPCG(uint64(time.Now().UnixNano()), 1) // want "seeds a random source from the wall clock math/rand/v2.NewPCG"
}

func TestTimeSeededVariable(t *testing.T) {
	seed := time.Now().UnixNano()
	_ = rand.New(rand.NewSource(seed)) // want "seeds a random source from the wall clock math/rand.NewSource"
}

func TestWaitInForCond(t *testing.T) {
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) { // want "waits with the wall clock outside testing/synctest"
		time.Sleep(time.Millisecond)
	}
}

func TestWaitBreak(t *testing.T) {
	deadline := time.Now().Add(time.Second)
	for {
		if time.Now().After(deadline) { // want "waits with the wall clock outside testing/synctest"
			break
		}
		time.Sleep(time.Millisecond)
	}
}

func TestWaitReturn(t *testing.T) {
	deadline := time.Now().Add(time.Second)
	for {
		if time.Now().After(deadline) { // want "waits with the wall clock outside testing/synctest"
			return
		}
	}
}

func TestWaitFatal(t *testing.T) {
	start := time.Now()
	deadline := start.Add(time.Second)
	for {
		if time.Until(deadline) <= 0 { // want "waits with the wall clock outside testing/synctest"
			t.Fatal("timed out")
		}
	}
}

func TestWaitSinceCond(t *testing.T) {
	start := time.Now()
	for time.Since(start) < time.Second { // want "waits with the wall clock outside testing/synctest"
	}
}

func TestWaitRangeLoop(t *testing.T) {
	deadline := time.Now().Add(time.Second)
	for range []int{1} {
		if time.Now().After(deadline) { // want "waits with the wall clock outside testing/synctest"
			break
		}
	}
}

func TestWaitIfInit(t *testing.T) {
	start := time.Now()
	for {
		if elapsed := time.Since(start); elapsed > time.Second { // want "waits with the wall clock outside testing/synctest"
			break
		}
	}
}

func TestWaitAckIgnored(t *testing.T) {
	//tops:ack G-31 attempted acknowledgement must not suppress this
	for time.Now().Before(time.Now()) { // want "waits with the wall clock outside testing/synctest"
	}
}

func waitHelper(deadline time.Time) {
	for time.Now().Before(deadline) { // want "waits with the wall clock outside testing/synctest"
	}
}
