// Package bench is the benchmark regression class layer of GO_TOPS.md §7: time
// per op against a committed baseline, judged by benchstat, and only on the
// named benchmark host.
//
// Importing the package registers the layer with the runner.
package bench

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/tests"
)

const (
	// ID is the layer's name in the config and the report.
	ID = "bench"
	// HostEnv is the environment variable that names the benchmark host's label.
	HostEnv = "GOTOPS_BENCH_HOST"
	// Output is where a run writes its benchmark results.
	Output = ".go-tops/bench.out"
	// Count is how many times each benchmark runs.
	Count = 10
	// minSamples is the fewest samples a side may have: with fewer, benchstat
	// cannot call any difference significant, so the comparison would pass
	// whatever the times were.
	minSamples = 4

	benchstat = "benchstat"
)

// notThisHost is why the layer is skipped away from the named host.
const notThisHost = "not the named benchmark host"

func init() { gate.Register(Layer{}) }

// Layer is the benchmark regression layer.
type Layer struct {
	// Getenv reads the environment; nil reads the process's own.
	Getenv func(string) string
}

// ID implements gate.Layer.
func (Layer) ID() string { return ID }

// Tier implements gate.Layer: the benchmark gate is a deep layer.
func (Layer) Tier() int { return 2 }

// Needs implements gate.Layer: the benchmarks need no other layer (§3.5).
func (Layer) Needs() []string { return nil }

// SkipHere implements gate.Skipper: time per op varies with the host, so the
// layer runs only where HostEnv equals layers.bench.host. With no host set the
// layer runs and says it has no input.
func (l Layer) SkipHere(env *gate.Env) string {
	getenv := l.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	if host := env.Config.Bench.Host; host != "" && getenv(HostEnv) != host {
		return notThisHost
	}
	return ""
}

// Run implements gate.Layer. The runner has asked SkipHere first.
func (Layer) Run(ctx context.Context, env *gate.Env) gate.Result {
	cfg := env.Config.Bench
	if lacks := missingInput(env.Dir, cfg); lacks != "" {
		return gate.NoInput(lacks)
	}
	tool, err := env.Tools.Resolve(ctx, benchstat)
	if errors.Is(err, gate.ErrToolMissing) {
		return gate.MissingTool(benchstat, err)
	}
	if err != nil {
		return gate.Failf("%s: %v", benchstat, err)
	}
	if stop := run(ctx, env); stop != nil {
		return *stop
	}
	out, stop := env.Step(ctx, nil, append(tool, "-format=csv", cfg.Baseline, Output)...)
	if stop != nil {
		return *stop
	}
	if out.ExitCode != 0 {
		return gate.Failf("benchstat exited %d: %s", out.ExitCode, strings.TrimSpace(string(out.Stderr)))
	}
	rows, err := parse(out.Stdout, cfg.Baseline)
	if err != nil {
		return gate.Failf("cannot read benchstat's output: %v", err)
	}
	return judge(cfg, rows, strings.TrimSpace(string(out.Stderr)))
}

// missingInput says what a layer that is on lacks, or "".
func missingInput(dir string, cfg gate.BenchConfig) string {
	switch {
	case cfg.Host == "":
		return "layers.bench.host is not set (§7)"
	case isMachineName(cfg.Host):
		return fmt.Sprintf("layers.bench.host %q is this machine's name; use a bench- role label (§7)", cfg.Host)
	case cfg.RegressionPct == nil:
		return "layers.bench.regression_pct is not set (§7)"
	case cfg.Baseline == "":
		return "layers.bench.baseline is not set (§7)"
	case filepath.Clean(cfg.Baseline) == filepath.Clean(Output):
		return "layers.bench.baseline is " + Output + ", which each run overwrites (§7)"
	}
	if _, err := os.Stat(filepath.Join(dir, cfg.Baseline)); errors.Is(err, fs.ErrNotExist) {
		return fmt.Sprintf("layers.bench.baseline %q does not exist (§7)", cfg.Baseline)
	}
	return ""
}

// isMachineName reports a label equal to this machine's host name.
func isMachineName(host string) bool {
	name, err := os.Hostname()
	return err == nil && strings.EqualFold(host, name)
}

var resultLine = regexp.MustCompile(`(?m)^Benchmark\S*\s+\d+\s`)

// run runs the benchmarks and writes their output to Output. go test runs the
// packages' benchmarks one binary at a time.
func run(ctx context.Context, env *gate.Env) *gate.Result {
	fail := func(format string, a ...any) *gate.Result {
		r := gate.Failf(format, a...)
		return &r
	}
	out, stop := env.Step(ctx, tests.Env,
		"go", "test", "-run=^$", "-bench=.", "-count="+strconv.Itoa(Count), "./...")
	switch {
	case stop != nil:
		return stop
	case out.ExitCode != 0:
		return fail("the benchmarks failed (go test exited %d): %s", out.ExitCode, strings.TrimSpace(string(out.Stderr)))
	case !resultLine.Match(out.Stdout):
		return fail("no benchmark ran: a gate that measured nothing is a failure")
	}
	path := filepath.Join(env.Dir, filepath.FromSlash(Output))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fail("cannot create %s: %v", filepath.Dir(Output), err)
	}
	if err := os.WriteFile(path, out.Stdout, 0o644); err != nil {
		return fail("cannot write %s: %v", Output, err)
	}
	return nil
}

// judge compares what benchstat reported with the threshold: it fails on a
// significant rise in time per op above it, on a baseline benchmark this run
// did not measure, on too few samples to tell, and when nothing was compared.
// notes is what benchstat printed on standard error.
func judge(cfg gate.BenchConfig, rows []comparison, notes string) gate.Result {
	limit := *cfg.RegressionPct
	compared := []any{}
	regressions := 0
	var problems []string
	for _, c := range rows {
		problem, regressed := c.judge(limit)
		if problem != "" {
			problems = append(problems, problem)
		}
		if regressed {
			regressions++
		}
		if c.inBase && c.inRun {
			compared = append(compared, c.row())
		}
	}
	if len(compared) == 0 {
		problems = append(problems, strings.TrimSpace("benchstat compared nothing with the baseline "+notes))
	}
	res := gate.Result{Outcome: gate.Pass, Details: map[string]any{
		"host": cfg.Host, "baseline": cfg.Baseline, "regression_pct": limit, "count": Count,
		"regressions": regressions, "compared": compared,
	}}
	if len(problems) > 0 {
		res.Outcome, res.Reason = gate.Fail, strings.Join(problems, "; ")
	}
	return res
}
