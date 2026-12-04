package allocs

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/gate"
)

type fake struct {
	calls []gate.Cmd
	reply func(argv []string) (gate.Output, error)
}

func (f *fake) Run(_ context.Context, c gate.Cmd) (gate.Output, error) {
	f.calls = append(f.calls, c)
	return f.reply(c.Argv)
}

func printing(stdout string) *fake {
	return &fake{reply: func([]string) (gate.Output, error) {
		return gate.Output{Stdout: []byte(stdout)}, nil
	}}
}

// line is a -benchmem result line.
func line(name, allocs string) string {
	return name + "  \t       1\t       917.0 ns/op\t      16 B/op\t       " + allocs + " allocs/op\n"
}

func run(f *fake, budgets ...gate.AllocBudget) gate.Result {
	return Layer{}.Run(context.Background(), &gate.Env{Dir: "/r", Exec: f, Config: gate.Config{Allocs: budgets}})
}

func budget(name string, n int) gate.AllocBudget {
	return gate.AllocBudget{Benchmark: name, AllocsPerOp: n}
}

func TestLayerIdentity(t *testing.T) {
	l := Layer{}
	if l.ID() != "allocs" || l.Tier() != 1 || l.Needs() != nil {
		t.Errorf("id %q tier %d needs %v", l.ID(), l.Tier(), l.Needs())
	}
	var registered bool
	for _, r := range gate.Layers() {
		_, real := r.(Layer)
		registered = registered || real
	}
	if !registered {
		t.Error("the layer did not register itself in place of the stub")
	}
}

func TestNoBudgetIsNotRun(t *testing.T) {
	f := printing("")
	if got := run(f); got.Outcome != gate.NotRun || !strings.Contains(got.Reason, "names no benchmark") || len(f.calls) != 0 {
		t.Errorf("result %+v calls %v", got, f.calls)
	}
}

func TestABudgetIsACeiling(t *testing.T) {
	for _, c := range []struct {
		budget int
		want   gate.Outcome
	}{{4, gate.Pass}, {3, gate.Pass}, {2, gate.Fail}, {0, gate.Fail}} {
		f := printing("goos: darwin\n" + line("BenchmarkParse-8", "3") + "PASS\n")
		got := run(f, budget("./internal/spec:BenchmarkParse", c.budget))
		if got.Outcome != c.want {
			t.Errorf("budget %d: %+v", c.budget, got)
		}
		row := rows(t, got, "budgets")[0]
		want := map[string]any{
			"benchmark": "./internal/spec:BenchmarkParse", "allocs_per_op": c.budget,
			"measured": 3, "outcome": string(c.want),
		}
		if !reflect.DeepEqual(row, want) {
			t.Errorf("budget %d: row %v", c.budget, row)
		}
		if c.want == gate.Fail && !strings.Contains(got.Reason, "./internal/spec:BenchmarkParse: 3 allocs/op, budget") {
			t.Errorf("reason %q", got.Reason)
		}
	}
}

func TestRunsExactlyTheNamedBenchmarkOnce(t *testing.T) {
	f := printing(line("BenchmarkP/a_(b)-8", "1"))
	got := run(f, budget("./p:BenchmarkP/a_(b)", 1))
	if got.Outcome != gate.Pass {
		t.Fatalf("result %+v", got)
	}
	want := []string{"go", "test", "-run=^$", `-bench=^BenchmarkP$/^a_\(b\)$`, "-benchmem", "-benchtime=1x", "./p"}
	if c := f.calls[0]; !slices.Equal(c.Argv, want) || c.Dir != "/r" || !slices.Contains(c.Env, "CGO_ENABLED=1") {
		t.Errorf("call %+v", c)
	}
}

func TestABenchmarkTheRunDoesNotReportFails(t *testing.T) {
	for name, stdout := range map[string]string{
		"nothing":              "PASS\n",
		"another benchmark":    line("BenchmarkPlus-8", "1"),
		"only a sub-benchmark": line("BenchmarkP/a-8", "1"),
		"not a proc suffix":    line("BenchmarkP-x", "1"),
		"no allocation column": "BenchmarkP-8  1  917 ns/op\n",
		"not a number":         line("BenchmarkP-8", "x"),
		"a short line":         "BenchmarkP allocs/op\n",
	} {
		got := run(printing(stdout), budget("./p:BenchmarkP", 100))
		if got.Outcome != gate.Fail || !strings.Contains(got.Reason, "reports no such benchmark") {
			t.Errorf("%s: %+v", name, got)
		}
		row := rows(t, got, "budgets")[0]
		if _, has := row["measured"]; has || row["outcome"] != "fail" {
			t.Errorf("%s: row %v", name, row)
		}
	}
}

// The shortest line that states a count is name, number and unit.
func TestAThreeFieldResultLineIsRead(t *testing.T) {
	got := run(printing("BenchmarkP 3 allocs/op\n"), budget("./p:BenchmarkP", 3))
	if got.Outcome != gate.Pass || rows(t, got, "budgets")[0]["measured"] != 3 {
		t.Errorf("result %+v", got)
	}
}

func TestTheHighestReportedCountIsJudged(t *testing.T) {
	stdout := line("BenchmarkP", "2") + line("BenchmarkP-16", "9") + line("BenchmarkP-16", "4")
	got := run(printing(stdout), budget("./...:BenchmarkP", 8))
	if got.Outcome != gate.Fail || !strings.Contains(got.Reason, "9 allocs/op, budget 8") {
		t.Errorf("result %+v", got)
	}
}

func TestAFailingRunFails(t *testing.T) {
	f := &fake{reply: func([]string) (gate.Output, error) {
		return gate.Output{ExitCode: 1, Stdout: []byte(line("BenchmarkP-8", "0") + "a\n\nb\n"), Stderr: []byte("c\nd\n")}, nil
	}}
	got := run(f, budget("./p:BenchmarkP", 5))
	if got.Outcome != gate.Fail || !strings.HasSuffix(got.Reason, "go test exited 1: b | c | d") {
		t.Errorf("result %+v", got)
	}
	if short := lastLines(gate.Output{Stdout: []byte("only\n")}, 3); short != "only" {
		t.Errorf("lastLines = %q", short)
	}
}

func TestEveryBudgetIsJudged(t *testing.T) {
	f := &fake{reply: func(argv []string) (gate.Output, error) {
		if argv[len(argv)-1] == "./a" {
			return gate.Output{Stdout: []byte(line("BenchmarkA-8", "5"))}, nil
		}
		return gate.Output{Stdout: []byte(line("BenchmarkB-8", "1"))}, nil
	}}
	got := run(f, budget("./a:BenchmarkA", 1), budget("./b:BenchmarkB", 1))
	all := rows(t, got, "budgets")
	if got.Outcome != gate.Fail || len(all) != 2 || all[1]["outcome"] != "pass" {
		t.Errorf("result %+v", got)
	}
}

func TestABudgetThatNamesNoPackageFails(t *testing.T) {
	for _, name := range []string{"BenchmarkP", ":BenchmarkP", "-exec=x:BenchmarkP"} {
		f := printing("")
		got := run(f, budget(name, 1))
		if got.Outcome != gate.Fail || !strings.Contains(got.Reason, "not <package>:<benchmark>") || len(f.calls) != 0 {
			t.Errorf("%s: %+v calls %v", name, got, f.calls)
		}
	}
}

func TestAStepThatCannotRun(t *testing.T) {
	for _, c := range []struct {
		err  error
		want gate.Outcome
	}{{gate.ErrNotFound, gate.ToolMissing}, {errors.New("boom"), gate.Fail}} {
		f := &fake{reply: func([]string) (gate.Output, error) { return gate.Output{}, c.err }}
		if got := run(f, budget("./p:BenchmarkP", 1)); got.Outcome != c.want {
			t.Errorf("%v: %+v", c.err, got)
		}
	}
}

// rows are the entries of one list in a layer's details.
func rows(t *testing.T, res gate.Result, key string) []map[string]any {
	t.Helper()
	list, ok := res.Details[key].([]any)
	if !ok {
		t.Fatalf("details have no %s list: %#v", key, res.Details)
	}
	out := make([]map[string]any, len(list))
	for i, v := range list {
		if out[i], ok = v.(map[string]any); !ok {
			t.Fatalf("%s %d is %#v", key, i, v)
		}
	}
	return out
}
