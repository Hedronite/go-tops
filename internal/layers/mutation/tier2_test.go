package mutation

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/exempt"
	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/gobuild"
	"github.com/Hedronite/go-tops/internal/mutate"
)

// weakModule has one committed file whose test cannot kill a boundary mutant:
// no diff, so tier 1 would judge nothing.
func weakModule(t *testing.T) string {
	t.Helper()
	return setupGitModule(t, map[string]string{
		"go.mod":    "module example.com/w\n\ngo 1.26\n",
		"w.go":      "package w\n\n// Max returns the larger.\nfunc Max(a, b int) int {\n\tif a > b {\n\t\treturn a\n\t}\n\treturn b\n}\n",
		"w_test.go": "package w\n\nimport \"testing\"\n\nfunc TestMax(t *testing.T) {\n\tif Max(2, 1) != 2 || Max(1, 2) != 2 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n",
	})
}

// allowing sets the allowance the command wiring would read from the baseline.
func allowing(t *testing.T, a mutate.Allowance, err error) {
	t.Helper()
	old := mutate.DefaultAllowance
	mutate.DefaultAllowance = func(context.Context, string, gobuild.Build) (mutate.Allowance, error) { return a, err }
	t.Cleanup(func() { mutate.DefaultAllowance = old })
}

func tierTwo(t *testing.T, dir string) *gate.Env {
	t.Helper()
	env := overlayEnv(t, dir)
	env.MaxTier = 2
	return env
}

// §6.4: at tier 2 the whole module is judged, per file, against the survivors
// entries; with no entry a survivor fails.
func TestTierTwoJudgesTheWholeModulePerFile(t *testing.T) {
	dir := weakModule(t)
	if got := (Layer{}).Run(context.Background(), overlayEnv(t, dir)); got.Outcome != gate.Vacuous {
		t.Fatalf("tier 1: %+v", got)
	}
	for name, c := range map[string]struct {
		allow mutate.Allowance
		want  gate.Outcome
		text  string
	}{
		"no record":      {mutate.Allowance{}, gate.Fail, "w.go: 1 unexplained survivor(s), over its survivors entry of 0"},
		"held debt":      {mutate.Allowance{Recorded: true, Files: map[string]int{"w.go": 1}}, gate.Pass, "whole module"},
		"over the entry": {mutate.Allowance{Recorded: true, Files: map[string]int{"x.go": 5}}, gate.Fail, "over its survivors entry of 0"},
		"another build":  {mutate.Allowance{OtherBuild: "linux/amd64", Files: map[string]int{"w.go": 9}}, gate.Fail, "apply to the ledger build only (linux/amd64)"},
		"not on record":  {mutate.Allowance{Files: map[string]int{"w.go": 9}}, gate.Fail, "entry of 0"},
	} {
		allowing(t, c.allow, nil)
		got := (Layer{}).Run(context.Background(), tierTwo(t, dir))
		if got.Outcome != c.want || !strings.Contains(got.Reason, c.text) {
			t.Errorf("%s: %s %q", name, got.Outcome, got.Reason)
		}
		if got.Details["survived_unexplained"] != 1 || got.Details["base"] != "HEAD" {
			t.Errorf("%s: details %v", name, got.Details)
		}
	}
}

// The check of a provisional record asks for equality, not a ceiling.
func TestTierTwoChecksAProvisionalRecord(t *testing.T) {
	dir := weakModule(t)
	env := tierTwo(t, dir)
	env.FirstRecord = true
	allowing(t, mutate.Allowance{Recorded: true, Files: map[string]int{"w.go": 2}}, nil)
	got := (Layer{}).Run(context.Background(), env)
	if got.Outcome != gate.Fail || !strings.Contains(got.Reason, "the survivors entry is 2 and this run has 1") || !strings.Contains(got.Reason, "provisional") {
		t.Errorf("%s %q", got.Outcome, got.Reason)
	}
	allowing(t, mutate.Allowance{Recorded: true, Files: map[string]int{"w.go": 1}}, nil)
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Pass {
		t.Errorf("an equal record: %s %q", got.Outcome, got.Reason)
	}
}

// Without the command wiring a tier 2 run allows nothing.
func TestTierTwoWithoutAnAllowanceHoldsNothing(t *testing.T) {
	dir := weakModule(t)
	old := mutate.DefaultAllowance
	mutate.DefaultAllowance = nil
	t.Cleanup(func() { mutate.DefaultAllowance = old })
	if got := (Layer{}).Run(context.Background(), tierTwo(t, dir)); got.Outcome != gate.Fail {
		t.Errorf("%+v", got)
	}
}

func TestTierTwoFailsOnWhatItCannotRead(t *testing.T) {
	dir := weakModule(t)
	allowing(t, mutate.Allowance{}, errors.New("baseline unreadable"))
	if got := (Layer{}).Run(context.Background(), tierTwo(t, dir)); got.Outcome != gate.Fail || got.Reason != "baseline unreadable" {
		t.Errorf("%+v", got)
	}
	env := tierTwo(t, dir)
	env.MutationShards = "shards"
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Fail || !strings.Contains(got.Reason, "shards") {
		t.Errorf("no shards: %+v", got)
	}
	if got := runWhole(context.Background(), tierTwo(t, t.TempDir()), gobuild.Build{}); got.Outcome != gate.Fail {
		t.Errorf("no repository: %+v", got)
	}
	noGit := tierTwo(t, dir)
	noGit.Exec = missing{}
	if got := runWhole(context.Background(), noGit, gobuild.Build{}); got.Outcome != gate.ToolMissing {
		t.Errorf("a missing program: %+v", got)
	}
}

type missing struct{}

func (missing) Run(context.Context, gate.Cmd) (gate.Output, error) {
	return gate.Output{}, gate.ErrNotFound
}

// Shard results are read from a directory relative to the module or absolute.
func TestTierTwoReadsShardResults(t *testing.T) {
	dir := weakModule(t)
	env := tierTwo(t, dir)
	build, err := gobuild.Resolve(context.Background(), dir, gobuild.Build{CGOEnabled: true})
	if err != nil {
		t.Fatal(err)
	}
	s, err := mutate.RunShard(context.Background(), *env, build, 1, 1, mutate.OverlayOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Write(filepath.Join(dir, "shards")); err != nil {
		t.Fatal(err)
	}
	allowing(t, mutate.Allowance{Recorded: true, Files: map[string]int{"w.go": 1}}, nil)
	for _, root := range []string{"shards", filepath.Join(dir, "shards")} {
		env.MutationShards = root
		ev, err := Whole(context.Background(), env, build)
		if err != nil || ev.UnexplainedByFile()["w.go"] != 1 {
			t.Errorf("%s: %v %v", root, ev.UnexplainedByFile(), err)
		}
	}
}

func survivor(file, mutator string, explained bool) mutate.Survivor {
	s := mutate.Survivor{Key: mutate.SurvivorKey{File: file, Function: "F", Mutator: mutator, LineHash: "h"}, Status: "LIVED"}
	if explained {
		by := "ledger"
		s.Explained = &by
	}
	return s
}

// The reason names the first files and counts the rest, and every exemption
// problem fails the run.
func TestTheTierTwoReasonNamesWhatFailed(t *testing.T) {
	ev := mutate.Evaluation{Mutants: 7, NotMeasured: 2, TimedOut: 1}
	for _, f := range []string{"a.go", "b.go", "c.go", "d.go", "e.go", "f.go", "g.go"} {
		ev.Survivors = append(ev.Survivors, survivor(f, "X", false))
	}
	got := judgeWhole(ev, mutate.Allowance{}, false)
	for _, want := range []string{"2 not measured", "1 timed out", "e.go: 1 unexplained", "and 2 more"} {
		if !strings.Contains(got.Reason, want) {
			t.Errorf("reason lacks %q: %s", want, got.Reason)
		}
	}
	if strings.Contains(got.Reason, "f.go") || got.Outcome != gate.Fail {
		t.Errorf("%s %s", got.Outcome, got.Reason)
	}
	five := judgeWhole(mutate.Evaluation{Survivors: ev.Survivors[:5]}, mutate.Allowance{}, false)
	if strings.Contains(five.Reason, "more") || strings.Contains(five.Reason, "not measured") || strings.Contains(five.Reason, "timed out") {
		t.Errorf("%s", five.Reason)
	}
	clean := judgeWhole(mutate.Evaluation{ExemptionProblems: []exempt.Problem{{Message: "stale exemption"}}}, mutate.Allowance{}, false)
	if clean.Outcome != gate.Fail || !strings.Contains(clean.Reason, "stale exemption") {
		t.Errorf("%+v", clean)
	}
	if ok := judgeWhole(mutate.Evaluation{}, mutate.Allowance{}, false); ok.Outcome != gate.Pass || ok.Reason != "whole module; 0 mutants" {
		t.Errorf("%+v", ok)
	}
}
