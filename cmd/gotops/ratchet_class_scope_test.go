package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/baseline"
	"github.com/Hedronite/go-tops/internal/cli"
	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/lawpass"
	"github.com/Hedronite/go-tops/internal/laws"
	"github.com/Hedronite/go-tops/internal/report"
)

// A binary-service module under ratchet with a pair of non-applicable
// library-core patterns: an undocumented exported function (G-21) and a
// package-level mutable var (G-24). The law pass and analyzers report both,
// plus applicable laws G-12 and G-20. The class filter must keep G-21 and G-24
// out of the baseline ledger and out of the ratchet's law counts, so
// baseline --init followed by gate under enforce: ratchet passes with no
// G-21 or G-24 rows.

const scopeServiceSource = `package main

var counter = 0

// Run returns the counter.
func Run() int { return counter }

func Exported() {}
`

const scopeServiceProfile = `mode: atomic
example.com/app/cmd/app/main.go:3.1,9.2 3 3
`

const scopeServiceLint = `{"Issues":[]}`

// scopeLayer is a deterministic stand-in for the four feeding layers. Their
// figures are schema-valid so the real gate report and ledger paths run.
type scopeLayer struct {
	id    string
	needs []string
}

func (l scopeLayer) ID() string      { return l.id }
func (l scopeLayer) Tier() int       { return 1 }
func (l scopeLayer) Needs() []string { return l.needs }

func (l scopeLayer) Run(context.Context, *gate.Env) gate.Result {
	switch l.id {
	case "hygiene":
		pass := func() map[string]any { return map[string]any{"outcome": "pass"} }
		return gate.Result{Outcome: gate.Pass, Details: map[string]any{
			"golangci_lint": "v2.15.0", "findings": 0,
			"tidy": pass(), "verify": pass(),
			"toolchain":       map[string]any{"outcome": "pass", "go_version": "go1.27.4", "pinned": "go1.27.4"},
			"format":          map[string]any{"outcome": "pass", "files": []any{}},
			"lint":            map[string]any{"outcome": "pass", "findings": 0, "by_linter": map[string]any{}},
			"vulnerabilities": map[string]any{"outcome": "pass", "db_last_modified": "2026-11-17T09:12:44Z", "time_dependent": true, "fail_on": "reachable", "reachable": []any{}, "other": 0},
			"licenses":        map[string]any{"outcome": "pass", "allowed": []any{"MIT"}},
		}}
	case "tests":
		return gate.Result{Outcome: gate.Pass, Details: map[string]any{"packages": 1, "tests": 1, "race": true, "skipped": 0, "shuffle_seed": 7}}
	case "coverage":
		return gate.Result{Outcome: gate.Pass, Details: map[string]any{"statements_pct": 100.0, "floor": 75.0, "profile_bytes": 40}}
	case "crap":
		return gate.Result{Outcome: gate.Pass, Details: map[string]any{"cap": 10.0, "violations": []any{}}}
	default:
		return gate.Result{Outcome: gate.Pass}
	}
}

func scopeLayers() []gate.Layer {
	return []gate.Layer{
		scopeLayer{id: "hygiene"},
		scopeLayer{id: "tests"},
		scopeLayer{id: "coverage", needs: []string{"tests"}},
		scopeLayer{id: "crap", needs: []string{"coverage"}},
	}
}

func scopeLawPass(context.Context, *gate.Env) (lawpass.LintResult, error) {
	issues := []lawpass.LintIssue{
		{
			FromLinter: "revive",
			Text:       "exported function Exported should have comment or be unexported",
			Pos:        lawpass.Pos{Filename: "cmd/app/main.go", Line: 8, Column: 1},
		},
		{
			FromLinter: "errcheck",
			Text:       "Error return value is not checked",
			Pos:        lawpass.Pos{Filename: "cmd/app/main.go", Line: 6, Column: 2},
		},
	}
	return lawpass.LintResult{
		ByLaw:  map[string]int{"G-12": 1, "G-21": 1},
		Issues: issues,
	}, nil
}

func scopeLawsRun(context.Context, string, string) (laws.RunnerResult, error) {
	return laws.RunnerResult{
		OK:    true,
		ByLaw: map[string]int{"G-20": 1, "G-24": 1},
		ByLawFile: map[string]map[string]int{
			"G-20": {"cmd/app/main.go": 1},
			"G-24": {"cmd/app/main.go": 1},
		},
	}, nil
}

func scopeServiceRatchetConfig(t *testing.T) string {
	t.Helper()
	cfg := strings.Replace(goodConfig(t), "class: binary-cli", "class: binary-service", 1)
	return strings.Replace(cfg, "enforce: hard", "enforce: ratchet", 1)
}

func TestRatchetBinaryServiceExcludesNonApplicableLawRows(t *testing.T) {
	dir := repoWith(t, scopeServiceRatchetConfig(t), "")
	writeFile(t, dir, "cmd/app/main.go", scopeServiceSource)
	writeFile(t, dir, ".go-tops/cover.out", scopeServiceProfile)
	writeFile(t, dir, ".go-tops/lint-style.json", scopeServiceLint)

	oldFeeding := runFeeding
	t.Cleanup(func() { runFeeding = oldFeeding })
	runFeeding = func(ctx context.Context, dir string, cfg gate.Config) (feedingRun, error) {
		cfg.Enforce = "hard"
		res, err := gate.Execute(ctx, cfg, gate.Options{MaxTier: 1}, gate.Deps{
			Dir: dir, Layers: scopeLayers(), ToolVersion: "test",
			LawPass: scopeLawPass, LawsRun: scopeLawsRun,
		})
		if err != nil {
			return feedingRun{}, err
		}
		return feedingRun{Report: res.Report, Refusals: res.LawRefusals, Findings: res.LawFindings}, nil
	}

	code, stdout, stderr := baselineIn(t, dir, "--init")
	if code != 0 {
		t.Fatalf("baseline --init: exit %d\n%s\n%s", code, stdout, stderr)
	}
	f := readLedgerFile(t, dir)
	for _, id := range []string{"G-21", "G-24"} {
		if rows, ok := f.Ledger.Laws[id]; ok {
			t.Errorf("baseline --init recorded non-applicable %s rows: %v", id, rows)
		}
	}
	if f.Ledger.Laws["G-12"]["cmd/app/main.go"] != 1 || f.Ledger.Laws["G-20"]["cmd/app/main.go"] != 1 {
		t.Errorf("baseline --init lost applicable law rows: %v", f.Ledger.Laws)
	}
	if want := len(laws.Required("binary-service")); f.JudgedLaws != want {
		t.Errorf("judged_laws = %d, want %d", f.JudgedLaws, want)
	}

	// Keep only the applicable rows, as an adopter ledger written by
	// `baseline --accept-regression --new-laws` holds, and commit it so the
	// gate's ratchet reads it from the ledger leg.
	delete(f.Ledger.Laws, "G-21")
	delete(f.Ledger.Laws, "G-24")
	writeFile(t, dir, ledgerRel, string(baseline.Marshal(f)))
	commitAll(t, dir)

	var out, errOut bytes.Buffer
	env := cli.NewEnv(&out, &errOut)
	code = gate.Main(context.Background(), []string{"--base", "HEAD"}, gate.CommandDeps{
		Dir: dir, LoadConfig: loadGateConfig, ToolVersion: "test", ScanAcks: scanAcks,
		Layers: scopeLayers(), LawPass: scopeLawPass, LawsRun: scopeLawsRun,
	}, env.Stdout, env.Stderr)
	if code != 0 {
		t.Fatalf("gate under ratchet: exit %d\nstdout:\n%s\nstderr:\n%s", code, out.String(), errOut.String())
	}
	rep, err := report.Load(filepath.Join(dir, report.DefaultPath))
	if err != nil {
		t.Fatalf("load report: %v\n%s", err, out.String())
	}
	if rep.Ratchet == nil || rep.Ratchet.Outcome != "pass" {
		t.Fatalf("ratchet = %+v, want pass", rep.Ratchet)
	}
	if rep.Summary.Outcome != "pass" || rep.Summary.ExitCode != 0 {
		t.Fatalf("summary = %+v, want pass with exit 0", rep.Summary)
	}
	for _, l := range rep.Layers {
		if l.Outcome != "pass" {
			t.Errorf("layer %s = %s (%s), want pass", l.ID, l.Outcome, l.Reason)
		}
	}
	for _, r := range rep.Laws.Results {
		if r.ID == "G-21" || r.ID == "G-24" {
			t.Errorf("report carries non-applicable law result %s", r.ID)
		}
	}
}
