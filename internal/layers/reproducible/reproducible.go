// Package reproducible is the Tier 3 release layer of GO_TOPS.md §7: every
// target binary is built twice and the two files must have one SHA-256. It
// feeds G-35.
package reproducible

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Hedronite/go-tops/internal/gate"
)

// ID is the layer's name in the config and the report.
const ID = "reproducible"

// ReleaseDir is where the verified binaries are kept for the next release layer.
const ReleaseDir = ".go-tops/release"

func init() { gate.Register(Layer{}) }

// Layer is the reproducible-build layer.
type Layer struct{}

// ID implements gate.Layer.
func (Layer) ID() string { return ID }

// Tier implements gate.Layer: release builds are Tier 3.
func (Layer) Tier() int { return 3 }

// Needs implements gate.Layer.
func (Layer) Needs() []string { return nil }

var clockFlag = regexp.MustCompile(`(?i)-ldflags(=| ).*(date|time|now)`)

// Run implements gate.Layer.
func (Layer) Run(ctx context.Context, env *gate.Env) gate.Result {
	if env.Config.Reproducible.Packages == nil {
		return gate.NoInput("layers.reproducible.packages names no package (§7)")
	}
	if flag := clockFlag.FindString(os.Getenv("GOFLAGS")); flag != "" {
		return gate.Failf("GOFLAGS carries a clock ldflag (%s): a release build must not embed time", strings.TrimSpace(flag))
	}
	pkgs, stop := mainPackages(ctx, env, env.Config.Reproducible.Packages)
	if stop != nil {
		return *stop
	}
	if len(pkgs) == 0 {
		return gate.NoInput("layers.reproducible.packages matched no main package (§7)")
	}
	release := filepath.Join(env.Dir, filepath.FromSlash(ReleaseDir))
	if err := os.RemoveAll(release); err != nil {
		return gate.Failf("clear %s: %v", ReleaseDir, err)
	}
	if err := os.MkdirAll(release, 0o755); err != nil {
		return gate.Failf("create %s: %v", ReleaseDir, err)
	}
	return buildAll(ctx, env, pkgs, release)
}

func buildAll(ctx context.Context, env *gate.Env, pkgs []pkgInfo, release string) gate.Result {
	rows := make([]any, 0, len(pkgs))
	var problems []string
	for _, pkg := range pkgs {
		row, problem, stop := buildTwice(ctx, env, pkg, release)
		if stop != nil {
			return *stop
		}
		rows = append(rows, row)
		if problem != "" {
			problems = append(problems, problem)
		}
	}
	res := gate.Result{Outcome: gate.Pass, Details: map[string]any{"packages": rows}}
	if len(problems) > 0 {
		res.Outcome, res.Reason = gate.Fail, strings.Join(problems, "; ")
	}
	return res
}

type pkgInfo struct{ path, name string }

func mainPackages(ctx context.Context, env *gate.Env, patterns []string) ([]pkgInfo, *gate.Result) {
	argv := append([]string{"go", "list", "-f", "{{.ImportPath}}\t{{.Name}}"}, patterns...)
	out, stop := env.Step(ctx, []string{"CGO_ENABLED=0"}, argv...)
	if stop != nil {
		return nil, stop
	}
	if out.ExitCode != 0 {
		r := gate.Failf("go list exited %d: %s", out.ExitCode, strings.TrimSpace(string(out.Stderr)))
		return nil, &r
	}
	var pkgs []pkgInfo
	seen := map[string]bool{}
	for _, line := range strings.Split(string(out.Stdout), "\n") {
		f := strings.SplitN(strings.TrimSpace(line), "\t", 2)
		if len(f) != 2 || f[1] != "main" || seen[f[0]] {
			continue
		}
		seen[f[0]] = true
		pkgs = append(pkgs, pkgInfo{path: f[0], name: filepath.Base(f[0])})
	}
	return pkgs, nil
}

func buildTwice(ctx context.Context, env *gate.Env, pkg pkgInfo, release string) (map[string]any, string, *gate.Result) {
	var sums []string
	var data [2][]byte
	for i := 0; i < 2; i++ {
		dir, err := os.MkdirTemp("", "gotops-repro-*")
		if err != nil {
			r := gate.Failf("temp dir: %v", err)
			return nil, "", &r
		}
		bin := filepath.Join(dir, pkg.name)
		out, stop := env.Step(ctx, []string{"CGO_ENABLED=0"},
			"go", "build", "-trimpath", "-buildvcs=false", "-o", bin, pkg.path)
		if stop != nil {
			//nolint:errcheck // best-effort cleanup of the temp build dir
			os.RemoveAll(dir)
			return nil, "", stop
		}
		if out.ExitCode != 0 {
			//nolint:errcheck // best-effort cleanup of the temp build dir
			os.RemoveAll(dir)
			r := gate.Failf("build %s exited %d: %s", pkg.path, out.ExitCode, strings.TrimSpace(string(out.Stderr)))
			return nil, "", &r
		}
		built, err := os.ReadFile(bin)
		//nolint:errcheck // best-effort cleanup of the temp build dir
		os.RemoveAll(dir)
		if err != nil {
			r := gate.Failf("read build %s: %v", pkg.path, err)
			return nil, "", &r
		}
		data[i] = built
		sum := sha256.Sum256(built)
		sums = append(sums, hex.EncodeToString(sum[:]))
	}
	row := map[string]any{"package": pkg.path, "binary": filepath.ToSlash(filepath.Join(ReleaseDir, pkg.name)), "sha256": sums[0], "sha256_second": sums[1]}
	if sums[0] != sums[1] {
		return row, fmt.Sprintf("%s is not reproducible (%s != %s)", pkg.path, sums[0], sums[1]), nil
	}
	if err := os.WriteFile(filepath.Join(release, pkg.name), data[0], 0o755); err != nil {
		r := gate.Failf("write release binary %s: %v", pkg.name, err)
		return nil, "", &r
	}
	return row, "", nil
}
