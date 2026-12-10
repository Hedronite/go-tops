package binaryvuln

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/reproducible"
)

type fakeExec struct{ out string }

func (f fakeExec) Run(context.Context, gate.Cmd) (gate.Output, error) {
	return gate.Output{ExitCode: 0, Stdout: []byte(f.out)}, nil
}

type tools struct{}

func (tools) Resolve(context.Context, string) ([]string, error) { return []string{"govulncheck"}, nil }

func TestReachableFindingFailsAndCleanPasses(t *testing.T) {
	dir := t.TempDir()
	rel := filepath.Join(dir, filepath.FromSlash(reproducible.ReleaseDir))
	if err := os.MkdirAll(rel, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rel, "bin"), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	env := &gate.Env{Dir: dir, Exec: fakeExec{}, Tools: tools{}}
	clean := `{"config":{"protocol_version":"v1.0.0"}}` + "\n" + `{"finding":{"osv":"GO-1","trace":[{"module":"m"}]}}` + "\n"
	env.Exec = fakeExec{out: clean}
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Pass {
		t.Fatalf("module-only finding = %+v, want pass", got)
	}
	vuln := clean + `{"finding":{"osv":"GO-2021-0113","fixed_version":"v0.3.7","trace":[{"function":"language.Parse"}]}}` + "\n"
	env.Exec = fakeExec{out: vuln}
	got := (Layer{}).Run(context.Background(), env)
	if got.Outcome != gate.Fail || !strings.Contains(got.Reason, "GO-2021-0113") {
		t.Fatalf("reachable finding = %+v", got)
	}
}

func TestMissingReleaseAndFirstFunction(t *testing.T) {
	empty := t.TempDir()
	if err := os.MkdirAll(filepath.Join(empty, filepath.FromSlash(reproducible.ReleaseDir)), 0o755); err != nil {
		t.Fatal(err)
	}
	got := (Layer{}).Run(context.Background(), &gate.Env{Dir: empty, Exec: fakeExec{}, Tools: tools{}})
	if got.Outcome != gate.NotRun {
		t.Fatalf("empty release = %+v", got)
	}
	got = (Layer{}).Run(context.Background(), &gate.Env{Dir: t.TempDir(), Exec: fakeExec{}, Tools: tools{}})
	if got.Outcome != gate.NotRun {
		t.Fatalf("missing release = %+v", got)
	}
	if fn := firstFunction([]any{map[string]any{"module": "m"}}); fn != "" {
		t.Fatalf("module-only trace = %q", fn)
	}
	if fn := firstFunction(map[string]any{"function": "f"}); fn != "f" {
		t.Fatalf("direct function = %q", fn)
	}
	if fn := firstFunction([]any{map[string]any{"trace": []any{map[string]any{"function": "g"}}}}); fn != "g" {
		t.Fatalf("nested function = %q", fn)
	}
	if fn := firstFunction(map[string]any{"function": "", "trace": map[string]any{"function": "g"}}); fn != "g" {
		t.Fatalf("empty function with nested trace = %q", fn)
	}
	if fn := firstFunction(42); fn != "" {
		t.Fatalf("scalar = %q", fn)
	}
}
