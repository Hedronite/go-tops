// Package g39 implements G-39: no unescaped template conversions or
// text/template usage in production code.
//
// The analyzer refuses non-constant conversions to the safe-typed
// html/template types (HTML, HTMLAttr, CSS, JS, JSStr, URL, Srcset) and any
// import of text/template in non-test files unless accompanied by a
// //tops:ack G-39 comment with a rationale of at least three words.
package g39

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/acks"
)

const (
	diagConversion   = "non-constant conversion to template.%s bypasses html/template escaping; add //tops:ack G-39 <reason> (G-39)"
	diagTextTemplate = "text/template is unescaped; use html/template or add //tops:ack G-39 <reason> (G-39)"
	htmlTemplatePkg  = "html/template"
	textTemplatePath = "text/template"
)

var safeTypes = map[string]bool{
	"HTML":     true,
	"HTMLAttr": true,
	"CSS":      true,
	"JS":       true,
	"JSStr":    true,
	"URL":      true,
	"Srcset":   true,
}

// Analyzer reports unsafe template conversions and text/template usage in
// non-test code.
var Analyzer = &analysis.Analyzer{
	Name: "g39",
	Doc:  "flags non-constant safe-typed template conversions and text/template imports (G-39)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range pass.Files {
		if isTestFile(pass, f) {
			continue
		}
		inspectFile(pass, f)
	}
	return nil, nil
}

func inspectFile(pass *analysis.Pass, f *ast.File) {
	inspectImports(pass, f)
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if ok {
			checkCall(pass, f, call)
		}
		return true
	})
}

func inspectImports(pass *analysis.Pass, f *ast.File) {
	for _, imp := range f.Imports {
		if importPath(imp) != textTemplatePath {
			continue
		}
		if hasAck(pass, f, imp.Pos()) {
			continue
		}
		pass.Reportf(imp.Pos(), "%s", diagTextTemplate)
	}
}

func importPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "\"`")
}

func checkCall(pass *analysis.Pass, f *ast.File, call *ast.CallExpr) {
	name, ok := safeConversionType(pass, call)
	if !ok {
		return
	}
	if isConstant(pass, call.Args[0]) {
		return
	}
	if hasAck(pass, f, call.Pos()) {
		return
	}
	pass.Reportf(call.Pos(), diagConversion, name)
}

func safeConversionType(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
	if len(call.Args) != 1 {
		return "", false
	}
	if pass.TypesInfo != nil {
		if tv, ok := pass.TypesInfo.Types[call.Fun]; ok {
			if !tv.IsType() {
				return "", false
			}
			return templateSafeName(tv.Type)
		}
	}
	return syntacticSafeType(call.Fun)
}

func templateSafeName(t types.Type) (string, bool) {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return "", false
	}
	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return "", false
	}
	if obj.Pkg().Path() != htmlTemplatePkg {
		return "", false
	}
	name := obj.Name()
	if !safeTypes[name] {
		return "", false
	}
	return name, true
}

func syntacticSafeType(expr ast.Expr) (string, bool) {
	sel, ok := unparen(expr).(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok || id.Name != "template" {
		return "", false
	}
	name := sel.Sel.Name
	if !safeTypes[name] {
		return "", false
	}
	return name, true
}

func isConstant(pass *analysis.Pass, expr ast.Expr) bool {
	if pass.TypesInfo != nil {
		if tv, ok := pass.TypesInfo.Types[expr]; ok {
			return tv.Value != nil
		}
	}
	return syntacticConstant(expr)
}

func syntacticConstant(expr ast.Expr) bool {
	expr = unparen(expr)
	switch x := expr.(type) {
	case *ast.BasicLit:
		return true
	case *ast.BinaryExpr:
		return syntacticConstant(x.X) && syntacticConstant(x.Y)
	case *ast.UnaryExpr:
		return syntacticConstant(x.X)
	case *ast.Ident:
		return x.Name == "true" || x.Name == "false" || x.Name == "iota"
	}
	return false
}

func unparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

func isTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(f.Pos()).Filename, "_test.go")
}

func hasAck(pass *analysis.Pass, f *ast.File, pos token.Pos) bool {
	line := pass.Fset.Position(pos).Line
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			cline := pass.Fset.Position(c.Slash).Line
			if cline != line && cline != line-1 {
				continue
			}
			if isG39Ack(c.Text) {
				return true
			}
		}
	}
	return false
}

func isG39Ack(text string) bool {
	law, _, ok := acks.Comment(text)
	return ok && law == "G-39"
}
