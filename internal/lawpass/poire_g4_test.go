//go:build go1.27

// poire/go/go.mod requires go 1.27, so this test is gated to newer toolchains.
package lawpass_test

import (
	"context"
	"fmt"
	"go/token"
	"go/types"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"

	"github.com/Hedronite/go-tops/internal/analyzers/g23"
	"github.com/Hedronite/go-tops/internal/analyzers/g24"
	"github.com/Hedronite/go-tops/internal/lawpass"
)

// TestPoireGoPassesLibraryCoreLaws verifies the Go-POIRE exemplars carry zero
// findings for G-21 (revive exported), G-23 and G-24.
func TestPoireGoPassesLibraryCoreLaws(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "poire", "go"))
	if err != nil {
		t.Fatal(err)
	}
	t.Run("G-21 revive exported", func(t *testing.T) {
		gcl, err := exec.LookPath("golangci-lint")
		if err != nil {
			t.Skip("golangci-lint not on PATH")
		}
		dir := copyLawModule(t, root)
		res, err := lawpass.Run(context.Background(), dir, execRunner{bin: gcl}, toolBin{bin: gcl})
		if err != nil {
			t.Fatal(err)
		}
		if got := res.ByLaw["G-21"]; got != 0 {
			t.Fatalf("G-21 findings = %d, want 0: %+v", got, res.Issues)
		}
	})
	t.Run("G-23 and G-24", func(t *testing.T) {
		diags := poireAnalyzerFindings(t, root, g23.Analyzer, g24.Analyzer)
		if len(diags) != 0 {
			t.Fatalf("findings on poire/go:\n%s", strings.Join(diags, "\n"))
		}
	})
}

func poireAnalyzerFindings(t *testing.T, root string, analyzers ...*analysis.Analyzer) []string {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := packages.Load(&packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		Dir:  root,
		Fset: fset,
	}, "./...")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("poire/go packages have load errors")
	}
	sizes := types.SizesFor("gc", runtime.GOARCH)
	var out []string
	for _, a := range analyzers {
		for _, pkg := range pkgs {
			if pkg.IllTyped || len(pkg.Syntax) == 0 || pkg.Types == nil {
				continue
			}
			out = append(out, runOneAnalyzer(t, root, fset, sizes, a, pkg)...)
		}
	}
	return out
}

func runOneAnalyzer(t *testing.T, root string, fset *token.FileSet, sizes types.Sizes, a *analysis.Analyzer, pkg *packages.Package) []string {
	t.Helper()
	var diags []string
	pass := &analysis.Pass{
		Analyzer:   a,
		Fset:       fset,
		Files:      pkg.Syntax,
		Pkg:        pkg.Types,
		TypesInfo:  pkg.TypesInfo,
		TypesSizes: sizes,
		Report: func(d analysis.Diagnostic) {
			pos := fset.Position(d.Pos)
			rel, err := filepath.Rel(root, pos.Filename)
			if err != nil {
				rel = pos.Filename
			}
			diags = append(diags, fmt.Sprintf("%s:%d:%d: %s", filepath.ToSlash(rel), pos.Line, pos.Column, d.Message))
		},
	}
	if _, err := a.Run(pass); err != nil {
		t.Fatalf("%s on %s: %v", a.Name, pkg.PkgPath, err)
	}
	return diags
}
