package reproducible

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/gate"
)

type fakeExec struct {
	builds int
	body   func(n int) string
}

func (f *fakeExec) Run(_ context.Context, c gate.Cmd) (gate.Output, error) {
	switch {
	case len(c.Argv) > 1 && c.Argv[1] == "list":
		return gate.Output{Stdout: []byte("example.com/x/cmd/x\tmain\n")}, nil
	case len(c.Argv) > 1 && c.Argv[1] == "build":
		f.builds++
		var out string
		for i, a := range c.Argv {
			if a == "-o" && i+1 < len(c.Argv) {
				out = c.Argv[i+1]
			}
		}
		if err := os.WriteFile(out, []byte(f.body(f.builds)), 0o755); err != nil {
			return gate.Output{}, err
		}
		return gate.Output{}, nil
	}
	return gate.Output{}, nil
}

func TestReproduciblePassAndFail(t *testing.T) {
	dir := t.TempDir()
	env := &gate.Env{Dir: dir, Config: gate.Config{Reproducible: gate.ReproducibleConfig{Packages: []string{"./cmd/x"}}}, Exec: &fakeExec{body: func(n int) string { return string(rune('a' + n)) }}}
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Fail {
		t.Fatalf("different builds = %+v, want fail", got)
	}
	matches, err := filepath.Glob(filepath.Join(dir, ".go-tops", "release", "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("a failed build left artifacts: %v", matches)
	}
	env.Exec = &fakeExec{body: func(int) string { return "same" }}
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Pass {
		t.Fatalf("identical builds = %+v, want pass", got)
	}
}

func TestReproducibleRejectsClockLDFlags(t *testing.T) {
	t.Setenv("GOFLAGS", "-ldflags=-X main.BuildTime=now")
	got := (Layer{}).Run(context.Background(), &gate.Env{Dir: t.TempDir(), Config: gate.Config{Reproducible: gate.ReproducibleConfig{Packages: []string{"./cmd/x"}}}})
	if got.Outcome != gate.Fail || !strings.Contains(got.Reason, "clock") {
		t.Fatalf("clock ldflags = %+v", got)
	}
}

func TestMainPackagesFiltersAndBuildWriteFailure(t *testing.T) {
	env := &gate.Env{Dir: t.TempDir(), Exec: &fakeExec{body: func(int) string { return "x" }}}
	env.Exec = listExec{out: "example.com/a\tmain\nexample.com/b\tlib\nexample.com/a\tmain\nbroken\n"}
	pkgs, stop := mainPackages(context.Background(), env, []string{"./..."})
	if stop != nil || len(pkgs) != 1 || pkgs[0].path != "example.com/a" {
		t.Fatalf("packages = %+v stop=%+v", pkgs, stop)
	}
	release := filepath.Join(t.TempDir(), "readonly")
	if err := os.Mkdir(release, 0o500); err != nil {
		t.Fatal(err)
	}
	_, problem, stop := buildTwice(context.Background(), env, pkgInfo{path: "example.com/a", name: "a"}, release)
	if stop == nil || problem != "" {
		t.Fatalf("write to a read-only release dir = %+v %q", stop, problem)
	}
}

type listExec struct{ out string }

func (l listExec) Run(_ context.Context, c gate.Cmd) (gate.Output, error) {
	if len(c.Argv) > 1 && c.Argv[1] == "list" {
		return gate.Output{Stdout: []byte(l.out)}, nil
	}
	return gate.Output{}, nil
}
