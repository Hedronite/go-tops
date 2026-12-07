//go:build !unix

package gate

import (
	"context"
	"errors"
	"os/exec"
)

func configureExecCmd(*exec.Cmd) {}

func runWithRSS(context.Context, *exec.Cmd, int) (bool, error) {
	return false, errors.New("the per-mutant memory cap needs a Unix process group")
}
