// Package layers_test checks what the class layers of GO_TOPS.md §7 emit
// against schema/gate-report.schema.json: a report that fails its own schema is
// a defect (§3.4, §12.3).
package layers_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	gotops "github.com/Hedronite/go-tops"
	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/allocs"
	"github.com/Hedronite/go-tops/internal/layers/bench"
	"github.com/Hedronite/go-tops/internal/layers/fuzz"
	"github.com/Hedronite/go-tops/internal/layers/stress"
	"github.com/Hedronite/go-tops/internal/report"
)

// tool is go and benchstat: it answers by the shape of the command.
type tool struct {
	dir  string
	exit int // the exit code of every go test run
}

func (f tool) Resolve(context.Context, string) ([]string, error) { return []string{"benchstat"}, nil }

func (f tool) Run(_ context.Context, c gate.Cmd) (gate.Output, error) {
	line := strings.Join(c.Argv, " ")
	out := ""
	switch {
	case strings.HasPrefix(line, "go list"):
		out = "m/p\t" + f.dir + "\n"
	case strings.Contains(line, "-list="):
		out = `{"Action":"output","Package":"m/p","Output":"FuzzA\n"}`
	case strings.Contains(line, "-fuzz="):
		out = "fuzz: elapsed: 1s, execs: 9 (9/sec)\n"
		if f.exit != 0 {
			if err := f.crash(); err != nil {
				return gate.Output{}, err
			}
		}
	case strings.Contains(line, "-race"):
		out = `{"Action":"pass","Package":"m/p","Test":"TestA"}`
		if f.exit != 0 {
			out = `{"Action":"fail","Package":"m/p","Test":"TestA"}`
		}
	case strings.Contains(line, "-benchmem"):
		out = "BenchmarkA-8 1 9 ns/op 0 B/op 0 allocs/op\n"
	case strings.Contains(line, "-bench=."):
		out = "BenchmarkA-8 100 9 ns/op\n"
	case c.Argv[0] == "benchstat":
		out = "pkg: m/p\n,base.txt,,.go-tops/bench.out,,,\n,sec/op,CI,sec/op,CI,vs base,P\n" +
			"A-8,1,1%,1,1%,~,p=1.000 n=10\nB-8,1,1%,2,1%,+100.00%,p=0.000 n=10\n"
		return gate.Output{Stdout: []byte(out)}, nil
	}
	return gate.Output{Stdout: []byte(out), ExitCode: f.exit}, nil
}

func (f tool) crash() error {
	dir := filepath.Join(f.dir, "testdata", "fuzz", "FuzzA")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "c0ffee"), []byte("go test fuzz v1\n"), 0o600)
}

func schema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	c := jsonschema.NewCompiler()
	for _, n := range []string{"core.schema.json", "go-tops.schema.json", "gate-report.schema.json"} {
		b, err := fs.ReadFile(gotops.Files(), "schema/"+n)
		if err != nil {
			t.Fatal(err)
		}
		v, err := jsonschema.UnmarshalJSON(strings.NewReader(string(b)))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.AddResource("mem:///schema/"+n, v); err != nil {
			t.Fatal(err)
		}
	}
	sch, err := c.Compile("mem:///schema/gate-report.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	return sch
}

func validate(t *testing.T, sch *jsonschema.Schema, l report.Layer) error {
	t.Helper()
	doc, err := report.Marshal(report.Report{
		Protocol: report.Protocol, ToolVersion: "x", Module: "m", Class: "binary-cli", Enforce: "hard",
		Git: report.Git{Head: "a", Base: "b"}, MaxTier: 2, StartedAt: "2026-12-04T00:00:00Z",
		Layers:  []report.Layer{l},
		Summary: report.Summary{Outcome: "fail", ExitCode: 1, Enforced: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	inst, err := jsonschema.UnmarshalJSON(strings.NewReader(string(doc)))
	if err != nil {
		t.Fatal(err)
	}
	return sch.Validate(inst)
}

func configured() gate.Config {
	limit := 5.0
	return gate.Config{
		Fuzz:   gate.FuzzConfig{Targets: []string{"./p:FuzzA"}},
		Allocs: []gate.AllocBudget{{Benchmark: "./p:BenchmarkA", AllocsPerOp: 1}, {Benchmark: "./p:BenchmarkNone", AllocsPerOp: 1}},
		Bench:  gate.BenchConfig{Host: "bench-1", Baseline: "base.txt", RegressionPct: &limit},
	}
}

func TestEveryOutcomeOfTheClassLayersValidates(t *testing.T) {
	sch := schema(t)
	layers := []gate.Layer{allocs.Layer{}, fuzz.Layer{}, stress.Layer{}, bench.Layer{}}
	for _, l := range layers {
		for name, c := range map[string]struct {
			cfg  gate.Config
			exit int
		}{
			"configured":     {configured(), 0},
			"failing":        {configured(), 1},
			"nothing to run": {gate.Config{}, 0},
		} {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "base.txt"), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
			f := tool{dir: dir, exit: c.exit}
			res := l.Run(context.Background(), &gate.Env{Dir: dir, Config: c.cfg, Exec: f, Tools: f})
			entry := report.Layer{ID: l.ID(), Tier: l.Tier(), Outcome: string(res.Outcome), Reason: res.Reason, Details: res.Details}
			if err := validate(t, sch, entry); err != nil {
				t.Errorf("%s, %s (%s %q): %v", l.ID(), name, res.Outcome, res.Reason, err)
			}
		}
	}
}

// The schema refuses what the layers must not emit, so the test above is not
// vacuous.
func TestTheSchemaRefusesBadClassLayerEntries(t *testing.T) {
	sch := schema(t)
	broken := map[string]any{"error": "nothing measured"}
	for _, id := range []string{"allocs", "fuzz", "stress", "bench"} {
		tier := 2
		if id == "allocs" {
			tier = 1
		}
		for name, l := range map[string]report.Layer{
			"ran with no details":  {ID: id, Tier: tier, Outcome: "pass"},
			"an unknown key":       {ID: id, Tier: tier, Outcome: "pass", Details: map[string]any{"made_up": 1}},
			"an error that passed": {ID: id, Tier: tier, Outcome: "pass", Details: broken},
		} {
			if err := validate(t, sch, l); err == nil {
				t.Errorf("%s, %s: the schema accepted it", id, name)
			}
		}
		if err := validate(t, sch, report.Layer{ID: id, Tier: tier, Outcome: "fail", Details: broken}); err != nil {
			t.Errorf("%s: a failure with only an error: %v", id, err)
		}
	}
}
