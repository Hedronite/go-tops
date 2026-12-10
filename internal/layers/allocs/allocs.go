// Package allocs is the allocation budget class layer of GO_TOPS.md §7: a
// ceiling on allocs/op per named benchmark, which gates on any runner.
//
// Importing the package registers the layer with the runner.
package allocs

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/tests"
)

// ID is the layer's name in the config and the report.
const ID = "allocs"

func init() { gate.Register(Layer{}) }

// Layer is the allocation budget layer.
type Layer struct{}

// ID implements gate.Layer.
func (Layer) ID() string { return ID }

// Tier implements gate.Layer: allocation budgets are part of the merge gate.
func (Layer) Tier() int { return 1 }

// Needs implements gate.Layer: the budgets need no other layer (§3.5).
func (Layer) Needs() []string { return nil }

// Run implements gate.Layer: each budget is measured and judged, so one run
// shows every benchmark over its ceiling.
func (Layer) Run(ctx context.Context, env *gate.Env) gate.Result {
	if len(env.Config.Allocs) == 0 {
		return gate.NoInput("layers.allocs.budgets names no benchmark (§7)")
	}
	rows := make([]any, 0, len(env.Config.Allocs))
	var problems []string
	for _, b := range env.Config.Allocs {
		m, stop := measure(ctx, env, b)
		if stop != nil {
			return *stop
		}
		rows = append(rows, m.row(b))
		if m.problem != "" {
			problems = append(problems, m.problem)
		}
	}
	res := gate.Result{Outcome: gate.Pass, Details: map[string]any{"budgets": rows}}
	if len(problems) > 0 {
		res.Outcome, res.Reason = gate.Fail, strings.Join(problems, "; ")
	}
	return res
}

// measurement is what one budget's benchmark came to.
type measurement struct {
	allocs   int
	reported bool
	problem  string
}

// row is the budget's entry in the report.
func (m measurement) row(b gate.AllocBudget) map[string]any {
	row := map[string]any{"benchmark": b.Benchmark, "allocs_per_op": b.AllocsPerOp, "outcome": string(gate.Pass)}
	if m.problem != "" {
		row["outcome"] = string(gate.Fail)
	}
	if m.reported {
		row["measured"] = m.allocs
	}
	return row
}

// measure runs one budget's benchmark once and reads its allocs/op.
func measure(ctx context.Context, env *gate.Env, b gate.AllocBudget) (measurement, *gate.Result) {
	pkg, name, ok := strings.Cut(b.Benchmark, ":")
	if !ok || pkg == "" || strings.HasPrefix(pkg, "-") {
		return measurement{problem: b.Benchmark + ": not <package>:<benchmark>"}, nil
	}
	out, stop := env.Step(ctx, tests.Env,
		"go", "test", "-run=^$", "-bench="+benchPattern(name), "-benchmem", "-benchtime=1x", pkg)
	if stop != nil {
		return measurement{}, stop
	}
	var m measurement
	m.allocs, m.reported = reported(string(out.Stdout), name)
	switch {
	case out.ExitCode != 0:
		m.problem = fmt.Sprintf("%s: go test exited %d: %s", b.Benchmark, out.ExitCode, lastLines(out, 3))
	case !m.reported:
		m.problem = b.Benchmark + ": the run reports no such benchmark"
	case m.allocs > b.AllocsPerOp:
		m.problem = fmt.Sprintf("%s: %d allocs/op, budget %d", b.Benchmark, m.allocs, b.AllocsPerOp)
	}
	return m, nil
}

// benchPattern is the -bench expression for exactly one benchmark: go test
// splits it at "/" and matches each level, so each level is anchored.
func benchPattern(name string) string {
	parts := strings.Split(name, "/")
	for i, p := range parts {
		parts[i] = "^" + regexp.QuoteMeta(p) + "$"
	}
	return strings.Join(parts, "/")
}

// reported is the allocs/op the output states for the benchmark, the highest
// when a pattern of packages reports it more than once.
func reported(stdout, name string) (allocs int, ok bool) {
	for line := range strings.SplitSeq(stdout, "\n") {
		n, found := lineAllocs(strings.Fields(line), name)
		if found {
			allocs, ok = max(allocs, n), true
		}
	}
	return allocs, ok
}

// lineAllocs reads one result line, "Name-8 1 12 ns/op 0 B/op 0 allocs/op".
func lineAllocs(fields []string, name string) (int, bool) {
	if len(fields) < 3 || !isResultOf(fields[0], name) || fields[len(fields)-1] != "allocs/op" {
		return 0, false
	}
	n, err := strconv.Atoi(fields[len(fields)-2])
	return n, err == nil
}

// isResultOf reports whether a result line's name is the benchmark's: the name
// itself, or the name and the "-<GOMAXPROCS>" go test adds.
func isResultOf(printed, name string) bool {
	if printed == name {
		return true
	}
	procs, ok := strings.CutPrefix(printed, name+"-")
	if !ok {
		return false
	}
	_, err := strconv.Atoi(procs)
	return err == nil
}

// lastLines is the end of a failed run's output, where go test says why.
func lastLines(out gate.Output, n int) string {
	var kept []string
	for line := range strings.SplitSeq(string(out.Stdout)+"\n"+string(out.Stderr), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept[max(0, len(kept)-n):], " | ")
}
