// Package driver runs the Go-TOPS law analyzers in-process (D10a).
package driver

import (
	"context"
	"fmt"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"

	"github.com/Hedronite/go-tops/internal/analyzers"
	"github.com/Hedronite/go-tops/internal/analyzers/ctxroot"
	"github.com/Hedronite/go-tops/internal/analyzers/g42"
	"github.com/Hedronite/go-tops/internal/analyzers/load"
	"github.com/Hedronite/go-tops/internal/gobuild"
)

// Result holds per-law diagnostic counts from one analyzer run.
type Result struct {
	ByLaw     map[string]int
	ByLawFile map[string]map[string]int
}

// Run loads ./... under dir and runs every custom analyzer under the host's
// own build.
func Run(ctx context.Context, dir string) (Result, error) {
	return RunBuild(ctx, dir, nil)
}

// RunBuild is Run under the run's gobuild.Build, so the G-42 reader selects
// test files with the same GOOS, GOARCH, tags and cgo as the run (§6.2, §7).
func RunBuild(_ context.Context, dir string, build *gobuild.Build) (Result, error) {
	ctxroot.ModuleDir = dir
	defer analyzers.ResetConfig()

	fset := token.NewFileSet()
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		Dir:   dir,
		Fset:  fset,
		Tests: true,
	}
	arch := runArch(build)
	if build != nil {
		cfg.Env = append(os.Environ(), build.LoadEnv()...)
		c := build.DefaultContext()
		g42.SetBuildContext(c)
	}
	pkgs, err := load.Packages(cfg, "./...")
	if err != nil {
		return Result{}, err
	}

	out := map[string]int{}
	byFile := map[string]map[string]int{}
	// Tests: true loads a package twice, once with its test files and once without,
	// so a diagnostic in a non-test file arrives from both. A finding is a
	// position, not a load, and the ledger counts it once: seen drops the second
	// copy.
	seen := map[string]bool{}
	sizes := types.SizesFor("gc", arch)
	for _, a := range analyzers.All() {
		law := analyzers.LawID[a.Name]
		for _, pkg := range pkgs {
			if skipPackage(pkg) {
				continue
			}
			if shouldSkipPkg(pkg) {
				continue
			}
			var diags []analysis.Diagnostic
			pass := &analysis.Pass{
				Analyzer:   a,
				Fset:       fset,
				Files:      pkg.Syntax,
				Pkg:        pkg.Types,
				TypesInfo:  pkg.TypesInfo,
				TypesSizes: sizes,
				ResultOf:   map[*analysis.Analyzer]any{},
				Report: func(d analysis.Diagnostic) {
					pos := fset.Position(d.Pos)
					file := moduleRel(dir, pos.Filename)
					key := law + "\x00" + file + ":" + strconv.Itoa(pos.Line) + ":" + strconv.Itoa(pos.Column)
					if seen[key] {
						return
					}
					seen[key] = true
					diags = append(diags, d)
					if byFile[law] == nil {
						byFile[law] = map[string]int{}
					}
					byFile[law][file]++
				},
				ImportObjectFact:  func(obj types.Object, fact analysis.Fact) bool { return false },
				AllObjectFacts:    func() []analysis.ObjectFact { return nil },
				ImportPackageFact: func(pkg *types.Package, fact analysis.Fact) bool { return false },
				AllPackageFacts:   func() []analysis.PackageFact { return nil },
			}
			if _, err := a.Run(pass); err != nil {
				return Result{}, fmt.Errorf("%s: %w", a.Name, err)
			}
			out[law] += len(diags)
		}
	}
	return Result{ByLaw: out, ByLawFile: byFile}, nil
}

func runArch(build *gobuild.Build) string {
	if build != nil && build.GOARCH != "" {
		return build.GOARCH
	}
	return "amd64"
}

func moduleRel(dir, name string) string {
	name = filepath.ToSlash(name)
	if name == "" {
		return "(no file)"
	}
	if filepath.IsAbs(name) {
		if rel, err := filepath.Rel(dir, name); err == nil {
			name = filepath.ToSlash(rel)
		}
	}
	return strings.TrimPrefix(name, "./")
}

func skipPackage(pkg *packages.Package) bool {
	return pkg.IllTyped || len(pkg.Syntax) == 0 || pkg.Types == nil
}

func shouldSkipPkg(pkg *packages.Package) bool {
	for _, f := range pkg.CompiledGoFiles {
		if strings.Contains(f, string(filepath.Separator)+"testdata"+string(filepath.Separator)) {
			if strings.Contains(f, string(filepath.Separator)+"internal"+string(filepath.Separator)+"analyzers"+string(filepath.Separator)) {
				return true
			}
		}
	}
	return false
}
