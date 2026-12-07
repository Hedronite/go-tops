package initcmd

import (
	"os/exec"
	"strings"
	"testing"
)

func TestInitUsesTheRepositoryDefaultBranch(t *testing.T) {
	dir := newModule(t, "github.com/acme/demo", "1.26")
	if out, err := exec.CommandContext(t.Context(), "git", "-C", dir, "init", "-b", "trunk").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	if code, _, errs := run(opts(dir, "binary-cli")); code != ExitOK {
		t.Fatal(errs)
	}
	wf := read(t, dir, ".github/workflows/go-tops.yml")
	if !strings.Contains(wf, "branches: [trunk]") {
		t.Errorf("workflow does not trigger on trunk:\n%s", wf)
	}
	deep := read(t, dir, ".github/workflows/go-tops-deep.yml")
	if !strings.Contains(deep, "github.event.repository.default_branch") {
		t.Errorf("deep workflow does not compare the repository default branch:\n%s", deep)
	}
}
