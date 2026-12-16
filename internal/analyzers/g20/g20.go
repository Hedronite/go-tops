// Package g20 implements G-20: reads of untrusted input are bounded.
//
// The analyzer refuses io.ReadAll on unbounded readers and io.Copy or
// io.CopyBuffer into bytes.Buffer or strings.Builder from unbounded readers in
// non-test code. Readers wrapped by io.LimitReader, http.MaxBytesReader,
// bytes.NewReader, strings.NewReader, io.LimitedReader, or counted by
// io.CopyN are bounded; an accompanying //tops:ack G-20 comment with a
// rationale of at least three words also satisfies the law.
package g20

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/acks"
)

const (
	diagReadAll = "unbounded io.ReadAll on untrusted reader; bound with io.LimitReader or http.MaxBytesReader (G-20)"
	diagCopy    = "unbounded io.Copy into buffer; bound with io.CopyN or io.LimitReader (G-20)"
)

type qualified struct {
	pkg  string
	name string
}

var (
	readAllCalls = map[qualified]bool{
		{"io", "ReadAll"}:        true,
		{"io/ioutil", "ReadAll"}: true,
	}
	boundedCalls = map[qualified]bool{
		{"io", "LimitReader"}:          true,
		{"http", "MaxBytesReader"}:     true,
		{"net/http", "MaxBytesReader"}: true,
		{"bytes", "NewReader"}:         true,
		{"strings", "NewReader"}:       true,
	}
)

// Analyzer reports unbounded reads of untrusted input in non-test code.
var Analyzer = &analysis.Analyzer{
	Name: "g20",
	Doc:  "flags unbounded reads of untrusted input (G-20)",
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
	bounded := map[string]bool{}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Body == nil {
				continue
			}
			inspectNode(pass, f, d.Body, cloneBounded(bounded))
		case *ast.GenDecl:
			inspectNode(pass, f, d, bounded)
		}
	}
}

func cloneBounded(base map[string]bool) map[string]bool {
	out := make(map[string]bool, len(base))
	for name, ok := range base {
		out[name] = ok
	}
	return out
}

func inspectNode(pass *analysis.Pass, f *ast.File, node ast.Node, bounded map[string]bool) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			markAssign(pass, x.Lhs, x.Rhs, bounded)
		case *ast.ValueSpec:
			markAssign(pass, identList(x.Names), x.Values, bounded)
		case *ast.CallExpr:
			checkCall(pass, f, x, bounded)
		}
		return true
	})
}

func identList(in []*ast.Ident) []ast.Expr {
	out := make([]ast.Expr, len(in))
	for i, id := range in {
		out[i] = id
	}
	return out
}

func markAssign(pass *analysis.Pass, lhs, rhs []ast.Expr, bounded map[string]bool) {
	if len(rhs) != len(lhs) {
		clearBounded(lhs, bounded)
		return
	}
	for i := range lhs {
		markBounded(pass, lhs[i], rhs[i], bounded)
	}
}

func clearBounded(lhs []ast.Expr, bounded map[string]bool) {
	for _, e := range lhs {
		if id, ok := e.(*ast.Ident); ok {
			delete(bounded, id.Name)
		}
	}
}

func markBounded(pass *analysis.Pass, lhs, rhs ast.Expr, bounded map[string]bool) {
	id, ok := lhs.(*ast.Ident)
	if !ok {
		return
	}
	if isBoundedReader(pass, rhs, bounded) {
		bounded[id.Name] = true
		return
	}
	delete(bounded, id.Name)
}

func checkCall(pass *analysis.Pass, f *ast.File, call *ast.CallExpr, bounded map[string]bool) {
	diag := callDiag(pass, call, bounded)
	if diag == "" {
		return
	}
	if hasAck(pass, f, call.Pos()) {
		return
	}
	pass.Reportf(call.Pos(), "%s", diag)
}

func callDiag(pass *analysis.Pass, call *ast.CallExpr, bounded map[string]bool) string {
	pkg, name, ok := callee(pass, call.Fun)
	if !ok {
		return ""
	}
	if isReadAll(pkg, name) {
		return readAllDiag(pass, call, bounded)
	}
	if isCopyIntoBuffer(pass, call, pkg, name, bounded) {
		return diagCopy
	}
	return ""
}

func readAllDiag(pass *analysis.Pass, call *ast.CallExpr, bounded map[string]bool) string {
	if len(call.Args) != 1 {
		return ""
	}
	if isBoundedReader(pass, call.Args[0], bounded) {
		return ""
	}
	return diagReadAll
}

func isReadAll(pkg, name string) bool {
	return readAllCalls[qualified{pkg, name}]
}

func isCopyIntoBuffer(pass *analysis.Pass, call *ast.CallExpr, pkg, name string, bounded map[string]bool) bool {
	if pkg != "io" {
		return false
	}
	src, ok := copySourceArg(name, len(call.Args))
	if !ok {
		return false
	}
	if !isBufferDest(pass, call.Args[0]) {
		return false
	}
	return !isBoundedReader(pass, call.Args[src], bounded)
}

func copySourceArg(name string, n int) (int, bool) {
	switch name {
	case "Copy":
		if n == 2 {
			return 1, true
		}
	case "CopyBuffer":
		if n == 3 {
			return 1, true
		}
	}
	return 0, false
}

func callee(pass *analysis.Pass, fun ast.Expr) (string, string, bool) {
	fun = unparen(fun)
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		if fn, ok := usedFunc(pass, sel); ok {
			return fn.Pkg().Path(), fn.Name(), true
		}
	}
	return syntacticCallee(fun)
}

func usedFunc(pass *analysis.Pass, sel *ast.SelectorExpr) (*types.Func, bool) {
	if pass.TypesInfo == nil {
		return nil, false
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return nil, false
	}
	return fn, true
}

func syntacticCallee(fun ast.Expr) (string, string, bool) {
	switch x := fun.(type) {
	case *ast.SelectorExpr:
		id, ok := x.X.(*ast.Ident)
		if !ok {
			return "", "", false
		}
		return id.Name, x.Sel.Name, true
	case *ast.Ident:
		return "", x.Name, true
	}
	return "", "", false
}

func isBoundedReader(pass *analysis.Pass, expr ast.Expr, bounded map[string]bool) bool {
	expr = unparen(expr)
	switch x := expr.(type) {
	case *ast.Ident:
		return bounded[x.Name]
	case *ast.CallExpr:
		pkg, name, ok := callee(pass, x.Fun)
		return ok && boundedCalls[qualified{pkg, name}]
	case *ast.UnaryExpr:
		return x.Op == token.AND && isLimitedReaderLit(pass, x.X)
	case *ast.CompositeLit:
		return isLimitedReaderLit(pass, x)
	}
	return false
}

func isLimitedReaderLit(pass *analysis.Pass, expr ast.Expr) bool {
	lit, ok := unparen(expr).(*ast.CompositeLit)
	if !ok {
		return false
	}
	if pass.TypesInfo != nil {
		if t := pass.TypesInfo.TypeOf(lit); t != nil {
			return isNamedType(t, "io", "LimitedReader")
		}
	}
	sel, ok := lit.Type.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return id.Name == "io" && sel.Sel.Name == "LimitedReader"
}

func isBufferDest(pass *analysis.Pass, expr ast.Expr) bool {
	expr = unparen(expr)
	if pass.TypesInfo != nil {
		if t := pass.TypesInfo.TypeOf(expr); t != nil {
			return isBufferType(t)
		}
	}
	return syntacticBufferDest(expr)
}

func isBufferType(t types.Type) bool {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	return isNamedType(t, "bytes", "Buffer") || isNamedType(t, "strings", "Builder")
}

func isNamedType(t types.Type, path, name string) bool {
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	return obj.Pkg().Path() == path && obj.Name() == name
}

func syntacticBufferDest(expr ast.Expr) bool {
	expr = unparen(expr)
	if u, ok := expr.(*ast.UnaryExpr); ok {
		if u.Op != token.AND {
			return false
		}
		return isBufferTypeExpr(u.X)
	}
	if c, ok := expr.(*ast.CallExpr); ok {
		return isNewBuffer(c)
	}
	return isBufferTypeExpr(expr)
}

func isNewBuffer(call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}
	id, ok := unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	if id.Name != "new" {
		return false
	}
	return isBufferTypeExpr(call.Args[0])
}

func isBufferTypeExpr(expr ast.Expr) bool {
	expr = unparen(expr)
	if lit, ok := expr.(*ast.CompositeLit); ok {
		expr = lit.Type
	}
	return syntaxPkgName(expr, "bytes", "Buffer") || syntaxPkgName(expr, "strings", "Builder")
}

func syntaxPkgName(expr ast.Expr, pkg, name string) bool {
	sel, ok := unparen(expr).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return id.Name == pkg && sel.Sel.Name == name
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
			if isG20Ack(c.Text) {
				return true
			}
		}
	}
	return false
}

func isG20Ack(text string) bool {
	law, _, ok := acks.Comment(text)
	return ok && law == "G-20"
}
