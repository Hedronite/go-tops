package bench

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/gate"
)

const results = "goos: darwin\npkg: m/p\nBenchmarkGrow-8 \t 1000 \t 12 ns/op\nPASS\n"

// The shapes `benchstat -format=csv base.txt .go-tops/bench.out` prints.
const (
	head = "goos: darwin\ngoarch: arm64\npkg: m/p\ncpu: Some CPU\n" +
		",base.txt,,.go-tops/bench.out,,,\n,sec/op,CI,sec/op,CI,vs base,P\n"
	same   = "Same-8,8e-09,1%,8e-09,1%,~,p=1.000 n=10\n"
	slower = "Slow-8,8e-09,1%,9e-07,0%,+12.50%,p=0.000 n=10\n"
	faster = "Fast-8,9e-07,1%,8e-09,0%,-99.00%,p=0.000 n=10\n"
	tail   = "geomean,6e-09,,6e-08,,+1005.45%,\n"
)

// fake is go and benchstat.
type fake struct {
	calls             []gate.Cmd
	tests, stat       gate.Output
	testsErr, statErr error
	toolErr           error
}

func (f *fake) Run(_ context.Context, c gate.Cmd) (gate.Output, error) {
	f.calls = append(f.calls, c)
	if c.Argv[0] == "go" {
		return f.tests, f.testsErr
	}
	return f.stat, f.statErr
}

func (f *fake) Resolve(_ context.Context, name string) ([]string, error) {
	return []string{"tool-" + name}, f.toolErr
}

func newFake(csv string) *fake {
	return &fake{tests: gate.Output{Stdout: []byte(results)}, stat: gate.Output{Stdout: []byte(csv)}}
}

func repo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "base.txt"), []byte(results), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func config(limit float64) gate.BenchConfig {
	return gate.BenchConfig{Host: "bench-1", Baseline: "base.txt", RegressionPct: &limit}
}

func judged(t *testing.T, f *fake, cfg gate.BenchConfig) (gate.Result, string) {
	t.Helper()
	dir := repo(t)
	env := &gate.Env{Dir: dir, Exec: f, Tools: f, Config: gate.Config{Bench: cfg}}
	return Layer{}.Run(context.Background(), env), dir
}

func wantResult(t *testing.T, got gate.Result, outcome gate.Outcome, reason string) {
	t.Helper()
	if got.Outcome != outcome || !strings.Contains(got.Reason, reason) {
		t.Errorf("result %s %q, want %s with %q", got.Outcome, got.Reason, outcome, reason)
	}
}

func TestLayerIdentity(t *testing.T) {
	l := Layer{}
	if l.ID() != "bench" || l.Tier() != 2 || l.Needs() != nil {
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

func TestSkippedAwayFromTheNamedHost(t *testing.T) {
	env := &gate.Env{Config: gate.Config{Bench: gate.BenchConfig{Host: "bench-1"}}}
	for value, want := range map[string]string{"": notThisHost, "bench-2": notThisHost, "bench-1": ""} {
		asked := ""
		l := Layer{Getenv: func(k string) string { asked = k; return value }}
		if got := l.SkipHere(env); got != want {
			t.Errorf("GOTOPS_BENCH_HOST=%q: %q, want %q", value, got, want)
		}
		if asked != "GOTOPS_BENCH_HOST" {
			t.Errorf("read %q", asked)
		}
	}
	// With no host set the layer runs, and says what it lacks.
	if got := (Layer{Getenv: func(string) string { return "x" }}).SkipHere(&gate.Env{}); got != "" {
		t.Errorf("SkipHere with no host = %q", got)
	}
}

func TestSkipHereReadsTheProcessEnvironment(t *testing.T) {
	env := &gate.Env{Config: gate.Config{Bench: gate.BenchConfig{Host: "bench-1"}}}
	t.Setenv(HostEnv, "bench-1")
	if got := (Layer{}).SkipHere(env); got != "" {
		t.Errorf("on the named host: %q", got)
	}
	t.Setenv(HostEnv, "other")
	if got := (Layer{}).SkipHere(env); got != notThisHost {
		t.Errorf("elsewhere: %q", got)
	}
}

func TestMissingInputIsNotRun(t *testing.T) {
	limit := 5.0
	for name, c := range map[string]struct {
		cfg  gate.BenchConfig
		want string
	}{
		"host":     {gate.BenchConfig{Baseline: "base.txt", RegressionPct: &limit}, "layers.bench.host is not set"},
		"limit":    {gate.BenchConfig{Host: "h", Baseline: "base.txt"}, "regression_pct is not set"},
		"baseline": {gate.BenchConfig{Host: "h", RegressionPct: &limit}, "layers.bench.baseline is not set"},
		"output":   {gate.BenchConfig{Host: "h", Baseline: "./.go-tops/bench.out", RegressionPct: &limit}, "which each run overwrites"},
		"file":     {gate.BenchConfig{Host: "h", Baseline: "none.txt", RegressionPct: &limit}, `"none.txt" does not exist`},
	} {
		f := newFake("")
		got, _ := judged(t, f, c.cfg)
		wantResult(t, got, gate.NotRun, c.want)
		if len(f.calls) != 0 || got.Details != nil {
			t.Errorf("%s: calls %v details %v", name, f.calls, got.Details)
		}
	}
}

func TestComparesWithTheBaselineThroughBenchstat(t *testing.T) {
	f := newFake(head + same + faster + tail)
	got, dir := judged(t, f, config(5))
	wantResult(t, got, gate.Pass, "")
	goTest := []string{"go", "test", "-run=^$", "-bench=.", "-count=10", "./..."}
	stat := []string{"tool-benchstat", "-format=csv", "base.txt", ".go-tops/bench.out"}
	if len(f.calls) != 2 || !slices.Equal(f.calls[0].Argv, goTest) || !slices.Equal(f.calls[1].Argv, stat) {
		t.Fatalf("calls %+v", f.calls)
	}
	if !slices.Contains(f.calls[0].Env, "CGO_ENABLED=1") {
		t.Errorf("env %v", f.calls[0].Env)
	}
	saved, err := os.ReadFile(filepath.Join(dir, ".go-tops", "bench.out"))
	if err != nil || string(saved) != results {
		t.Errorf("saved %q, %v", saved, err)
	}
	details := map[string]any{
		"host": "bench-1", "baseline": "base.txt", "regression_pct": 5.0, "count": 10, "regressions": 0,
		"compared": []any{
			map[string]any{"package": "m/p", "benchmark": "Same-8", "samples": 10, "delta_pct": nil},
			map[string]any{"package": "m/p", "benchmark": "Fast-8", "samples": 10, "delta_pct": -99.0},
		},
	}
	if !reflect.DeepEqual(got.Details, details) {
		t.Errorf("details %#v", got.Details)
	}
}

func TestASignificantRiseAboveTheThresholdFails(t *testing.T) {
	for limit, want := range map[float64]gate.Outcome{12.4: gate.Fail, 12.5: gate.Pass, 20: gate.Pass} {
		got, _ := judged(t, newFake(head+slower+tail), config(limit))
		if got.Outcome != want {
			t.Errorf("limit %v: %+v", limit, got)
		}
	}
	got, _ := judged(t, newFake(head+same+slower+tail), config(5))
	wantResult(t, got, gate.Fail, "m/p:Slow-8: time per op rose 12.50%, above 5%")
	if got.Details["regressions"] != 1 {
		t.Errorf("regressions %v", got.Details["regressions"])
	}
}

func TestTooFewSamplesFail(t *testing.T) {
	for p, want := range map[string]gate.Outcome{
		"p=0.545 n=10+1": gate.Fail,
		"p=0.545 n=3+10": gate.Fail,
		"p=0.545 n=3":    gate.Fail,
		"p=0.545 n=4":    gate.Pass,
		"p=0.545 n=10+4": gate.Pass,
	} {
		got, _ := judged(t, newFake(head+"A-8,8e-09,1%,8e-09,∞,~,"+p+"\n"), config(5))
		if got.Outcome != want {
			t.Errorf("%s: %+v", p, got)
		}
		if want == gate.Fail && !strings.Contains(got.Reason, "too few to judge") {
			t.Errorf("%s: %q", p, got.Reason)
		}
	}
}

func TestABaselineBenchmarkThisRunDidNotMeasureFails(t *testing.T) {
	got, _ := judged(t, newFake(head+same+"Gone-8,4e-09,2%\n"+tail), config(5))
	wantResult(t, got, gate.Fail, "m/p:Gone-8: in the baseline and not measured by this run")
	if len(rows(t, got, "compared")) != 1 {
		t.Errorf("compared %v", got.Details["compared"])
	}
	// A benchmark new to this run has no baseline and is not judged.
	got, _ = judged(t, newFake(head+same+"New-8,,,4e-09,2%\n"+tail), config(5))
	wantResult(t, got, gate.Pass, "")
}

// A baseline from another CPU prints a table of its own for each file, and
// compares nothing.
func TestABaselineThatComparesNothingFails(t *testing.T) {
	split := "cpu: Old CPU\n,base.txt,\n,sec/op,CI\nA-8,8e-09,1%\ngeomean,8e-09,\n\n" +
		"cpu: New CPU\n,.go-tops/bench.out,\n,sec/op,CI\nA-8,8e-09,1%\ngeomean,8e-09,\n"
	got, _ := judged(t, newFake("pkg: m/p\n"+split), config(5))
	wantResult(t, got, gate.Fail, "m/p:A-8: in the baseline and not measured by this run")
	wantResult(t, got, gate.Fail, "benchstat compared nothing with the baseline")

	// benchstat exits 0 when a file cannot be read, and prints only a note.
	f := newFake("")
	f.stat.Stderr = []byte("benchstat: open base.txt: permission denied\n")
	got, _ = judged(t, f, config(5))
	wantResult(t, got, gate.Fail, "compared nothing with the baseline benchstat: open base.txt: permission denied")
}

func TestOnlyTimePerOpIsJudged(t *testing.T) {
	other := "\n,base.txt,,.go-tops/bench.out,,,\n,B/op,CI,B/op,CI,vs base,P\nA-8,8,1%,80,1%,+900.00%,p=0.000 n=10\n"
	got, _ := judged(t, newFake(head+same+tail+other), config(5))
	wantResult(t, got, gate.Pass, "")
	if n := len(rows(t, got, "compared")); n != 1 {
		t.Errorf("%d rows compared", n)
	}
}

// A header record of two fields names a file; only a third field of "CI" makes
// it a unit.
func TestATwoFieldHeaderNamesAFile(t *testing.T) {
	rows, err := parse([]byte(",base.txt\n,sec/op,CI\nA-8,1,1%\n"), "base.txt")
	if err != nil || len(rows) != 1 || !rows[0].inBase || rows[0].inRun {
		t.Errorf("rows %+v, %v", rows, err)
	}
}

func TestOutputBenchstatDoesNotPrintFails(t *testing.T) {
	for name, csv := range map[string]string{
		"three files": ",a,,b,,c,\n,sec/op,CI,sec/op,CI,sec/op,CI\nA-8,1,1%,1,1%,1,1%\n",
		"no p column": head + "A-8,8e-09,1%,8e-09,1%\n",
		"no count":    head + "A-8,8e-09,1%,8e-09,1%,~,p=1.000\n",
		"bad count":   head + "A-8,8e-09,1%,8e-09,1%,~,p=1.000 n=99999999999999999999\n",
		"bad second":  head + "A-8,8e-09,1%,8e-09,1%,~,p=1.000 n=9+99999999999999999999\n",
		"bad change":  head + "A-8,8e-09,1%,8e-09,1%,?,p=0.000 n=10\n",
		"bad quoting": head + "\"A-8,8e-09\n",
	} {
		got, _ := judged(t, newFake(csv), config(5))
		if got.Outcome != gate.Fail {
			t.Errorf("%s: %+v", name, got)
		}
		if name != "bad quoting" && !strings.Contains(got.Reason, "cannot read benchstat's output") {
			t.Errorf("%s: %q", name, got.Reason)
		}
	}
}

func TestToolsAndStepsThatFail(t *testing.T) {
	for name, c := range map[string]struct {
		set     func(*fake)
		outcome gate.Outcome
		reason  string
	}{
		"benchstat missing": {func(f *fake) { f.toolErr = gate.ErrToolMissing }, gate.ToolMissing, "tool benchstat not found"},
		"benchstat refused": {func(f *fake) { f.toolErr = errors.New("lock") }, gate.Fail, "benchstat: lock"},
		"no go":             {func(f *fake) { f.testsErr = gate.ErrNotFound }, gate.ToolMissing, "tool go not found"},
		"benchmarks fail":   {func(f *fake) { f.tests = gate.Output{ExitCode: 1, Stderr: []byte("panic\n")} }, gate.Fail, "go test exited 1): panic"},
		"no benchmark":      {func(f *fake) { f.tests = gate.Output{Stdout: []byte("PASS\nok m/p\n")} }, gate.Fail, "no benchmark ran"},
		"stat cannot start": {func(f *fake) { f.statErr = errors.New("boom") }, gate.Fail, "did not run: boom"},
		"stat exits":        {func(f *fake) { f.stat = gate.Output{ExitCode: 2, Stderr: []byte(" bad flag \n")} }, gate.Fail, "benchstat exited 2: bad flag"},
	} {
		f := newFake(head + same)
		c.set(f)
		got, _ := judged(t, f, config(5))
		if got.Outcome != c.outcome || !strings.Contains(got.Reason, c.reason) {
			t.Errorf("%s: %s %q", name, got.Outcome, got.Reason)
		}
	}
}

func TestResultsThatCannotBeSavedFail(t *testing.T) {
	for _, blocked := range []string{".go-tops", ".go-tops/bench.out"} {
		dir := repo(t)
		path := filepath.Join(dir, filepath.FromSlash(blocked))
		var err error
		if blocked == ".go-tops" {
			err = os.WriteFile(path, nil, 0o600)
		} else {
			err = os.MkdirAll(path, 0o755)
		}
		if err != nil {
			t.Fatal(err)
		}
		f := newFake(head + same)
		env := &gate.Env{Dir: dir, Exec: f, Tools: f, Config: gate.Config{Bench: config(5)}}
		got := Layer{}.Run(context.Background(), env)
		wantResult(t, got, gate.Fail, "cannot ")
		if len(f.calls) != 1 {
			t.Errorf("%s: benchstat ran with no results file: %v", blocked, f.calls)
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

// The bench layer refuses a label equal to the machine's host name (§7).
func TestMachineNameIsNotABenchHost(t *testing.T) {
	name, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	limit := 5.0
	if got := missingInput(t.TempDir(), gate.BenchConfig{Host: name, Baseline: "bench.txt", RegressionPct: &limit}); !strings.Contains(got, "machine's name") {
		t.Fatalf("missingInput = %q, want the machine-name refusal", got)
	}
}
