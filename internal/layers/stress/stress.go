// Package stress is the stress repetition class layer of GO_TOPS.md §7: the
// whole suite under -race, many times over, with a time limit of its own.
//
// Importing the package registers the layer with the runner.
package stress

import (
	"bytes"
	"cmp"
	"context"
	"strconv"
	"strings"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/tests"
)

const (
	// ID is the layer's name in the config and the report.
	ID = "stress"
	// DefaultCount is the -count when layers.stress.count is not set.
	DefaultCount = 10
	// DefaultTimeout is the -timeout when layers.stress.timeout is not set. go
	// test's own ten minutes per package is shorter than a repeated run of a
	// slow package.
	DefaultTimeout = "60m"
)

func init() { gate.Register(Layer{}) }

// Layer is the stress layer.
type Layer struct{}

// ID implements gate.Layer.
func (Layer) ID() string { return ID }

// Tier implements gate.Layer: stress is a deep layer.
func (Layer) Tier() int { return 2 }

// Needs implements gate.Layer: stress needs no other layer (§3.5).
func (Layer) Needs() []string { return nil }

// Preflight finds, before any layer runs, that -race cannot run here, exactly
// as the tests gate does.
func (Layer) Preflight(ctx context.Context, env *gate.Env) error {
	return tests.Tests{}.Preflight(ctx, env)
}

// Run implements gate.Layer.
func (Layer) Run(ctx context.Context, env *gate.Env) gate.Result {
	count := cmp.Or(env.Config.Stress.Count, DefaultCount)
	timeout := cmp.Or(env.Config.Stress.Timeout, DefaultTimeout)
	out, stop := env.Step(ctx, tests.Env,
		"go", "test", "-json", "-race", "-count="+strconv.Itoa(count), "-timeout="+timeout, "./...")
	if stop != nil {
		return *stop
	}
	run, err := tests.Parse(out.Stdout)
	if err != nil {
		return gate.Failf("%v (exit %d: %s)", err, out.ExitCode, strings.TrimSpace(string(out.Stderr)))
	}
	res := gate.Result{Outcome: gate.Pass, Details: map[string]any{
		"count": count, "timeout": timeout, "race": true,
		"packages": run.Packages, "tests": run.Tests, "skipped": run.Skipped,
		"failed": append([]string{}, run.FailedTests...),
	}}
	if problems := tests.Problems(run, out); len(problems) > 0 {
		res.Outcome, res.Reason = gate.Fail, timedOut(out.Stdout, timeout)+strings.Join(problems, "; ")
	}
	return res
}

// timedOut names the limit a failed run hit, or "". go test panics a package's
// binary at -timeout, which otherwise reads as a failed test.
func timedOut(stream []byte, timeout string) string {
	if !bytes.Contains(stream, []byte(`"Output":"panic: test timed out after `)) {
		return ""
	}
	return "a package ran past the -timeout of " + timeout + " (layers.stress.timeout); "
}
