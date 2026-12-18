//go:build adoption

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestAdoptionKeepsStricterAdopterFindings is M5-R9 R3 end to end: an adopter
// whose own lint is stricter than the law pass's kit config keeps those findings
// under `findings`, and a second instance refuses. The plant is errcheck on
// `(io.ReadCloser).Close`, which the law pass's G-12 config excludes and the
// adopter config here does not.
func TestAdoptionKeepsStricterAdopterFindings(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		t.Skip("the pinned golangci-lint is not on PATH")
	}
	useRealLawPass(t)
	repo := t.TempDir()
	dir := repo
	writeFile(t, dir, "go.mod", "module github.com/acme/stricter\n\ngo 1.26\n")
	writeFile(t, dir, "close.go", stricterModule(1))
	writeFile(t, dir, "close_test.go", stricterTest(1))
	cgo := []string{"CGO_ENABLED=1"}
	adGit(t, repo, "init", "-q", "-b", "main")
	adGit(t, repo, "add", "-A")
	adGit(t, repo, "commit", "-q", "-m", "a module that closes a reader")
	adGit(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	adGit(t, repo, "checkout", "-q", "-b", "adopt")
	writeFile(t, dir, ".gitignore", ".go-tops/bin/\n.go-tops/report.json\n.go-tops/cover.out\n.go-tops/lint-style.json\n")

	if code, stdout, stderr := gotopsEnv(t, dir, nil, "init", "--class", "library-core", "--owner", "acme"); code != 0 {
		t.Fatalf("init: exit %d\n%s\n%s", code, stdout, stderr)
	}
	// The adopter's lint drops G-12's own exclusion, so errcheck flags the Close
	// call the law pass does not count.
	cfg := strings.Replace(lawRead(t, dir, ".go-tops/golangci.yml"),
		"      exclude-functions:\n        - (io.ReadCloser).Close\n", "", 1)
	if strings.Contains(cfg, "exclude-functions") {
		t.Fatalf("the lint config still excludes the Close call:\n%s", cfg)
	}
	writeFile(t, dir, ".go-tops/golangci.yml", cfg)

	code, stdout, stderr := gotopsEnv(t, dir, cgo, "baseline", "--init")
	if code != 0 || !strings.Contains(stdout, ".go-tops/baseline.json written") {
		t.Fatalf("baseline --init: exit %d\n%s\n%s", code, stdout, stderr)
	}
	led := lawLedger(t, dir)
	if got := led.Ledger.Findings["errcheck"]["close.go"]; got != 1 {
		t.Fatalf("findings %v, want errcheck close.go 1: the instance the law pass does not count", led.Ledger.Findings)
	}
	if _, counted := led.Ledger.Laws["G-12"]; counted {
		t.Fatalf("laws %v: the law pass excludes (io.ReadCloser).Close, so it is no laws row", led.Ledger.Laws)
	}
	adGit(t, repo, "add", "-A")
	adGit(t, repo, "commit", "-q", "-m", "adopt Go-TOPS")
	code, rep := adGate(t, dir)
	if code != 0 {
		t.Fatalf("the unchanged first gate: exit %d, failed %v", code, failed(t, rep))
	}
	adAssertPasses(t, code, rep, "the first ledger, with the adopter's own finding held")

	// A second Close call raises the findings row: the ratchet refuses it, as it
	// did before M5 G5c.
	adGit(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	adGit(t, repo, "checkout", "-q", "-b", "raise")
	writeFile(t, dir, "close.go", stricterModule(2))
	writeFile(t, dir, "close_test.go", stricterTest(2))
	adGit(t, repo, "commit", "-q", "-a", "-m", "a second Close call")
	code, stdout, stderr = gotopsEnv(t, dir, cgo, "gate", "--base", "origin/main")
	if code != 1 {
		t.Fatalf("exit %d\n%s\n%s: a raised findings row must fail the ratchet", code, stdout, stderr)
	}
	if !strings.Contains(stdout+stderr, "findings errcheck close.go: counts 2, over its ledger entry 1") {
		t.Errorf("the ratchet does not name the findings raise:\n%s%s", stdout, stderr)
	}
}

// stricterModule is one production function that closes an io.ReadCloser; n is
// how many such functions the module has.
func stricterModule(n int) string {
	s := "package stricter\n\nimport \"io\"\n\n// Close closes the reader.\nfunc Close(r io.ReadCloser) { r.Close() }\n"
	if n > 1 {
		s += "\n// CloseAgain closes the reader too.\nfunc CloseAgain(r io.ReadCloser) { r.Close() }\n"
	}
	return s
}

// stricterTest exercises the module's functions, so the coverage layer passes.
func stricterTest(n int) string {
	s := `package stricter

import (
	"io"
	"testing"
)

type nopCloser struct{}

func (nopCloser) Read([]byte) (int, error) { return 0, io.EOF }
func (nopCloser) Close() error             { return nil }

func TestClose(t *testing.T) {
	Close(nopCloser{})
}
`
	if n > 1 {
		s += `
func TestCloseAgain(t *testing.T) {
	CloseAgain(nopCloser{})
}
`
	}
	return s
}

// lawRead is a file of the module as text.
func lawRead(t *testing.T, dir, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// lawText says whether the module's file rel contains want.
func lawText(t *testing.T, dir, rel, want string) bool {
	t.Helper()
	return strings.Contains(lawRead(t, dir, rel), want)
}
