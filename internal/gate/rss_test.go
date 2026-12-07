package gate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

func TestOverRSS(t *testing.T) {
	if overRSS(100, 100) || !overRSS(101, 100) || overRSS(0, 100) {
		t.Fatal("overRSS boundary is wrong")
	}
}

func TestRSSCapKB(t *testing.T) {
	if got := rssCapKB(16); got != 16*1024 {
		t.Fatalf("rssCapKB(16) = %d", got)
	}
}

func TestParseGroupRSS(t *testing.T) {
	out := " 7 100\n 7 250\n 8 900\n x 4\n 7 x\n 7\n"
	if got := parseGroupRSS(out, 7); got != 350 {
		t.Fatalf("parseGroupRSS = %d, want 350", got)
	}
	if got := parseGroupRSS("", 7); got != 0 {
		t.Fatalf("empty = %d", got)
	}
}

func TestGroupRSSWithCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := groupRSSKB(ctx, 1); got != 0 {
		t.Fatalf("canceled ctx = %d, want 0", got)
	}
}

func TestRunWithRSSCapsARunawayGroup(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	start := time.Now()
	out, err := (OS{}).Run(ctx, Cmd{
		Argv:     []string{os.Args[0], "-test.run=TestRSSHelperProcess"},
		Env:      []string{"GATE_RSS_HELPER=1"},
		MaxRSSMB: 16,
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !out.Capped {
		t.Fatal("runaway helper was not capped")
	}
	if time.Since(start) > time.Second {
		t.Fatalf("cap took %v: the whole group was not killed", time.Since(start))
	}
}

func TestRunWithRSSReportsAStartFailure(t *testing.T) {
	_, err := (OS{}).Run(context.Background(), Cmd{Argv: []string{"gotops-does-not-exist"}, MaxRSSMB: 16})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestRSSHelperProcess(t *testing.T) {
	if os.Getenv("GATE_RSS_HELPER") == "" {
		return
	}
	child := exec.CommandContext(context.Background(), "sleep", "10")
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	var sink [][]byte
	for i := 0; i < 400; i++ {
		b := make([]byte, 4<<20)
		for j := 0; j < len(b); j += 4096 {
			b[j] = byte(i)
		}
		sink = append(sink, b)
	}
	runtime.KeepAlive(sink)
	if child.Process != nil {
		//nolint:errcheck // best-effort cleanup of the helper
		child.Process.Kill()
	}
	//nolint:errcheck // best-effort wait after the kill
	child.Wait()
}
