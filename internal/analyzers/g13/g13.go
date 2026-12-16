// Package g13 implements G-13: panic and Must* calls outside init and tests
// require a //tops:ack G-13 comment naming the programmer invariant.
package g13

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/acks"
)

const (
	diagPanic = "panic outside init requires a //tops:ack G-13 comment with a rationale (G-13)"
	diagMust  = "Must* call outside init requires a //tops:ack G-13 comment with a rationale (G-13)"
)

// Analyzer reports panic and Must* calls in non-test function bodies unless
// the call is accompanied by a valid //tops:ack G-13 comment.
var Analyzer = &analysis.Analyzer{
	Name: "g13",
	Doc:  "flags panic and Must* calls outside init unless acked (G-13)",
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
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || isInit(fd) {
			continue
		}
		inspectBody(pass, f, fd.Body)
	}
}

func inspectBody(pass *analysis.Pass, f *ast.File, body *ast.BlockStmt) {
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		reportCall(pass, f, call)
		return true
	})
}

func reportCall(pass *analysis.Pass, f *ast.File, call *ast.CallExpr) {
	diag := callDiag(pass, call)
	if diag == "" || hasAck(pass, f, call.Pos()) {
		return
	}
	pass.Reportf(call.Pos(), "%s", diag)
}

func callDiag(pass *analysis.Pass, call *ast.CallExpr) string {
	if isPanicCall(pass, call) {
		return diagPanic
	}
	if isMustCall(call) {
		return diagMust
	}
	return ""
}

func isPanicCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	id, ok := call.Fun.(*ast.Ident)
	if !ok || id.Name != "panic" {
		return false
	}
	if pass.TypesInfo == nil {
		return true
	}
	obj, ok := pass.TypesInfo.Uses[id].(*types.Builtin)
	return ok && obj.Name() == "panic"
}

func isMustCall(call *ast.CallExpr) bool {
	name, ok := funName(call.Fun)
	return ok && strings.HasPrefix(name, "Must")
}

func funName(expr ast.Expr) (string, bool) {
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name, true
	case *ast.SelectorExpr:
		return x.Sel.Name, true
	case *ast.ParenExpr:
		return funName(x.X)
	case *ast.IndexExpr:
		return funName(x.X)
	case *ast.IndexListExpr:
		return funName(x.X)
	default:
		return "", false
	}
}

func isInit(fd *ast.FuncDecl) bool {
	return fd.Recv == nil && fd.Name.Name == "init"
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
			if isG13Ack(c.Text) {
				return true
			}
		}
	}
	return false
}

func isG13Ack(text string) bool {
	law, _, ok := acks.Comment(text)
	return ok && law == "G-13"
}
