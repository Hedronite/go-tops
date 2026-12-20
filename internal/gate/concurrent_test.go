package gate

import (
	"context"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Hedronite/go-tops/internal/report"
)

type gateResult struct {
	run *Run
	err error
}

func startGate(c Config, o Options, d Deps) <-chan gateResult {
	ch := make(chan gateResult, 1)
	go func() {
		r, err := Execute(context.Background(), c, o, d)
		ch <- gateResult{run: r, err: err}
	}()
	return ch
}

func awaitGate(t *testing.T, ch <-chan gateResult, why string) *Run {
	t.Helper()
	select {
	case res := <-ch:
		if res.err != nil {
			t.Fatalf("%s: Execute error %v", why, res.err)
		}
		return res.run
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: gate did not finish", why)
		return nil
	}
}

type barrierLayer struct {
	*fakeLayer
	started chan<- string
	release <-chan struct{}
}

func (b *barrierLayer) Run(ctx context.Context, env *Env) Result {
	select {
	case b.started <- b.id:
	case <-ctx.Done():
		return Failf("%s canceled before barrier", b.id)
	}
	select {
	case <-b.release:
	case <-ctx.Done():
		return Failf("%s canceled at barrier", b.id)
	}
	return b.fakeLayer.Run(ctx, env)
}

// Barrier: hygiene and tests must both start before either is allowed to
// finish, proving they overlap. Two runs produce identical plan-order layer
// entries and counts, and durations stay aligned with the reported layers.
func TestHygieneAndTestsOverlapWithDeterministicPlanOrder(t *testing.T) {
	c := cfg()
	c.RequiredLaws = nil
	var wantLayers []report.Layer
	var wantCounts report.LayerCounts
	wantIDs := []string{"hygiene", "tests", "coverage", "crap", "mutation"}
	for iter := range 2 {
		started := make(chan string, 2)
		release := make(chan struct{})
		base := gateLayers(nil, nil)
		ls := make([]Layer, len(base))
		copy(ls, base)
		ls[0] = &barrierLayer{fakeLayer: fl(t, base[0]), started: started, release: release}
		ls[1] = &barrierLayer{fakeLayer: fl(t, base[1]), started: started, release: release}
		done := startGate(c, opts(), deps(ls))
		seen := map[string]bool{}
		deadline := time.After(5 * time.Second)
		for len(seen) < 2 {
			select {
			case id := <-started:
				seen[id] = true
			case <-deadline:
				close(release)
				r := awaitGate(t, done, "after barrier timeout")
				t.Fatalf("hygiene and tests did not both reach the barrier; started %v, layers %v", seen, ids(r))
			}
		}
		close(release)
		r := awaitGate(t, done, "overlap run")
		checkSchema(t, r.Report)
		if got := ids(r); !slices.Equal(got, wantIDs) {
			t.Fatalf("iter %d layers %v, want plan order %v", iter, got, wantIDs)
		}
		for _, l := range r.Report.Layers {
			if l.Outcome != "pass" {
				t.Fatalf("iter %d layer %s = %s, want pass", iter, l.ID, l.Outcome)
			}
		}
		if r.Report.LayerCounts.EnabledInRange != 5 || r.Report.LayerCounts.Ran != 5 {
			t.Fatalf("iter %d counts %+v, want 5/5", iter, r.Report.LayerCounts)
		}
		for _, l := range r.Report.Layers {
			if l.Seconds == nil {
				t.Fatalf("iter %d layer %s has no seconds", iter, l.ID)
			}
		}
		if r.ExitCode != 0 || r.Report.Summary.Outcome != "pass" {
			t.Fatalf("iter %d exit %d outcome %s", iter, r.ExitCode, r.Report.Summary.Outcome)
		}
		if iter == 0 {
			wantLayers, wantCounts = r.Report.Layers, r.Report.LayerCounts
			continue
		}
		strip := func(in []report.Layer) []report.Layer {
			out := make([]report.Layer, len(in))
			for i, l := range in {
				if l.Seconds == nil {
					t.Fatalf("layer %s has no seconds", l.ID)
				}
				l.Seconds = nil
				out[i] = l
			}
			return out
		}
		if !reflect.DeepEqual(strip(r.Report.Layers), strip(wantLayers)) || r.Report.LayerCounts != wantCounts {
			t.Fatalf("concurrent reports differ across runs:\nfirst %+v %+v\nsecond %+v %+v", wantLayers, wantCounts, r.Report.Layers, r.Report.LayerCounts)
		}
	}
}

type funcLayer struct {
	id    string
	tier  int
	needs []string
	run   func(context.Context, *Env) Result
	skip  func(*Env) string
}

func (l *funcLayer) ID() string      { return l.id }
func (l *funcLayer) Tier() int       { return l.tier }
func (l *funcLayer) Needs() []string { return l.needs }
func (l *funcLayer) Run(ctx context.Context, env *Env) Result {
	if l.run != nil {
		return l.run(ctx, env)
	}
	return Result{Outcome: Pass}
}

func (l *funcLayer) SkipHere(env *Env) string {
	if l.skip != nil {
		return l.skip(env)
	}
	return ""
}

// Hygiene failing under --fail-fast cancels the sibling tests chain context,
// joins both goroutines, and reports plan-order not-reached for later layers.
func TestFailFastHygieneFailureCancelsChain(t *testing.T) {
	testsStarted := make(chan struct{})
	testsCanceled := make(chan struct{})
	releaseHygiene := make(chan struct{})
	var laterRan atomic.Int32
	layers := []Layer{
		&funcLayer{id: "hygiene", tier: 1, run: func(context.Context, *Env) Result {
			<-testsStarted
			<-releaseHygiene
			return Failf("hygiene failed")
		}},
		&funcLayer{id: "tests", tier: 1, run: func(ctx context.Context, _ *Env) Result {
			close(testsStarted)
			<-ctx.Done()
			close(testsCanceled)
			return Failf("tests canceled")
		}},
		&funcLayer{id: "coverage", tier: 1, needs: []string{"tests"}, run: func(context.Context, *Env) Result {
			laterRan.Add(1)
			return Failf("coverage should not run")
		}},
		&funcLayer{id: "crap", tier: 1, needs: []string{"coverage"}, run: func(context.Context, *Env) Result {
			laterRan.Add(1)
			return Failf("crap should not run")
		}},
		&funcLayer{id: "mutation", tier: 1, needs: []string{"tests"}, run: func(context.Context, *Env) Result {
			laterRan.Add(1)
			return Failf("mutation should not run")
		}},
	}
	c := cfg()
	c.RequiredLaws = nil
	done := startGate(c, Options{MaxTier: 1, FailFast: true}, deps(layers))
	select {
	case <-testsStarted:
	case <-time.After(5 * time.Second):
		close(releaseHygiene)
		t.Fatal("tests did not start beside hygiene")
	}
	close(releaseHygiene)
	r := awaitGate(t, done, "fail-fast hygiene failure")
	select {
	case <-testsCanceled:
	default:
		t.Error("tests context was not canceled by hygiene failure")
	}
	if laterRan.Load() != 0 {
		t.Fatalf("later layers ran after fail-fast canceled the chain: %d", laterRan.Load())
	}
	wantIDs := []string{"hygiene", "tests", "coverage", "crap", "mutation"}
	if got := ids(r); !slices.Equal(got, wantIDs) {
		t.Fatalf("layers %v, want plan order %v", got, wantIDs)
	}
	wantOutcomes := map[string]string{"hygiene": "fail", "tests": "not-reached", "coverage": "not-reached", "crap": "not-reached", "mutation": "not-reached"}
	gotOutcomes := layerOutcomes(r)
	for id, want := range wantOutcomes {
		if gotOutcomes[id] != want {
			t.Errorf("%s outcome %s, want %s", id, gotOutcomes[id], want)
		}
	}
	if r.ExitCode != 1 {
		t.Fatalf("exit %d, want 1", r.ExitCode)
	}
	for _, l := range r.Report.Layers {
		if l.Seconds == nil {
			t.Fatalf("layer %s has no seconds", l.ID)
		}
	}
	checkSchema(t, r.Report)
}

// A tests failure under --fail-fast does not cancel the earlier hygiene lane:
// the run joins both and keeps hygiene's result in plan order, then marks all
// later slots not-reached.
func TestFailFastChainFailureAwaitsEarlierHygiene(t *testing.T) {
	testsDone := make(chan struct{})
	hygieneRelease := make(chan struct{})
	c := cfg()
	c.RequiredLaws = nil
	layers := []Layer{
		&funcLayer{id: "hygiene", tier: 1, run: func(ctx context.Context, _ *Env) Result {
			select {
			case <-hygieneRelease:
				return Result{Outcome: Pass, Details: details("hygiene")}
			case <-ctx.Done():
				return Failf("hygiene must not be canceled by the later chain")
			}
		}},
		&funcLayer{id: "tests", tier: 1, run: func(context.Context, *Env) Result {
			close(testsDone)
			return Failf("tests failed")
		}},
		&funcLayer{id: "coverage", tier: 1, needs: []string{"tests"}, run: func(context.Context, *Env) Result {
			return Failf("coverage should not run")
		}},
		&funcLayer{id: "crap", tier: 1, needs: []string{"coverage"}, run: func(context.Context, *Env) Result {
			return Failf("crap should not run")
		}},
	}
	done := startGate(c, Options{MaxTier: 1, FailFast: true}, deps(layers))
	select {
	case <-testsDone:
	case <-time.After(5 * time.Second):
		close(hygieneRelease)
		t.Fatal("tests did not finish")
	}
	select {
	case res := <-done:
		close(hygieneRelease)
		t.Fatalf("gate returned before hygiene completed: run=%+v err=%v", res.run, res.err)
	default:
	}
	close(hygieneRelease)
	r := awaitGate(t, done, "fail-fast tests failure")
	wantIDs := []string{"hygiene", "tests", "coverage", "crap"}
	if got := ids(r); !slices.Equal(got, wantIDs) {
		t.Fatalf("layers %v, want plan order %v", got, wantIDs)
	}
	want := map[string]string{"hygiene": "pass", "tests": "fail", "coverage": "not-reached", "crap": "not-reached"}
	got := layerOutcomes(r)
	for id, wantOutcome := range want {
		if got[id] != wantOutcome {
			t.Errorf("%s outcome %s, want %s", id, got[id], wantOutcome)
		}
	}
	if r.ExitCode != 1 {
		t.Fatalf("exit %d, want 1", r.ExitCode)
	}
	checkSchema(t, r.Report)
}

func TestParallelRangeCases(t *testing.T) {
	layer := func(id string, inRange, enabled bool) planned {
		return planned{layer: &fakeLayer{id: id, tier: 1}, inRange: inRange, cfg: LayerConfig{Enabled: enabled}}
	}
	hygieneOn := layer("hygiene", true, true)
	testsOn := layer("tests", true, true)
	cases := []struct {
		name string
		plan []planned
		end  int
		ok   bool
	}{
		{"empty", nil, 0, false},
		{"one layer", []planned{hygieneOn}, 0, false},
		{"two layer head", []planned{hygieneOn, testsOn}, 1, true},
		{"full chain", []planned{hygieneOn, testsOn, layer("coverage", true, true), layer("crap", true, true), layer("mutation", true, true)}, 3, true},
		{"stops at mutation", []planned{hygieneOn, testsOn, layer("mutation", true, true), layer("coverage", true, true)}, 1, true},
		{"tests before hygiene", []planned{testsOn, hygieneOn}, 0, false},
		{"not tests second", []planned{hygieneOn, layer("coverage", true, true)}, 0, false},
		{"hygiene out of range", []planned{layer("hygiene", false, true), testsOn}, 0, false},
		{"hygiene disabled", []planned{layer("hygiene", true, false), testsOn}, 0, false},
		{"tests out of range", []planned{hygieneOn, layer("tests", false, true)}, 0, false},
		{"tests disabled", []planned{hygieneOn, layer("tests", true, false)}, 0, false},
	}
	for _, tc := range cases {
		end, ok := parallelRange(tc.plan)
		if end != tc.end || ok != tc.ok {
			t.Errorf("%s: parallelRange = (%d,%v), want (%d,%v)", tc.name, end, ok, tc.end, tc.ok)
		}
	}
}

func TestIsChainLayer(t *testing.T) {
	for id, want := range map[string]bool{"coverage": true, "crap": true, "tests": false, "mutation": false} {
		if got := isChainLayer(id); got != want {
			t.Errorf("isChainLayer(%q) = %v, want %v", id, got, want)
		}
	}
}
