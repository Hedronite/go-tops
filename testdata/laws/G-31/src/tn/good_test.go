package tn

import (
	crand "crypto/rand"
	"math/rand"
	randv2 "math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func work() {}

func TestLoopbackLiterals(t *testing.T) {
	_, _ = http.Get("http://127.0.0.1:8080/x")
	_, _ = http.Get("http://localhost:8080/x")
	_, _ = http.Get("http://[::1]:8080/x")
	_, _ = net.Dial("tcp", "127.0.0.1:0")
	_, _ = net.Dial("tcp", "localhost:8080")
	_, _ = net.Dial("tcp", "[::1]:8080")
	_, _ = net.Listen("tcp", "127.0.0.1:0")
	_, _ = net.Listen("tcp", ":0")
	_, _ = net.Listen("tcp", "0.0.0.0:0")
	_, _ = net.Dial("unix", "/tmp/local.sock")
	_, _ = net.Dial("unixpacket", "/tmp/local.sock")
	_, _ = net.Listen("unix", "/tmp/local.sock")
	_, _ = net.LookupHost("localhost")
	_, _ = net.LookupIP("127.0.0.1")
	_, _ = net.LookupIP("::1")
}

func TestHTTPTestServers(t *testing.T) {
	h := func(http.ResponseWriter, *http.Request) {}
	srv := httptest.NewServer(http.HandlerFunc(h))
	t.Cleanup(srv.Close)
	_, _ = http.Get(srv.URL)
	_, _ = http.Get("http://" + srv.Listener.Addr().String())
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(h))
	t.Cleanup(tlsSrv.Close)
	_, _ = tlsSrv.Client().Get(tlsSrv.URL)
	unstarted := httptest.NewUnstartedServer(http.HandlerFunc(h))
	unstarted.Start()
	t.Cleanup(unstarted.Close)
	_, _ = http.Get(unstarted.URL)
	_, _ = http.Get(httptest.NewServer(http.HandlerFunc(h)).URL)
}

func localURL(t *testing.T) string {
	t.Helper()
	return "http://127.0.0.1:9999"
}

func startAddr(t *testing.T) string {
	t.Helper()
	return "127.0.0.1:9999"
}

func TestDynamicLocalHelpers(t *testing.T) {
	url := localURL(t)
	_, _ = http.Get(url)
	_, _ = http.Get(localURL(t))
	addr := startAddr(t)
	_, _ = net.Dial("tcp", addr)
	_, _ = net.Listen("tcp", addr)
}

func TestLocalListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, _ = http.Get("http://" + ln.Addr().String())
	_, _ = net.Dial("tcp", ln.Addr().String())
}

func TestSeededRand(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	_ = r.Intn(10)
	_ = r.Float64()
	r.Shuffle(2, func(i, j int) {})
	seed := int64(7)
	r2 := rand.New(rand.NewSource(seed))
	_ = r2.Intn(3)
	pcg := randv2.NewPCG(1, 2)
	r3 := randv2.New(pcg)
	_ = r3.IntN(5)
	var buf [4]byte
	_, _ = crand.Read(buf[:])
}

func useRandParam(r *rand.Rand) {
	_ = r.Intn(4)
}

func useSeedParam(seed int64) {
	_ = rand.New(rand.NewSource(seed))
}

func TestBenignTimestamp(t *testing.T) {
	stamp := time.Now().UTC().Format(time.RFC3339)
	_ = stamp
}

func TestElapsedSmoke(t *testing.T) {
	start := time.Now()
	work()
	elapsed := time.Since(start)
	if elapsed > time.Second {
		t.Fatalf("too slow: %v", elapsed)
	}
}

func TestTimeoutGuards(t *testing.T) {
	deadline := time.After(10 * time.Millisecond)
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	select {
	case <-deadline:
	case <-tick.C:
	}
	for {
		select {
		case <-time.After(time.Millisecond):
			return
		case <-tick.C:
			continue
		}
	}
}

func TestLoopElapsedLog(t *testing.T) {
	start := time.Now()
	for i := 0; i < 3; i++ {
		now := time.Now()
		t.Logf("iteration %d at %v since %v", i, now, time.Since(start))
	}
}

func TestLoopElapsedLogCondition(t *testing.T) {
	start := time.Now()
	for i := 0; i < 2; i++ {
		if time.Since(start) > time.Second {
			t.Logf("slow")
		}
	}
}

func TestClockRange(t *testing.T) {
	before := time.Now()
	got := time.Now()
	if got.Before(before) || got.After(time.Now()) {
		t.Fatal("clock went backwards")
	}
}

func TestSynctestBubble(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		deadline := start.Add(time.Second)
		for time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if elapsed := time.Since(start); elapsed != time.Second {
			t.Fatalf("elapsed %v", elapsed)
		}
	})
}
