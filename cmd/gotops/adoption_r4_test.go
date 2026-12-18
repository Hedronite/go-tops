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

// TestAdoptionHoldsADelegatedLintLaw is M5-R9 R4 end to end: a module whose only
// debt is a lint-delegated law finding (errcheck, G-12) gets the law row in the
// first ledger, and the first gate passes on it. The gate's own measure has to
// subtract the law pass's findings exactly as the write did, or the run counts the
// finding under `findings` and fails on a row the ledger never recorded.
func TestAdoptionHoldsADelegatedLintLaw(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		t.Skip("the pinned golangci-lint is not on PATH")
	}
	useRealLawPass(t)
	repo := t.TempDir()
	dir := repo
	writeFile(t, dir, "go.mod", "module github.com/acme/delegated\n\ngo 1.26\n")
	writeFile(t, dir, "plant.go", delegatedModule(false))
	writeFile(t, dir, "plant_test.go", delegatedTest(false))
	cgo := []string{"CGO_ENABLED=1"}
	adGit(t, repo, "init", "-q", "-b", "main")
	adGit(t, repo, "add", "-A")
	adGit(t, repo, "commit", "-q", "-m", "a module that removes a file")
	adGit(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	adGit(t, repo, "checkout", "-q", "-b", "adopt")
	writeFile(t, dir, ".gitignore", ".go-tops/bin/\n.go-tops/report.json\n.go-tops/cover.out\n.go-tops/lint-style.json\n")

	if code, stdout, stderr := gotopsEnv(t, dir, nil, "init", "--class", "library-core", "--owner", "acme"); code != 0 {
		t.Fatalf("init: exit %d\n%s\n%s", code, stdout, stderr)
	}
	code, stdout, stderr := gotopsEnv(t, dir, cgo, "baseline", "--init")
	if code != 0 || !strings.Contains(stdout, ".go-tops/baseline.json written") {
		t.Fatalf("baseline --init: exit %d\n%s\n%s", code, stdout, stderr)
	}
	led := lawLedger(t, dir)
	if led.Ledger.Laws["G-12"]["plant.go"] != 1 {
		t.Fatalf("laws %v, want the G-12 row for the unchecked remove", led.Ledger.Laws)
	}
	if _, doubled := led.Ledger.Findings["errcheck"]; doubled {
		t.Fatalf("findings %v: the law pass counted the remove, so it is no findings row", led.Ledger.Findings)
	}
	adGit(t, repo, "add", "-A")
	adGit(t, repo, "commit", "-q", "-m", "adopt Go-TOPS")

	// The first gate, with no source edit: it must judge G-12 held and count no
	// `findings errcheck` line of its own.
	code, stdout, stderr = gotopsEnv(t, dir, cgo, "gate", "--base", "origin/main")
	if code != 0 {
		t.Fatalf("the first gate: exit %d\n%s\n%s", code, stdout, stderr)
	}
	if v := lawVerdictFromReport(t, dir, "G-12"); v != "held" {
		t.Fatalf("G-12 verdict %q, want held", v)
	}
	if strings.Contains(stdout+stderr, "findings errcheck") || strings.Contains(lawRead(t, dir, ".go-tops/report.json"), "findings errcheck") {
		t.Fatalf("the gate counted the finding under findings as well:\n%s", stdout+stderr)
	}

	// A second unchecked remove raises the law count: the run refuses, and
	// --accept-regression records it.
	adGit(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	adGit(t, repo, "checkout", "-q", "-b", "raise")
	writeFile(t, dir, "plant.go", delegatedModule(true))
	writeFile(t, dir, "plant_test.go", delegatedTest(true))
	adGit(t, repo, "commit", "-q", "-a", "-m", "a second unchecked remove")
	code, stdout, stderr = gotopsEnv(t, dir, cgo, "gate", "--base", "origin/main")
	if code != 1 || !strings.Contains(stdout+stderr, "laws G-12 plant.go: counts 2, over its ledger entry 1") {
		t.Fatalf("a second instance: exit %d\n%s\n%s", code, stdout, stderr)
	}
	if code, stdout, stderr := gotopsEnv(t, dir, cgo, "baseline", "--accept-regression",
		"--reason", "a second unchecked remove stays for now", "--owner", "legacy-owners"); code != 0 {
		t.Fatalf("accept: exit %d\n%s\n%s", code, stdout, stderr)
	}
	adGit(t, repo, "commit", "-q", "-a", "-m", "accept the second remove")
	if code, stdout, stderr := gotopsEnv(t, dir, cgo, "gate", "--base", "origin/main"); code != 0 {
		t.Fatalf("after the accept: exit %d\n%s\n%s", code, stdout, stderr)
	}
}

// delegatedModule is n production functions with an unchecked os.Remove.
func delegatedModule(second bool) string {
	s := "package delegated\n\nimport \"os\"\n\n// Remove removes the file.\nfunc Remove(p string) { os.Remove(p) }\n"
	if second {
		s += "\n// RemoveAgain removes it too.\nfunc RemoveAgain(p string) { os.Remove(p) }\n"
	}
	return s
}

// delegatedTest exercises the module's functions, so the coverage layer passes.
func delegatedTest(second bool) string {
	s := `package delegated

import "testing"

func TestRemove(t *testing.T) {
	Remove("/nonexistent/go-tops-test")
}
`
	if second {
		s += `
func TestRemoveAgain(t *testing.T) {
	RemoveAgain("/nonexistent/go-tops-test")
}
`
	}
	return s
}

// lawVerdictFromReport is one law's verdict in the last gate report.
func lawVerdictFromReport(t *testing.T, dir, id string) string {
	t.Helper()
	rep := lawLedgerReport(t, dir)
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

// lawLedgerReport reads the last gate report of the module.
func lawLedgerReport(t *testing.T, dir string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, ".go-tops", "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rep map[string]any
	if err := json.Unmarshal(b, &rep); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	return rep
}
