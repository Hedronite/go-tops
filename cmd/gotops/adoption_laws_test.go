//go:build adoption

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestAdoptionRecordsLawRows is GO_TOPS.md §6.7 adoption steps 2 and 5 for the
// laws kind (M5-R9 F1): a module whose only debt is a law finding gets its law
// row in the first ledger, the first gate passes with the law held and no source
// edit, a second violation refuses naming the law, --accept-regression records
// it, and the gate passes again. The finding is G-17, an analyzer law, so the
// gate's own hygiene lint stays clean while the law pass refuses it: the two
// readers are separate on purpose.
func TestAdoptionRecordsLawRows(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		t.Skip("the pinned golangci-lint is not on PATH")
	}
	useRealLawPass(t)
	repo := t.TempDir()
	dir := repo
	writeFile(t, dir, "go.mod", "module github.com/acme/laws\n\ngo 1.26\n")
	writeFile(t, dir, "laws.go", lawModule(false))
	writeFile(t, dir, "laws_test.go", lawModuleTest(false))
	cgo := []string{"CGO_ENABLED=1"}
	adGit(t, repo, "init", "-q", "-b", "main")
	adGit(t, repo, "add", "-A")
	adGit(t, repo, "commit", "-q", "-m", "a module with one detached context")
	adGit(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	adGit(t, repo, "checkout", "-q", "-b", "adopt")
	writeFile(t, dir, ".gitignore", ".go-tops/bin/\n.go-tops/report.json\n.go-tops/cover.out\n.go-tops/lint-style.json\n")

	// 1. init and the first ledger: the law row is measured by the write, not
	// hand-written, and judged_laws says the run judged the required set.
	if code, stdout, stderr := gotopsEnv(t, dir, nil, "init", "--class", "library-core", "--owner", "acme"); code != 0 {
		t.Fatalf("init: exit %d\n%s\n%s", code, stdout, stderr)
	}
	code, stdout, stderr := gotopsEnv(t, dir, cgo, "baseline", "--init")
	if code != 0 || !strings.Contains(stdout, ".go-tops/baseline.json written") {
		t.Fatalf("baseline --init: exit %d\n%s\n%s", code, stdout, stderr)
	}
	led := lawLedger(t, dir)
	if led.Ledger.Laws["G-17"]["laws.go"] != 1 {
		t.Fatalf("the first ledger has laws %v, want G-17 laws.go 1", led.Ledger.Laws)
	}
	if led.JudgedLaws != 33 {
		t.Fatalf("judged_laws %d, want 33", led.JudgedLaws)
	}

	// 2. Commit, and the first gate passes on the held law with no source edit.
	adGit(t, repo, "add", "-A")
	adGit(t, repo, "commit", "-q", "-m", "adopt Go-TOPS")
	code, rep := adGate(t, dir)
	adAssertPasses(t, code, rep, "the first ledger, with the law held")
	adAssertJudged(t, dir, code, "the first ledger, with the law held")
	if v := lawVerdict(t, rep, "G-17"); v != "held" {
		t.Fatalf("G-17 verdict %q, want held", v)
	}

	// 3. A second detached context raises the count: the gate refuses, naming
	// the law, and the run fails.
	adGit(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	adGit(t, repo, "checkout", "-q", "-b", "raise")
	writeFile(t, dir, "laws.go", lawModule(true))
	writeFile(t, dir, "laws_test.go", lawModuleTest(true))
	adGit(t, repo, "commit", "-q", "-a", "-m", "a second detached context")
	code, rep = adGate(t, dir)
	if got := lawVerdict(t, rep, "G-17"); got != "refuse" {
		t.Fatalf("G-17 verdict %q, want refuse; summary %v", got, rep["summary"])
	}
	if !strings.Contains(strings.Join(failed(t, rep), ","), "laws") {
		t.Fatalf("the refused law must fail the run: %v", rep["summary"])
	}

	// 4. --accept-regression records the law row, and the gate passes again.
	code, stdout, stderr = gotopsEnv(t, dir, cgo, "baseline", "--accept-regression",
		"--reason", "a second detached context is accepted in legacy code", "--owner", "legacy-owners")
	if code != 0 || !strings.Contains(stdout, "1 regression(s) recorded") {
		t.Fatalf("baseline --accept-regression: exit %d\n%s\n%s", code, stdout, stderr)
	}
	led = lawLedger(t, dir)
	if led.Ledger.Laws["G-17"]["laws.go"] != 2 {
		t.Fatalf("after the accept the ledger has laws %v, want G-17 laws.go 2", led.Ledger.Laws)
	}
	if len(led.Regressions) != 1 || led.Regressions[0].Kind != "laws" || led.Regressions[0].Key != "G-17:laws.go" {
		t.Fatalf("regressions %+v", led.Regressions)
	}
	adGit(t, repo, "commit", "-q", "-a", "-m", "accept the held law row")
	code, rep = adGate(t, dir)
	adAssertPasses(t, code, rep, "after the law row is recorded")
	adAssertJudged(t, dir, code, "after the law row is recorded")

	// 5. A law pass that produces no output refuses the write (M5-R9 R2): with
	// .go-tops/lint-laws.json made unwritable the law pass judges too few required laws, and
	// the write stops instead of recording debt it never measured.
	before := lawLedgerBytes(t, dir)
	blocked := filepath.Join(dir, ".go-tops", "lint-laws.json")
	if err := os.RemoveAll(blocked); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "x"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, stderr = gotopsEnv(t, dir, cgo, "baseline")
	if code == 0 || !strings.Contains(stderr, "the law pass") {
		t.Errorf("a law pass with no output: exit %d, stderr %q, want a refusal naming the law pass", code, stderr)
	}
	if after := lawLedgerBytes(t, dir); after != before {
		t.Error("a refused write changed the ledger")
	}
	if err := os.RemoveAll(blocked); err != nil {
		t.Fatal(err)
	}
}

// lawModuleTest exercises the module's functions, so the coverage layer passes:
// the gate is expected to exit 0 once the law row is recorded.
func lawModuleTest(second bool) string {
	s := `package laws

import "testing"

func TestDetach(t *testing.T) {
	if Detach() == nil {
		t.Fatal("nil context")
	}
}
`
	if second {
		s += `
func TestDetachAgain(t *testing.T) {
	if DetachAgain() == nil {
		t.Fatal("nil context")
	}
}
`
	}
	return s
}

// lawModule is the module's one production file: Detach starts from a detached
// context, which G-17 refuses outside main, wiring and tests. second adds one
// more instance in the same file.
func lawModule(second bool) string {
	s := "package laws\n\nimport \"context\"\n\n" +
		"// Detach starts from a detached context.\n" +
		"func Detach() context.Context { return context.Background() }\n"
	if second {
		s += "\n// DetachAgain is the second instance.\n" +
			"func DetachAgain() context.Context { return context.Background() }\n"
	}
	return s
}

// useRealLawPass turns the stub off here and in every gotops subprocess this test
// starts, so the delegated law pass runs golangci-lint for real (the subprocess
// re-runs the package's init, which reads the same environment).
func useRealLawPass(t *testing.T) {
	t.Helper()
	t.Setenv("GOTOPS_TEST_LAW_PASS", "real")
	old := testLawPass
	testLawPass = nil
	t.Cleanup(func() { testLawPass = old })
}

// lawLedgerBytes is the ledger as it is on disk, for a write that must not touch it.
func lawLedgerBytes(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, ".go-tops", "baseline.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// lawLedger reads the ledger the module wrote.
func lawLedger(t *testing.T, dir string) lawLedgerFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, ".go-tops", "baseline.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f lawLedgerFile
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	return f
}

type lawLedgerFile struct {
	JudgedLaws int `json:"judged_laws"`
	Ledger     struct {
		Findings map[string]map[string]int `json:"findings"`
		Laws     map[string]map[string]int `json:"laws"`
	} `json:"ledger"`
	Regressions []struct {
		Kind string `json:"kind"`
		Key  string `json:"key"`
	} `json:"regressions"`
}

// lawVerdict is one law's verdict in the gate's report.
func lawVerdict(t *testing.T, rep map[string]any, id string) string {
	t.Helper()
	for _, r := range array(t, object(t, rep["laws"])["results"]) {
		m := object(t, r)
		if m["id"] == id {
			if s, ok := m["verdict"].(string); ok {
				return s
			}
		}
	}
	t.Fatalf("no %s result in the report", id)
	return ""
}
