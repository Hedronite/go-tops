package stress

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
	out   gate.Output
	err   error
}

func (f *fake) Run(_ context.Context, c gate.Cmd) (gate.Output, error) {
	f.calls = append(f.calls, c)
	return f.out, f.err
}

func stream(lines ...string) []byte {
	return []byte(strings.Join(lines, "\n") + "\n")
}

var passed = stream(
	`{"Action":"pass","Package":"m/p","Test":"TestA"}`,
	`{"Action":"skip","Package":"m/p","Test":"TestB"}`,
	`{"Action":"pass","Package":"m/p"}`,
)

func run(f *fake, cfg gate.StressConfig) gate.Result {
	return Layer{}.Run(context.Background(), &gate.Env{Dir: "/r", Exec: f, Config: gate.Config{Stress: cfg}})
}

func TestLayerIdentity(t *testing.T) {
	l := Layer{}
	if l.ID() != "stress" || l.Tier() != 2 || l.Needs() != nil {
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

func TestRunsTheSuiteUnderRaceWithItsOwnTimeout(t *testing.T) {
	f := &fake{out: gate.Output{Stdout: passed}}
	got := run(f, gate.StressConfig{})
	if got.Outcome != gate.Pass || got.Reason != "" {
		t.Fatalf("result %+v", got)
	}
	want := []string{"go", "test", "-json", "-race", "-count=10", "-timeout=60m", "./..."}
	c := f.calls[0]
	if !slices.Equal(c.Argv, want) || c.Dir != "/r" || !slices.Contains(c.Env, "CGO_ENABLED=1") {
		t.Errorf("call %+v", c)
	}
	details := map[string]any{
		"count": 10, "timeout": "60m", "race": true, "packages": 1, "tests": 2, "skipped": 1, "failed": []string{},
	}
	if !reflect.DeepEqual(got.Details, details) {
		t.Errorf("details %#v", got.Details)
	}
}

func TestCountAndTimeoutAreTheConfiguredOnes(t *testing.T) {
	f := &fake{out: gate.Output{Stdout: passed}}
	got := run(f, gate.StressConfig{Count: 3, Timeout: "90m"})
	if !slices.Contains(f.calls[0].Argv, "-count=3") || !slices.Contains(f.calls[0].Argv, "-timeout=90m") {
		t.Errorf("argv %v", f.calls[0].Argv)
	}
	if got.Details["count"] != 3 || got.Details["timeout"] != "90m" {
		t.Errorf("details %v", got.Details)
	}
}

func TestAFailedTestFails(t *testing.T) {
	f := &fake{out: gate.Output{ExitCode: 1, Stdout: stream(
		`{"Action":"pass","Package":"m/p","Test":"TestA"}`,
		`{"Action":"fail","Package":"m/p","Test":"TestRacy"}`,
		`{"Action":"fail","Package":"m/p"}`,
	)}}
	got := run(f, gate.StressConfig{})
	if got.Outcome != gate.Fail || !strings.Contains(got.Reason, "1 test(s) failed: m/p.TestRacy") {
		t.Fatalf("result %+v", got)
	}
	if !reflect.DeepEqual(got.Details["failed"], []string{"m/p.TestRacy"}) {
		t.Errorf("failed %v", got.Details["failed"])
	}
}

// R14: a run that hits -timeout says so, with the limit.
func TestATimeoutNamesTheTimeout(t *testing.T) {
	f := &fake{out: gate.Output{ExitCode: 1, Stdout: stream(
		`{"Action":"output","Package":"m/p","Test":"TestSlow","Output":"panic: test timed out after 90m0s\n"}`,
		`{"Action":"fail","Package":"m/p","Test":"TestSlow"}`,
	)}}
	got := run(f, gate.StressConfig{Timeout: "90m"})
	want := "a package ran past the -timeout of 90m (layers.stress.timeout); 1 test(s) failed: m/p.TestSlow"
	if got.Outcome != gate.Fail || got.Reason != want {
		t.Errorf("%s %q", got.Outcome, got.Reason)
	}
	logged := &fake{out: gate.Output{ExitCode: 1, Stdout: stream(
		`{"Action":"output","Package":"m/p","Test":"TestA","Output":"    x_test.go:1: panic: test timed out after 1s\n"}`,
		`{"Action":"fail","Package":"m/p","Test":"TestA"}`,
	)}}
	if got := run(logged, gate.StressConfig{}); strings.Contains(got.Reason, "-timeout of") {
		t.Errorf("a logged line named a timeout: %q", got.Reason)
	}
}

func TestARunThatTestedNothingFails(t *testing.T) {
	f := &fake{out: gate.Output{Stdout: stream(`{"Action":"pass","Package":"m/p"}`)}}
	if got := run(f, gate.StressConfig{}); got.Outcome != gate.Fail || !strings.Contains(got.Reason, "no test ran") {
		t.Errorf("result %+v", got)
	}
}

func TestOutputThatIsNotATestStreamFails(t *testing.T) {
	f := &fake{out: gate.Output{ExitCode: 2, Stderr: []byte("  go: cannot find main module\n")}}
	got := run(f, gate.StressConfig{})
	if got.Outcome != gate.Fail || !strings.Contains(got.Reason, "(exit 2: go: cannot find main module)") {
		t.Fatalf("result %+v", got)
	}
	if got.Details["error"] != got.Reason {
		t.Errorf("details %v", got.Details)
	}
}

func TestAStepThatCannotRun(t *testing.T) {
	if got := run(&fake{err: gate.ErrNotFound}, gate.StressConfig{}); got.Outcome != gate.ToolMissing {
		t.Errorf("result %+v", got)
	}
	if got := run(&fake{err: errors.New("boom")}, gate.StressConfig{}); got.Outcome != gate.Fail {
		t.Errorf("result %+v", got)
	}
}

func TestPreflightNeedsACCompiler(t *testing.T) {
	f := &fake{out: gate.Output{Stdout: []byte("\n")}}
	err := Layer{}.Preflight(context.Background(), &gate.Env{Exec: f})
	if _, ok := errors.AsType[*gate.EnvError](err); !ok {
		t.Errorf("Preflight = %v, want an environment error with no C compiler", err)
	}
	f.out.Stdout = []byte("cc\n")
	if err := (Layer{}).Preflight(context.Background(), &gate.Env{Exec: f}); err != nil {
		t.Errorf("Preflight = %v", err)
	}
}
