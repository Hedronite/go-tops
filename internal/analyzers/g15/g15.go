// Package g15 implements G-15: context.Context is the first parameter after
// the receiver and is never stored in a struct field.
package g15

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	diagParam = "context.Context must be the first parameter after the receiver (G-15)"
	diagField = "context.Context must not be stored in a struct field (G-15)"
)

// Analyzer reports misplaced context.Context parameters and struct fields in
// non-test code.
var Analyzer = &analysis.Analyzer{
	Name: "g15",
	Doc:  "flags context.Context parameters that are not first and context.Context struct fields (G-15)",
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
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncType:
			checkFuncType(pass, x)
		case *ast.StructType:
			checkStructType(pass, x)
		}
		return true
	})
}

func checkFuncType(pass *analysis.Pass, ft *ast.FuncType) {
	if ft.Params == nil {
		return
	}
	index := 0
	for _, field := range ft.Params.List {
		if isContextType(pass, field.Type) {
			if index != 0 {
				pass.Reportf(paramPos(field), "%s", diagParam)
			}
			return
		}
		n := len(field.Names)
		if n == 0 {
			n = 1
		}
		index += n
	}
}

func paramPos(field *ast.Field) token.Pos {
	if len(field.Names) > 0 {
		return field.Names[0].Pos()
	}
	return field.Type.Pos()
}

func checkStructType(pass *analysis.Pass, st *ast.StructType) {
	if st.Fields == nil {
		return
	}
	for _, field := range st.Fields.List {
		if isContextType(pass, field.Type) {
			pass.Reportf(field.Type.Pos(), "%s", diagField)
		}
	}
}

func isContextType(pass *analysis.Pass, expr ast.Expr) bool {
	if pass.TypesInfo == nil {
		return syntacticContext(expr)
	}
	t := pass.TypesInfo.TypeOf(expr)
	if t == nil {
		return syntacticContext(expr)
	}
	return namedContext(types.Unalias(t))
}

func namedContext(t types.Type) bool {
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == "context" && obj.Name() == "Context"
}

func syntacticContext(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "context" && sel.Sel.Name == "Context"
}

func isTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(f.Pos()).Filename, "_test.go")
}
