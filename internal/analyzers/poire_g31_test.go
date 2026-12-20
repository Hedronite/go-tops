//go:build go1.27

package analyzers_test

import (
	"fmt"
	"go/token"
	"go/types"
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"

	"github.com/Hedronite/go-tops/internal/analyzers/g31"
	"github.com/Hedronite/go-tops/internal/analyzers/load"
)

// TestPoireGoHasNoG31Findings verifies poire/go carries zero G-31 findings,
// including its synctest test files.
func TestPoireGoHasNoG31Findings(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "poire", "go"))
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	pkgs, err := load.Packages(&packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		Dir:   root,
		Fset:  fset,
		Tests: true,
	}, "./...")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("poire/go packages have load errors")
	}
	sizes := types.SizesFor("gc", runtime.GOARCH)
	for _, pkg := range pkgs {
		if pkg.IllTyped || len(pkg.Syntax) == 0 || pkg.Types == nil {
			continue
		}
		var diags []string
		pass := &analysis.Pass{
			Analyzer:   g31.Analyzer,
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
		if _, err := g31.Analyzer.Run(pass); err != nil {
			t.Fatalf("g31 on %s: %v", pkg.PkgPath, err)
		}
		for _, d := range diags {
			t.Errorf("g31 poire: %s", d)
		}
	}
}
