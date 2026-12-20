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

	"github.com/Hedronite/go-tops/internal/analyzers/g13"
	"github.com/Hedronite/go-tops/internal/analyzers/g15"
	"github.com/Hedronite/go-tops/internal/analyzers/load"
)

// TestKitHasNoUnackedG13OrG15Findings runs both staged analyzers across the
// whole kit module (./...) and fails on any diagnostic not acked at its site.
func TestKitHasNoUnackedG13OrG15Findings(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	pkgs, err := load.Packages(&packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		Dir:  root,
		Fset: fset,
	}, "./...")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("kit packages have load errors")
	}
	sizes := types.SizesFor("gc", runtime.GOARCH)
	for _, a := range []*analysis.Analyzer{g13.Analyzer, g15.Analyzer} {
		for _, pkg := range pkgs {
			if pkg.IllTyped || len(pkg.Syntax) == 0 || pkg.Types == nil {
				continue
			}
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
			for _, d := range diags {
				t.Errorf("%s: %s", a.Name, d)
			}
		}
	}
}
