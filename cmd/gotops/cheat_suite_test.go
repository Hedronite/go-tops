//go:build cheat

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/baseline"
	"github.com/Hedronite/go-tops/internal/lawpass"
	"github.com/Hedronite/go-tops/internal/laws"
	"github.com/Hedronite/go-tops/internal/report"
)

// The cheat suite (SPEC-m5 G6, GO_TOPS.md §6.7): every custody move that would
// let debt in without paying for it fails through gotops or the ratchet judge.

func TestCheatSuiteBaselineRaise(t *testing.T) {
	dir, fx := initialised(t)
	fx.lint = `{"Issues":[{"FromLinter":"revive","Text":"x","Pos":{"Filename":"a/a.go","Line":3}},{"FromLinter":"revive","Text":"y","Pos":{"Filename":"a/a.go","Line":4}}]}`
	code, stdout, stderr := baselineIn(t, dir)
	if code != 0 {
		t.Fatalf("raising an entry without a record: exit %d, stderr %q", code, stderr)
	}
	got := readLedgerFile(t, dir)
	if got.Ledger.Findings["revive"]["a/a.go"] != 1 {
		t.Fatalf("findings %v: a raise was written without --accept-regression", got.Ledger.Findings)
	}
	if !strings.Contains(stdout, "--accept-regression") {
		t.Fatalf("stdout %q stderr %q must point at --accept-regression", stdout, stderr)
	}
}

func TestCheatSuiteLedgerDelete(t *testing.T) {
	dir := ratchetRepoWithLedger(t)
	if err := os.Remove(filepath.Join(dir, ledgerRel)); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := gotopsEnv(t, dir, nil, "check")
	if code != 2 || !strings.Contains(stderr, "baseline") {
		t.Fatalf("deleted ledger: check exit %d, stderr %q", code, stderr)
	}
}

func TestCheatSuiteJudgedLawsDrop(t *testing.T) {
	old := baseline.File{JudgedLaws: 16, Ledger: baseline.Ledger{}}
	got := baseline.Lower(old, baseline.Measure{JudgedLaws: 15})
	if got.JudgedLaws != 16 {
		t.Fatalf("judged_laws %d, want 16: a drop needs --accept-regression", got.JudgedLaws)
	}
}

func TestCheatSuiteTopsAckOnRLaw(t *testing.T) {
	m := laws.Judge(laws.Input{
		Class: "binary-cli", MaxTier: 1, InRange: true, Reached: true,
		Required: []string{"G-12"},
		Evidence: laws.Evidence{
			LintPassOK: true,
			Lint:       lawpass.LintResult{ByLaw: map[string]int{"G-12": 1}},
			Hygiene:    laws.HygieneEvidence{Ran: true, TidyPass: true, VerifyPass: true, VulnsPass: true},
			Refusals:   map[string]map[string]int{"G-12": {"a.go": 1}},
			Acks:       map[string]map[string]int{"G-12": {"a.go": 1}},
		},
	})
	for _, r := range m {
		if r.ID == "G-12" && r.Verdict != laws.Refuse {
			t.Fatalf("G-12 = %+v, want refuse with //tops:ack (R laws are never ackable)", r)
		}
	}
}

func TestCheatSuiteRaisedLawCountStaysRefuse(t *testing.T) {
	got := laws.ApplyRatchetHeld("ratchet",
		[]laws.Result{{ID: "G-12", Verdict: laws.Refuse}},
		laws.FileCounts{"G-12": {"a.go": 2}},
		laws.FileCounts{"G-12": {"a.go": 1}},
	)
	if got[0].Verdict != laws.Refuse {
		t.Fatalf("raised count: %+v", got[0])
	}
}

func TestCheatSuiteDisabledLawLinter(t *testing.T) {
	m := laws.Judge(laws.Input{
		Class: "binary-cli", MaxTier: 1, InRange: true, Reached: true,
		Required: []string{"G-02"},
		Evidence: laws.Evidence{
			LintPassOK: false,
			Lint:       lawpass.LintResult{ByLaw: map[string]int{}},
		},
	})
	for _, r := range m {
		if r.ID == "G-02" {
			if r.Verdict != laws.NotEvaluated || r.Reason != laws.InputMissing {
				t.Fatalf("G-02 = %+v, want not-evaluated input_missing when the law lint pass did not run", r)
			}
			return
		}
	}
	t.Fatal("G-02 missing from judge output")
}

func TestCheatSuiteWeakMutationPlant(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	bin := buildGotopsFixtureBin(t, repoRoot)
	dir := prepareMutationFixture(t, repoRoot, "weak")
	out, layer, err := runFixtureGate(t, bin, dir)
	if err == nil || layer.Outcome != "fail" {
		t.Fatalf("weak mutation plant: err=%v layer=%+v\n%s", err, layer, out)
	}
}

func TestCheatSuiteUnackedLawViolation(t *testing.T) {
	for _, r := range laws.Judge(laws.Input{
		Class: "binary-cli", MaxTier: 1, InRange: true, Reached: true,
		Required: []string{"G-12"},
		Evidence: laws.Evidence{
			LintPassOK: true,
			Lint:       lawpass.LintResult{ByLaw: map[string]int{"G-12": 1}},
			Hygiene:    laws.HygieneEvidence{Ran: true, TidyPass: true, VerifyPass: true, VulnsPass: true},
			Refusals:   map[string]map[string]int{"G-12": {"main.go": 1}},
		},
	}) {
		if r.ID == "G-12" && r.Verdict == laws.Refuse {
			return
		}
	}
	t.Fatal("G-12 must refuse an unacked finding")
}

// ratchetRepoWithLedger is a ratchet module whose committed ledger matches HEAD.
func ratchetRepoWithLedger(t *testing.T) string {
	t.Helper()
	fx := newFixture()
	fx.rep.Laws.ApplicableJudged = 16
	fx.install(t)
	dir := repoWith(t, ratchetConfig(t), "")
	led := baseline.Init(baseline.Measure{
		Build: cmdBuild, JudgedLaws: 16,
		Functions: map[string]float64{"example.com/app/a.Alpha": 21},
	})
	writeFile(t, dir, ledgerRel, string(baseline.Marshal(led)))
	commitAll(t, dir)
	_ = fx
	return dir
}

func buildGotopsFixtureBin(t *testing.T, repoRoot string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "gotops")
	cmd := exec.CommandContext(context.Background(), "go", "build", "-o", bin, "./cmd/gotops")
	cmd.Dir = repoRoot
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build gotops: %v\n%s", err, string(out))
	}
	return bin
}

func prepareMutationFixture(t *testing.T, repoRoot, caseName string) string {
	t.Helper()
	dir := t.TempDir()
	fixDir := filepath.Join(repoRoot, "testdata", "mutation")
	for _, pair := range [][2]string{
		{filepath.Join(fixDir, "go.mod"), filepath.Join(dir, "go.mod")},
		{filepath.Join(fixDir, "cases", caseName+"_test.go"), filepath.Join(dir, "boundary_test.go")},
		{filepath.Join(repoRoot, "go-tops.lock"), filepath.Join(dir, "go-tops.lock")},
		{filepath.Join(repoRoot, "tools", "go.mod"), filepath.Join(dir, "tools", "go.mod")},
		{filepath.Join(repoRoot, "tools", "go.sum"), filepath.Join(dir, "tools", "go.sum")},
	} {
		copyCheatFile(t, pair[0], pair[1])
	}
	cfgYAML := `protocol: "0.5.0"
version: "0.1.0"
module: example.com/mutationfixture
class: library-core
enforce: hard

toolchain:
  go_floor: "1.26"
  go_current: "1.27"

gates:
  mutation:
    enabled: true
`
	if err := os.WriteFile(filepath.Join(dir, "go-tops.yaml"), []byte(cfgYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "boundary.go"), []byte("package mutation\n\nfunc Below(v, limit int) bool {\n\treturn v == limit\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitCheat(t, dir, "init", "-b", "main")
	runGitCheat(t, dir, "config", "user.name", "Test Author")
	runGitCheat(t, dir, "config", "user.email", "author@example.com")
	runGitCheat(t, dir, "config", "commit.gpgsign", "false")
	runGitCheat(t, dir, "add", ".")
	runGitCheat(t, dir, "commit", "-m", "base")
	runGitCheat(t, dir, "checkout", "-b", "feat")
	copyCheatFile(t, filepath.Join(fixDir, "boundary.go"), filepath.Join(dir, "boundary.go"))
	runGitCheat(t, dir, "commit", "-am", "plant boundary")
	return dir
}

func copyCheatFile(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func runGitCheat(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, string(out))
	}
}

func runFixtureGate(t *testing.T, bin, dir string) (string, report.Layer, error) {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), bin, "gate", "--only", "mutation", "--base", "main")
	cmd.Dir = dir
	cmd.Env = cheatFixtureEnv()
	out, err := cmd.CombinedOutput()
	rep, rerr := report.Load(filepath.Join(dir, report.DefaultPath))
	if rerr != nil {
		t.Fatalf("report.Load: %v\n%s", rerr, string(out))
	}
	var layer report.Layer
	for _, l := range rep.Layers {
		if l.ID == "mutation" {
			layer = l
			break
		}
	}
	return string(out), layer, err
}

func cheatFixtureEnv() []string {
	var env []string
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "CI=") || strings.HasPrefix(entry, "GITHUB_ACTIONS=") {
			continue
		}
		env = append(env, entry)
	}
	return env
}
