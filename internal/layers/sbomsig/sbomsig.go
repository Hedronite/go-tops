// Package sbomsig is the Tier 3 release layer of GO_TOPS.md §7: every release
// binary has an SBOM, and a detached signature must match its bytes when
// signatures are required.
package sbomsig

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/reproducible"
)

// ID is the layer's name.
const ID = "sbom-sig"

func init() { gate.Register(Layer{}) }

// Layer is the SBOM and signature layer.
type Layer struct{}

// ID implements gate.Layer.
func (Layer) ID() string { return ID }

// Tier implements gate.Layer.
func (Layer) Tier() int { return 3 }

// Needs implements gate.Layer.
func (Layer) Needs() []string { return []string{reproducible.ID} }

// Run implements gate.Layer.
func (Layer) Run(ctx context.Context, env *gate.Env) gate.Result {
	dir := filepath.Join(env.Dir, filepath.FromSlash(reproducible.ReleaseDir))
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		return gate.NoInput("reproducible produced no binary for an SBOM (§7)")
	}
	rows, problems, stop := checkAll(ctx, env, dir, entries)
	if stop != nil {
		return *stop
	}
	res := gate.Result{Outcome: gate.Pass, Details: map[string]any{"artifacts": rows}}
	if len(problems) > 0 {
		res.Outcome, res.Reason = gate.Fail, strings.Join(problems, "; ")
	}
	return res
}

func checkAll(ctx context.Context, env *gate.Env, dir string, entries []os.DirEntry) ([]any, []string, *gate.Result) {
	required := env.Config.SBOMSig.Signature != "optional"
	var rows []any
	var problems []string
	for _, e := range entries {
		if e.IsDir() || strings.HasSuffix(e.Name(), ".sig") {
			continue
		}
		row, problemsFor, stop := checkArtifact(ctx, env, dir, e.Name(), required)
		if stop != nil {
			return nil, nil, stop
		}
		problems = append(problems, problemsFor...)
		if row != nil {
			rows = append(rows, row)
		}
	}
	return rows, problems, nil
}

func checkArtifact(ctx context.Context, env *gate.Env, dir, name string, required bool) (map[string]any, []string, *gate.Result) {
	bin := filepath.Join(dir, name)
	out, stop := env.Step(ctx, nil, "go", "version", "-m", bin)
	if stop != nil {
		return nil, nil, stop
	}
	text := string(out.Stdout)
	if out.ExitCode != 0 || !strings.Contains(text, "\tmod\t") {
		return nil, []string{fmt.Sprintf("%s has no build-info SBOM", name)}, nil
	}
	row := map[string]any{"binary": filepath.ToSlash(filepath.Join(reproducible.ReleaseDir, name)), "sbom": env.Config.SBOMSig.SBOMFormat}
	sig := bin + ".sig"
	data, err := os.ReadFile(sig)
	switch {
	case err == nil:
		body, rerr := os.ReadFile(bin)
		if rerr != nil {
			return nil, []string{fmt.Sprintf("%s cannot be read for its signature: %v", name, rerr)}, nil
		}
		sum := sha256.Sum256(body)
		want := strings.TrimSpace(string(data))
		if !strings.EqualFold(want, hex.EncodeToString(sum[:])) {
			return nil, []string{fmt.Sprintf("%s.sig does not match the binary", name)}, nil
		}
		row["signature"] = "verified"
	case required:
		return nil, []string{fmt.Sprintf("%s has no .sig and signature is required", name)}, nil
	default:
		row["signature"] = "absent"
	}
	return row, nil, nil
}
