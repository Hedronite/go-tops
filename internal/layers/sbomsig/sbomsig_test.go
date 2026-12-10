package sbomsig

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/reproducible"
)

type fakeExec struct{ out string }

func (f fakeExec) Run(context.Context, gate.Cmd) (gate.Output, error) {
	return gate.Output{Stdout: []byte(f.out)}, nil
}

func setup(t *testing.T) (string, *gate.Env) {
	t.Helper()
	dir := t.TempDir()
	rel := filepath.Join(dir, filepath.FromSlash(reproducible.ReleaseDir))
	if err := os.MkdirAll(rel, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rel, "bin"), []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	return rel, &gate.Env{Dir: dir, Config: gate.Config{SBOMSig: gate.SBOMSigConfig{SBOMFormat: "cyclonedx-json", Signature: "required"}}, Exec: fakeExec{out: "\tpath\tx\n\tmod\tx\t(devel)\t\n"}}
}

func TestMissingAndTamperedSignatureFail(t *testing.T) {
	rel, env := setup(t)
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Fail || !strings.Contains(got.Reason, "no .sig") {
		t.Fatalf("missing signature = %+v", got)
	}
	bin := filepath.Join(rel, "bin")
	sum := sha256.Sum256([]byte("binary"))
	if err := os.WriteFile(bin+".sig", []byte(strings.Repeat("0", 64)), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Fail || !strings.Contains(got.Reason, "does not match") {
		t.Fatalf("tampered signature = %+v", got)
	}
	if err := os.WriteFile(bin+".sig", []byte(hex.EncodeToString(sum[:])), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Pass {
		t.Fatalf("valid signature = %+v", got)
	}
}

func TestMissingReleaseIsNoInput(t *testing.T) {
	empty := t.TempDir()
	if err := os.MkdirAll(filepath.Join(empty, filepath.FromSlash(reproducible.ReleaseDir)), 0o755); err != nil {
		t.Fatal(err)
	}
	got := (Layer{}).Run(context.Background(), &gate.Env{Dir: empty, Exec: fakeExec{}})
	if got.Outcome != gate.NotRun {
		t.Fatalf("empty release = %+v", got)
	}
	got = (Layer{}).Run(context.Background(), &gate.Env{Dir: t.TempDir(), Exec: fakeExec{}})
	if got.Outcome != gate.NotRun {
		t.Fatalf("missing release = %+v", got)
	}
}

func TestNoBuildInfoFails(t *testing.T) {
	_, env := setup(t)
	env.Exec = codeExec{out: "no modules", code: 0}
	got := (Layer{}).Run(context.Background(), env)
	if got.Outcome != gate.Fail || !strings.Contains(got.Reason, "no build-info SBOM") {
		t.Fatalf("no build info = %+v", got)
	}
	rows, ok := got.Details["artifacts"].([]any)
	if !ok || len(rows) != 0 {
		t.Fatalf("artifacts for a binary without an SBOM = %+v", rows)
	}
	env.Exec = codeExec{out: "\tpath\tx\n\tmod\tx\t(devel)\t\n", code: 1}
	if got := (Layer{}).Run(context.Background(), env); got.Outcome != gate.Fail {
		t.Fatalf("go version failure = %+v", got)
	}
}

type codeExec struct {
	out  string
	code int
}

func (e codeExec) Run(context.Context, gate.Cmd) (gate.Output, error) {
	return gate.Output{ExitCode: e.code, Stdout: []byte(e.out)}, nil
}
