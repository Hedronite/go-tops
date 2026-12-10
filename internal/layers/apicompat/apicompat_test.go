package apicompat

import (
	"context"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/gate"
)

type fakeExec struct{ out string }

func (f fakeExec) Run(context.Context, gate.Cmd) (gate.Output, error) {
	return gate.Output{Stdout: []byte(f.out)}, nil
}

type tools struct{}

func (tools) Resolve(context.Context, string) ([]string, error) { return []string{"gorelease"}, nil }

func TestBaseNonePassesAndBreakingFails(t *testing.T) {
	env := &gate.Env{Dir: t.TempDir(), Config: gate.Config{Class: "library-core"}, Exec: fakeExec{out: "Inferred base version: none\nSuggested version: v0.1.0"}, Tools: tools{}}
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Pass || !strings.Contains(got.Reason, "no previous release") {
		t.Fatalf("base none = %+v", got)
	}
	env.Exec = fakeExec{out: "Incompatible changes:\n- Drop: removed"}
	got := (Layer{}).Run(context.Background(), env)
	if got.Outcome != gate.Fail || !strings.Contains(got.Reason, "incompatible") {
		t.Fatalf("breaking = %+v", got)
	}
	if reason := (Layer{}).SkipHere(&gate.Env{Config: gate.Config{Class: "binary-cli"}}); reason == "" {
		t.Fatal("binary class was not skipped")
	}
}

func TestPassFailureAndFirstLine(t *testing.T) {
	env := &gate.Env{Dir: t.TempDir(), Config: gate.Config{Class: "library-core"}, Exec: fakeExec{out: "Suggested version: v1.2.0"}, Tools: tools{}}
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Pass {
		t.Fatalf("clean = %+v", got)
	}
	env.Exec = exitExec{code: 1, out: "boom"}
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Fail || !strings.Contains(got.Reason, "boom") {
		t.Fatalf("failure = %+v", got)
	}
	if got := firstLine("  text  \nmore"); got != "text" {
		t.Fatalf("firstLine = %q", got)
	}
	if got := firstLine(""); got != "" {
		t.Fatalf("empty firstLine = %q", got)
	}
}

type exitExec struct {
	code int
	out  string
}

func (e exitExec) Run(context.Context, gate.Cmd) (gate.Output, error) {
	return gate.Output{ExitCode: e.code, Stdout: []byte(e.out)}, nil
}

func TestNoBaseVersionSkips(t *testing.T) {
	env := &gate.Env{Dir: t.TempDir(), Config: gate.Config{Class: "library-core"}, Exec: exitExec{code: 1, out: "gorelease: could not find base version. Consider setting -version=v0.1.0"}, Tools: tools{}}
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Pass || !strings.Contains(got.Reason, "no previous release") {
		t.Fatalf("first release = %+v", got)
	}
}
