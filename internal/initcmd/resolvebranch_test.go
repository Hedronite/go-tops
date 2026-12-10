package initcmd

import (
	"context"
	"os/exec"
	"testing"
)

func TestResolveDefaultBranch(t *testing.T) {
	git := func(dir string, args ...string) {
		t.Helper()
		if out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	origin := t.TempDir()
	git(origin, "init", "-b", "main")
	git(origin, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk")
	in := &inputs{o: Options{Dir: origin}}
	in.resolveDefaultBranch(context.Background())
	if in.defaultBranch != "trunk" {
		t.Fatalf("origin/HEAD branch = %q, want trunk", in.defaultBranch)
	}

	current := t.TempDir()
	git(current, "init", "-b", "release")
	in = &inputs{o: Options{Dir: current}}
	in.resolveDefaultBranch(context.Background())
	if in.defaultBranch != "release" {
		t.Fatalf("current branch = %q, want release", in.defaultBranch)
	}

	in = &inputs{o: Options{Dir: t.TempDir()}}
	in.resolveDefaultBranch(context.Background())
	if in.defaultBranch != "main" {
		t.Fatalf("fallback = %q, want main", in.defaultBranch)
	}
}
