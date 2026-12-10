// Package synctest implements G-08: no time.Sleep in *_test.go files.
package synctest

import (
	"go/ast"
	"go/token"
	"go/version"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// The advice depends on the module's go line: synctest.Sleep arrived in 1.27.
const (
	diag    = "time.Sleep in tests; run the test in synctest.Test and wait with synctest.Wait, or wait on a channel (G-08)"
	diag127 = "time.Sleep in tests; run the test in synctest.Test and wait with synctest.Wait or synctest.Sleep (G-08)"
	sleepIn = "go1.27"
)

// Analyzer flags time.Sleep in test files.
var Analyzer = &analysis.Analyzer{
	Name: "synctest",
	Doc:  "flags time.Sleep in Go tests (G-08)",
	Run:  run,
}

// advice is the finding's text for a module of this go version.
func advice(goVersion string) string {
	if lang := version.Lang(goVersion); lang != "" && version.Compare(lang, sleepIn) >= 0 {
		return diag127
	}
	return diag
}

// goVersion is the pass package's go version, empty when unknown.
func goVersion(pass *analysis.Pass) string {
	if pass.Pkg == nil {
		return ""
	}
	return pass.Pkg.GoVersion()
}

func run(pass *analysis.Pass) (any, error) {
	message := advice(goVersion(pass))
	for _, f := range pass.Files {
		if !strings.HasSuffix(pass.Fset.File(f.Pos()).Name(), "_test.go") {
			continue
		}
		bubbles := synctestBubbles(f)
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Sleep" {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || id.Name != "time" {
				return true
			}
			if insideBubble(call.Pos(), bubbles) {
				return true
			}
			pass.Reportf(call.Pos(), "%s", message)
			return true
		})
	}
	return nil, nil
}

// synctestBubbles are the function literals passed to testing/synctest.Test;
// time.Sleep inside one waits on the bubble's fake clock and is legal.
func synctestBubbles(f *ast.File) [][2]token.Pos {
	name := synctestImportName(f)
	switch name {
	case "", "_", ".":
		return nil
	}
	return collectBubbleRanges(f, name)
}

func synctestImportName(f *ast.File) string {
	for _, spec := range f.Imports {
		if strings.Trim(spec.Path.Value, "`\"") != "testing/synctest" {
			continue
		}
		if spec.Name != nil {
			return spec.Name.Name
		}
		return "synctest"
	}
	return ""
}

func collectBubbleRanges(f *ast.File, name string) [][2]token.Pos {
	var out [][2]token.Pos
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Test" {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != name {
			return true
		}
		for _, arg := range call.Args {
			if lit, ok := arg.(*ast.FuncLit); ok {
				out = append(out, [2]token.Pos{lit.Pos(), lit.End()})
			}
		}
		return true
	})
	return out
}

func insideBubble(pos token.Pos, bubbles [][2]token.Pos) bool {
	for _, b := range bubbles {
		if pos >= b[0] && pos <= b[1] {
			return true
		}
	}
	return false
}

// IsTestFile reports whether the file set position is in a test file.
func IsTestFile(fset *token.FileSet, pos token.Pos) bool {
	return strings.HasSuffix(fset.File(pos).Name(), "_test.go")
}
