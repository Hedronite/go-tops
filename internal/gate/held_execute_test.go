package gate

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/Hedronite/go-tops/internal/lawpass"
	"github.com/Hedronite/go-tops/internal/laws"
	"github.com/Hedronite/go-tops/internal/report"
)

func writeHeldLedger(t *testing.T, dir string, perFile int) {
	t.Helper()
	base := filepath.Join(dir, ".go-tops", "baseline.json")
	if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
		t.Fatal(err)
	}
	raw := `{
  "build": {"goos":"linux","goarch":"amd64","tags":[],"cgo_enabled":true},
  "judged_laws": 16,
  "ledger": {"laws": {"G-12": {"a.go": ` + strconv.Itoa(perFile) + `}}}
}`
	if err := os.WriteFile(base, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
}

func lawPassWithG12(n int) func(context.Context, *Env) (lawpass.LintResult, error) {
	return func(context.Context, *Env) (lawpass.LintResult, error) {
		issues := make([]lawpass.LintIssue, n)
		for i := range issues {
			issues[i] = lawpass.LintIssue{
				FromLinter: "errcheck",
				Pos: struct {
					Filename string
					Line     int
				}{Filename: "a.go", Line: i + 1},
			}
		}
		return lawpass.LintResult{ByLaw: map[string]int{"G-12": n}, Issues: issues}, nil
	}
}

func heldTestJudge(in laws.Input) []laws.Result {
	rs := laws.Judge(in)
	for i := range rs {
		if rs[i].ID == "G-12" || rs[i].OutOfRange || !in.Reached {
			continue
		}
		rs[i].Verdict, rs[i].Reason = laws.Allow, ""
	}
	return rs
}

func verdictFor(t *testing.T, r *Run, id string) string {
	t.Helper()
	for _, row := range r.Report.Laws.Results {
		if row.ID == id {
			return row.Verdict
		}
	}
	t.Fatalf("no law row for %s in %+v", id, r.Report.Laws.Results)
	return ""
}

func TestExecuteRatchetHeldAtLedgerEntry(t *testing.T) {
	dir := t.TempDir()
	writeHeldLedger(t, dir, 2)
	d := deps(gateLayers(nil, nil))
	d.Dir = dir
	ex := newExec()
	d.Exec, d.Tools = ex, &ToolResolver{Dir: dir, Exec: ex}
	d.LawPass = lawPassWithG12(2)
	d.Laws = heldTestJudge
	d.Ratchet = func(_ context.Context, _ *Env, layers []report.Layer) (*RatchetVerdict, error) {
		return passVerdict(layers), nil
	}
	c := ratchetConfig("ratchet")
	c.RequiredLaws = []string{"G-12", "G-02"}
	r := mustRun(t, c, opts(), d)
	if verdictFor(t, r, "G-12") != string(laws.Held) {
		t.Fatalf("verdict=%s", verdictFor(t, r, "G-12"))
	}
	if contains(r.Report.Summary.Failed, "laws") {
		t.Fatalf("laws in failed: %v", r.Report.Summary.Failed)
	}
}

func TestExecuteRatchetHeldSkippedWhenStopped(t *testing.T) {
	dir := t.TempDir()
	writeHeldLedger(t, dir, 2)
	d := deps(gateLayers(nil, map[string]Outcome{"hygiene": Fail}))
	d.Dir = dir
	ex := newExec()
	d.Exec, d.Tools = ex, &ToolResolver{Dir: dir, Exec: ex}
	d.LawPass = lawPassWithG12(2)
	d.Laws = heldTestJudge
	o := opts()
	o.FailFast = true
	c := ratchetConfig("ratchet")
	c.RequiredLaws = []string{"G-12", "G-02"}
	r := mustRun(t, c, o, d)
	if verdictFor(t, r, "G-12") == string(laws.Held) {
		t.Fatalf("stopped run must not rewrite to held: %s", verdictFor(t, r, "G-12"))
	}
}

func TestExecuteRatchetNoLedgerKeepsRefuse(t *testing.T) {
	dir := t.TempDir()
	d := deps(gateLayers(nil, nil))
	d.Dir = dir
	ex := newExec()
	d.Exec, d.Tools = ex, &ToolResolver{Dir: dir, Exec: ex}
	d.LawPass = lawPassWithG12(1)
	d.Laws = heldTestJudge
	d.Ratchet = func(_ context.Context, _ *Env, layers []report.Layer) (*RatchetVerdict, error) {
		return passVerdict(layers), nil
	}
	c := ratchetConfig("ratchet")
	c.RequiredLaws = []string{"G-12", "G-02"}
	r := mustRun(t, c, opts(), d)
	if verdictFor(t, r, "G-12") != string(laws.Refuse) {
		t.Fatalf("no ledger: %s", verdictFor(t, r, "G-12"))
	}
}

func TestExecuteHardKeepsRefuseDespiteLedger(t *testing.T) {
	dir := t.TempDir()
	writeHeldLedger(t, dir, 2)
	d := deps(gateLayers(nil, nil))
	d.Dir = dir
	ex := newExec()
	d.Exec, d.Tools = ex, &ToolResolver{Dir: dir, Exec: ex}
	d.LawPass = lawPassWithG12(2)
	d.Laws = heldTestJudge
	c := cfg()
	c.RequiredLaws = []string{"G-12", "G-02"}
	r := mustRun(t, c, opts(), d)
	if verdictFor(t, r, "G-12") != string(laws.Refuse) {
		t.Fatalf("hard: %s", verdictFor(t, r, "G-12"))
	}
}

func TestExecuteAdvisorySkipsHeldRewrite(t *testing.T) {
	dir := t.TempDir()
	writeHeldLedger(t, dir, 2)
	d := deps(gateLayers(nil, nil))
	d.Dir = dir
	ex := newExec()
	d.Exec, d.Tools = ex, &ToolResolver{Dir: dir, Exec: ex}
	d.LawPass = lawPassWithG12(2)
	d.Laws = heldTestJudge
	c := ratchetConfig("advisory")
	c.RequiredLaws = []string{"G-12", "G-02"}
	r := mustRun(t, c, opts(), d)
	if verdictFor(t, r, "G-12") != string(laws.Refuse) {
		t.Fatalf("advisory: %s", verdictFor(t, r, "G-12"))
	}
}

func TestExecuteRatchetRaisedCountStillRefuses(t *testing.T) {
	dir := t.TempDir()
	writeHeldLedger(t, dir, 1)
	d := deps(gateLayers(nil, nil))
	d.Dir = dir
	ex := newExec()
	d.Exec, d.Tools = ex, &ToolResolver{Dir: dir, Exec: ex}
	d.LawPass = lawPassWithG12(2)
	d.Laws = heldTestJudge
	d.Ratchet = func(_ context.Context, _ *Env, layers []report.Layer) (*RatchetVerdict, error) {
		return passVerdict(layers), nil
	}
	c := ratchetConfig("ratchet")
	c.RequiredLaws = []string{"G-12", "G-02"}
	r := mustRun(t, c, opts(), d)
	if verdictFor(t, r, "G-12") != string(laws.Refuse) {
		t.Fatalf("verdict=%s", verdictFor(t, r, "G-12"))
	}
}
