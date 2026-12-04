package gate

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

type oneStep struct {
	got Cmd
	err error
}

func (s *oneStep) Run(_ context.Context, c Cmd) (Output, error) {
	s.got = c
	return Output{ExitCode: 3}, s.err
}

func TestStepRunsInTheRepository(t *testing.T) {
	exec := &oneStep{}
	e := &Env{Dir: "/r", Exec: exec}
	out, stop := e.Step(context.Background(), []string{"A=1"}, "go", "test", "./...")
	if stop != nil || out.ExitCode != 3 {
		t.Fatalf("out %+v stop %+v: a non-zero exit is the layer's to judge", out, stop)
	}
	if exec.got.Dir != "/r" || !slices.Equal(exec.got.Env, []string{"A=1"}) || !slices.Equal(exec.got.Argv, []string{"go", "test", "./..."}) {
		t.Errorf("ran %+v", exec.got)
	}
}

func TestStepThatCannotRunIsTheLayersResult(t *testing.T) {
	e := &Env{Exec: &oneStep{err: ErrNotFound}}
	if _, stop := e.Step(context.Background(), nil, "go", "test"); stop == nil || stop.Outcome != ToolMissing || !strings.Contains(stop.Reason, "tool go not found") {
		t.Errorf("a missing program: %+v", stop)
	}
	e.Exec = &oneStep{err: errors.New("boom")}
	_, stop := e.Step(context.Background(), nil, "go", "test")
	if stop == nil || stop.Outcome != Fail || stop.Reason != "go test did not run: boom" || stop.Details["error"] != stop.Reason {
		t.Errorf("a step that did not run: %+v", stop)
	}
}

func TestNoInputIsNotRunWithItsReason(t *testing.T) {
	if r := NoInput("no target"); r.Outcome != NotRun || r.Reason != "no target" || r.Details != nil {
		t.Errorf("NoInput = %+v", r)
	}
}

// skipper is a layer that may say it does not run here.
type skipper struct {
	fakeLayer
	reason string
}

func (s *skipper) SkipHere(*Env) string { return s.reason }

// §3.3, §7: a layer that may not run here is skipped with its reason and not
// counted; with no reason it runs.
func TestALayerThatMayNotRunHereIsSkippedAndNotCounted(t *testing.T) {
	var ran []string
	c := cfg()
	c.RequiredLaws = nil
	for _, tc := range []struct {
		reason, outcome string
		enabled, ran    int
	}{{"not the named benchmark host", "skip", 5, 5}, {"", "pass", 6, 6}} {
		ran = nil
		l := &skipper{fakeLayer: fakeLayer{id: "away", tier: 1, res: Result{Outcome: Pass}, ran: &ran}, reason: tc.reason}
		r := mustRun(t, c, opts(), deps(append(gateLayers(nil, nil), l)))
		last := r.Report.Layers[len(r.Report.Layers)-1]
		if last.Outcome != tc.outcome || last.Reason != tc.reason || last.Expires != "" {
			t.Errorf("%q: %+v", tc.reason, last)
		}
		if lc := r.Report.LayerCounts; lc.EnabledInRange != tc.enabled || lc.Ran != tc.ran {
			t.Errorf("%q: counts %+v", tc.reason, lc)
		}
		if slices.Contains(ran, "away") == (tc.outcome == "skip") {
			t.Errorf("%q: ran %v", tc.reason, ran)
		}
	}
}

// A switched-off layer keeps its configured reason, and is not asked.
func TestTheSwitchComesBeforeSkipHere(t *testing.T) {
	c := cfg()
	c.RequiredLaws = nil
	c.Layers = map[string]LayerConfig{"away": {Reason: "off in go-tops.yaml"}}
	l := &skipper{fakeLayer: fakeLayer{id: "away", tier: 1}, reason: "not here"}
	r := mustRun(t, c, opts(), deps(append(gateLayers(nil, nil), l)))
	if last := r.Report.Layers[len(r.Report.Layers)-1]; last.Reason != "off in go-tops.yaml" {
		t.Errorf("%+v", last)
	}
}

// The allocation layer has a switch of its own: layers.bench off leaves it on.
func TestAllocsDoesNotFollowBench(t *testing.T) {
	c := Config{Layers: map[string]LayerConfig{"bench": {Reason: "no benchmarks gated"}}}
	if got := c.layer("allocs"); !got.Enabled {
		t.Errorf("allocs follows bench: %+v", got)
	}
}
