//go:build unix

package gate

import (
	"os/exec"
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
