//go:build unix

package gate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// spawnWhileKilled is a helper step that is still starting children when it is
// killed: it prints its pid, starts one sleep after another, and makes the
// ready file once the first is running. The count is bounded.
func spawnWhileKilled(ready string) {
	fmt.Println(os.Getpid())
	var first *exec.Cmd
	for range 200 {
		c := exec.CommandContext(context.Background(), "sleep", "30")
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Start(); err != nil {
			os.Exit(1)
		}
		if first == nil {
			first = c
			if err := os.WriteFile(ready, nil, 0o600); err != nil {
				os.Exit(1)
			}
		}
	}
	if err := first.Wait(); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func init() {
	if ready := os.Getenv("GOTOPS_EXEC_SPAWN_READY"); ready != "" {
		spawnWhileKilled(ready)
	}
	if os.Getenv("GOTOPS_EXEC_PGID_HELPER") == "1" {
		c := exec.CommandContext(context.Background(), "sleep", "30")
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
}

func TestConfigureExecCmdAndKillProcessGroup(t *testing.T) {
	cmd := exec.CommandContext(context.Background(), "true")
	configureExecCmd(cmd)
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setpgid {
		t.Fatal("expected SysProcAttr.Setpgid = true")
	}
	if cmd.WaitDelay != 2*time.Second {
		t.Fatalf("WaitDelay = %v, want 2s", cmd.WaitDelay)
	}
	if err := killProcessGroup(&exec.Cmd{}); err != nil {
		t.Fatalf("killProcessGroup with nil Process: %v", err)
	}
}

func TestOSExecTimeoutKillsProcessGroupFast(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, runErr := (OS{}).Run(ctx, Cmd{
		Argv: []string{self, "-test.run=^$"},
		Env:  []string{"GOTOPS_EXEC_PGID_HELPER=1"},
	})
	elapsed := time.Since(start)
	if ctx.Err() == nil && runErr == nil {
		t.Fatal("expected context timeout error or non-nil outcome")
	}
	// If only the parent PID were killed instead of -pgid, sleep 30 would hold stdout and delay return to >=2s.
	if elapsed >= 1500*time.Millisecond {
		t.Fatalf("expected process group kill before WaitDelay, elapsed=%v (err=%v)", elapsed, runErr)
	}
}

// A kill that arrives while the step is starting a process must reach that
// process too. Every process of the step holds its output, so Run returns before
// WaitDelay only when all of them are gone.
func TestOSExecCancelKillsAProcessStartedAsItIsSent(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for round := range 20 {
		cancelWhileSpawning(t, self, round)
	}
}

func cancelWhileSpawning(t *testing.T, self string, round int) {
	t.Helper()
	ready := filepath.Join(t.TempDir(), "ready")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	type result struct {
		out Output
		err error
	}
	done := make(chan result, 1)
	go func() {
		out, err := (OS{}).Run(ctx, Cmd{
			Argv: []string{self, "-test.run=^$"},
			Env:  []string{"GOTOPS_EXEC_SPAWN_READY=" + ready},
		})
		done <- result{out, err}
	}()
	waitForFile(t, ready)
	start := time.Now()
	cancel()
	got := <-done
	elapsed := time.Since(start)
	pid, err := strconv.Atoi(strings.TrimSpace(string(got.out.Stdout)))
	if err != nil {
		t.Fatalf("round %d: no helper pid in %q (exit %d, err %v)", round, got.out.Stdout, got.out.ExitCode, got.err)
	}
	// Whatever a failing round leaves behind goes with the test.
	t.Cleanup(func() {
		if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil {
			t.Logf("round %d: nothing left to kill: %v", round, err)
		}
	})
	if elapsed >= 1500*time.Millisecond {
		t.Fatalf("round %d: expected process group kill before WaitDelay, elapsed=%v (exit %d, err %v)", round, elapsed, got.out.ExitCode, got.err)
	}
}

func waitForFile(t *testing.T, path string) {
	t.Helper()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	deadline := time.After(30 * time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		select {
		case <-tick.C:
		case <-deadline:
			t.Fatalf("timed out waiting for %s", path)
		}
	}
}

func TestSignalUntilGoneRepeatsUntilTheKillFindsNothing(t *testing.T) {
	gone := errors.New("no such process")
	ms := func(n ...int) []time.Duration {
		var out []time.Duration
		for _, v := range n {
			out = append(out, time.Duration(v)*time.Millisecond)
		}
		return out
	}
	for _, c := range []struct {
		name   string
		failAt int // the call that finds nothing; 0 for never
		calls  int
		pauses []time.Duration
		want   error
	}{
		{"nothing to kill", 1, 1, nil, gone},
		{"gone after one repeat", 2, 2, ms(1), nil},
		{"gone after two repeats", 3, 3, ms(1, 2), nil},
		{"never gone: the repeats are bounded", 0, 8, ms(1, 2, 4, 8, 16, 32, 64), nil},
	} {
		calls := 0
		var pauses []time.Duration
		err := signalUntilGone(func() error {
			calls++
			if calls == c.failAt {
				return gone
			}
			return nil
		}, func(d time.Duration) { pauses = append(pauses, d) })
		if !errors.Is(err, c.want) || calls != c.calls || !slices.Equal(pauses, c.pauses) {
			t.Errorf("%s: err=%v calls=%d pauses=%v, want %v %d %v", c.name, err, calls, pauses, c.want, c.calls, c.pauses)
		}
	}
}
