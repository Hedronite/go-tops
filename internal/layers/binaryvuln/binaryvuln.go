// Package binaryvuln is the Tier 3 release layer of GO_TOPS.md §7: the built
// artifact is scanned with govulncheck -mode=binary. The JSON output is a
// stream of objects, and its exit code is 0 even with a reachable vulnerable
// symbol, so the layer parses findings.
package binaryvuln

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/reproducible"
)

// ID is the layer's name.
const ID = "binary-vuln"

const govulncheck = "govulncheck"

func init() { gate.Register(Layer{}) }

// Layer is the binary vulnerability layer.
type Layer struct{}

// ID implements gate.Layer.
func (Layer) ID() string { return ID }

// Tier implements gate.Layer.
func (Layer) Tier() int { return 3 }

// Needs implements gate.Layer: the scan reads the reproducible layer's binaries.
func (Layer) Needs() []string { return []string{reproducible.ID} }

// Preflight resolves the pinned scan tool.
func (Layer) Preflight(ctx context.Context, env *gate.Env) error {
	return gate.PreflightTools(ctx, env, govulncheck)
}

// finding is one reachable vulnerable symbol from the govulncheck stream.
type finding struct {
	OSV          string
	FixedVersion string
	Function     string
}

// Run implements gate.Layer.
func (Layer) Run(ctx context.Context, env *gate.Env) gate.Result {
	dir := filepath.Join(env.Dir, filepath.FromSlash(reproducible.ReleaseDir))
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		return gate.NoInput("reproducible produced no binary to scan (§7)")
	}
	tool, err := env.Tools.Resolve(ctx, govulncheck)
	if err != nil {
		return gate.MissingTool(govulncheck, err)
	}
	scanned, found, stop := scanAll(ctx, env, tool, dir, entries)
	if stop != nil {
		return *stop
	}
	return findingsResult(scanned, found)
}

func scanAll(ctx context.Context, env *gate.Env, tool []string, dir string, entries []os.DirEntry) ([]any, []finding, *gate.Result) {
	var scanned []any
	var found []finding
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		row, fs, stop := scanBinary(ctx, env, tool, dir, e.Name())
		if stop != nil {
			return nil, nil, stop
		}
		scanned = append(scanned, row)
		found = append(found, fs...)
	}
	return scanned, found, nil
}

func scanBinary(ctx context.Context, env *gate.Env, tool []string, dir, name string) (any, []finding, *gate.Result) {
	bin := filepath.Join(dir, name)
	out, stop := env.Step(ctx, nil, append(tool, "-mode=binary", "-format=json", bin)...)
	if stop != nil {
		return nil, nil, stop
	}
	fs, perr := parseStream(out.Stdout)
	if perr != nil {
		r := gate.Failf("govulncheck on %s: %v", name, perr)
		return nil, nil, &r
	}
	row := map[string]any{"binary": filepath.ToSlash(filepath.Join(reproducible.ReleaseDir, name)), "findings": len(fs)}
	return row, fs, nil
}

func findingsResult(scanned []any, found []finding) gate.Result {
	rows := make([]any, 0, len(found))
	var ids []string
	for _, f := range found {
		rows = append(rows, map[string]any{"osv": f.OSV, "fixed_version": f.FixedVersion, "function": f.Function})
		ids = append(ids, f.OSV)
	}
	res := gate.Result{Outcome: gate.Pass, Details: map[string]any{"binaries": scanned, "findings": rows}}
	if len(found) > 0 {
		res.Outcome = gate.Fail
		res.Reason = fmt.Sprintf("reachable vulnerabilities: %s", strings.Join(ids, ", "))
	}
	return res
}

func parseStream(data []byte) ([]finding, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	var out []finding
	for {
		var obj map[string]any
		if err := dec.Decode(&obj); err == io.EOF {
			return out, nil
		} else if err != nil {
			return nil, err
		}
		raw, ok := obj["finding"].(map[string]any)
		if !ok {
			continue
		}
		fn := firstFunction(raw["trace"])
		if fn == "" {
			continue
		}
		osv, fixed := "", ""
		if v, ok := raw["osv"].(string); ok {
			osv = v
		}
		if v, ok := raw["fixed_version"].(string); ok {
			fixed = v
		}
		out = append(out, finding{OSV: osv, FixedVersion: fixed, Function: fn})
	}
}

func firstFunction(v any) string {
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			if fn := firstFunction(e); fn != "" {
				return fn
			}
		}
	case map[string]any:
		if fn, ok := x["function"].(string); ok && fn != "" {
			return fn
		}
		for _, e := range x {
			if fn := firstFunction(e); fn != "" {
				return fn
			}
		}
	}
	return ""
}
