package apicompat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/gate"
)

type printBuf struct{ bytes.Buffer }

func (b *printBuf) Printf(format string, a ...any) { fmt.Fprintf(&b.Buffer, format, a...) }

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

func TestOnlyAPICCompatFlagExitsZeroWithClassSkip(t *testing.T) {
	for _, class := range []string{"binary-cli", "binary-service"} {
		dir := t.TempDir()
		cfg := gate.Config{Module: "example.com/m", Class: class, Enforce: "hard"}
		d := gate.CommandDeps{
			Dir: dir, Layers: []gate.Layer{Layer{}}, Exec: fakeExec{out: "deadbeef\n"}, Tools: tools{}, ToolVersion: "0.0.0-test",
			LoadConfig: func(context.Context, string) (gate.Config, error) { return cfg, nil },
		}
		var out, stderr printBuf
		code := gate.Main(context.Background(), []string{"--max-tier", "3", "--only", "api-compat"}, d, &out, &stderr)
		if code != 0 {
			t.Fatalf("%s: exit %d, stderr %q", class, code, stderr.String())
		}
		b, err := os.ReadFile(filepath.Join(dir, ".go-tops", "report.json"))
		if err != nil {
			t.Fatalf("%s: no report: %v", class, err)
		}
		var rep struct {
			Layers []struct {
				ID      string `json:"id"`
				Outcome string `json:"outcome"`
				Reason  string `json:"reason"`
			} `json:"layers"`
			LayerCounts struct {
				EnabledInRange int `json:"enabled_in_range"`
				Ran            int `json:"ran"`
			} `json:"layer_counts"`
		}
		if err := json.Unmarshal(b, &rep); err != nil {
			t.Fatalf("%s: decode report: %v", class, err)
		}
		if len(rep.Layers) != 1 || rep.Layers[0].ID != "api-compat" || rep.Layers[0].Outcome != "skip" ||
			!strings.Contains(rep.Layers[0].Reason, "class "+class+" has no public library API") {
			t.Errorf("%s: layers %+v, want one api-compat in-range skip with class reason", class, rep.Layers)
		}
		if rep.LayerCounts.EnabledInRange != 0 || rep.LayerCounts.Ran != 0 {
			t.Errorf("%s: counts %+v, want 0/0 for the skip", class, rep.LayerCounts)
		}
	}
}
