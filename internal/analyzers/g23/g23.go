// Package g23 implements G-23: init() performs registration only.
//
// The analyzer refuses calls that are not registration calls and go statements
// inside non-method func init() declarations in non-test files. Builtins,
// type conversions and calls whose name contains "register" (Register*,
// MustRegister, registerAll and the like) are registration. An accompanying
// //tops:ack G-23 comment with a rationale of at least three words also
// satisfies the law.
package g23

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/acks"
)

const (
	diagCall = "non-registration call in init(); move it to a constructor or add //tops:ack G-23 <reason> (G-23)"
	diagGo   = "goroutine started in init() is not registration; move it to a constructor or add //tops:ack G-23 <reason> (G-23)"
)

var builtins = map[string]bool{
	"append":  true,
	"cap":     true,
	"clear":   true,
	"complex": true,
	"copy":    true,
	"delete":  true,
	"imag":    true,
	"len":     true,
	"make":    true,
	"max":     true,
	"min":     true,
	"new":     true,
	"real":    true,
}

// Analyzer reports non-registration work inside init() in non-test code.
var Analyzer = &analysis.Analyzer{
	Name: "g23",
	Doc:  "flags non-registration work in init() (G-23)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range pass.Files {
		if isTestFile(pass, f) || ast.IsGenerated(f) {
			continue
		}
		inspectFile(pass, f)
	}
	return nil, nil
}

func inspectFile(pass *analysis.Pass, f *ast.File) {
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if isInit(fd) && fd.Body != nil {
			inspectBody(pass, f, fd.Body)
		}
	}
}

func isInit(fd *ast.FuncDecl) bool {
	return fd.Recv == nil && fd.Name.Name == "init"
}

func inspectBody(pass *analysis.Pass, f *ast.File, body *ast.BlockStmt) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt:
			report(pass, f, x.Pos(), diagGo)
			return false
		case *ast.CallExpr:
			if !allowedCall(pass, x) {
				report(pass, f, x.Pos(), diagCall)
			}
		}
		return true
	})
}

func report(pass *analysis.Pass, f *ast.File, pos token.Pos, msg string) {
	if hasAck(pass, f, pos) {
		return
	}
	pass.Reportf(pos, "%s", msg)
}

func allowedCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	if isBuiltin(pass, call.Fun) || isConversion(pass, call.Fun) {
		return true
	}
	name, ok := callName(call.Fun)
	return ok && isRegistration(name)
}

func isBuiltin(pass *analysis.Pass, fun ast.Expr) bool {
	id, ok := unparen(fun).(*ast.Ident)
	if !ok {
		return false
	}
	if pass.TypesInfo != nil {
		if obj, ok := pass.TypesInfo.Uses[id].(*types.Builtin); ok {
			return builtins[obj.Name()]
		}
		if _, ok := pass.TypesInfo.Uses[id]; ok {
			return false
		}
	}
	return builtins[id.Name]
}

func isConversion(pass *analysis.Pass, fun ast.Expr) bool {
	if pass.TypesInfo == nil {
		return false
	}
	tv, ok := pass.TypesInfo.Types[fun]
	return ok && tv.IsType()
}

func callName(fun ast.Expr) (string, bool) {
	switch x := unparen(fun).(type) {
	case *ast.Ident:
		return x.Name, true
	case *ast.SelectorExpr:
		return x.Sel.Name, true
	case *ast.IndexExpr:
		return callName(x.X)
	case *ast.IndexListExpr:
		return callName(x.X)
	default:
		return "", false
	}
}

func isRegistration(name string) bool {
	return strings.Contains(strings.ToLower(name), "register")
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
			if isG23Ack(c.Text) {
				return true
			}
		}
	}
	return false
}

func isG23Ack(text string) bool {
	law, _, ok := acks.Comment(text)
	return ok && law == "G-23"
}
