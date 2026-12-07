//go:build unix

package gate

import (
	"bufio"
	"context"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

func configureExecCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return killProcessGroup(cmd)
	}
	cmd.WaitDelay = 2 * time.Second
}

func killProcessGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return signalUntilGone(func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }, time.Sleep)
}

// runWithRSS starts cmd and samples the resident set of its process group,
// killing the group when the sample is over capKB. The sample is not exact:
// it reads every 50 ms, so a fast allocator can overshoot between samples.
func runWithRSS(ctx context.Context, cmd *exec.Cmd, capKB int) (bool, error) {
	if err := cmd.Start(); err != nil {
		return false, err
	}
	done := make(chan struct{})
	var tripped atomic.Bool
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		tick := time.NewTicker(rssSamplePeriod)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				if !overRSS(groupRSSKB(ctx, cmd.Process.Pid), capKB) {
					continue
				}
				tripped.Store(true)
				//nolint:errcheck // best-effort kill of a group already over the cap
				signalUntilGone(func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }, time.Sleep)
				return
			}
		}
	}()
	err := cmd.Wait()
	close(done)
	wg.Wait()
	return tripped.Load(), err
}

func overRSS(rss, capKB int) bool { return rss > capKB }

// rssSamplePeriod is how often the monitor reads the group's RSS.
const rssSamplePeriod time.Duration = 50_000_000

// groupRSSKB sums the RSS of every process whose process group is pgid. The
// table form is accepted by Darwin and Linux ps.
func groupRSSKB(ctx context.Context, pgid int) int {
	out, err := exec.CommandContext(ctx, "ps", "-A", "-o", "pgid=", "-o", "rss=").Output()
	if err != nil {
		return 0
	}
	return parseGroupRSS(string(out), pgid)
}

func parseGroupRSS(out string, pgid int) int {
	total := 0
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			continue
		}
		g, err := strconv.Atoi(f[0])
		if err != nil || g != pgid {
			continue
		}
		n, err := strconv.Atoi(f[1])
		if err == nil {
			total += n
		}
	}
	return total
}

// killRounds bounds the repeats of a group kill. The pauses double from a
// millisecond, 127ms in all, far under WaitDelay.
const killRounds = 7

// signalUntilGone sends the kill, then sends it again until it finds nothing
// left to signal. One signal is not enough: a process being started as it is
// sent can miss it, and would outlive the step that started it, holding its
// output. The error is the first signal's.
func signalUntilGone(signal func() error, pause func(time.Duration)) error {
	if err := signal(); err != nil {
		return err
	}
	for round := range killRounds {
		pause(time.Millisecond << round)
		if signal() != nil {
			break
		}
	}
	return nil
}
