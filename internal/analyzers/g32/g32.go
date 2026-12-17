// Package g32 implements G-32: benchmarks use b.Loop and report allocations.
//
// The analyzer inspects Benchmark*(b *testing.B) functions in *_test.go files,
// including benchmark closures passed to b.Run. A benchmark must loop with
// b.Loop() rather than the legacy b.N loop and must call b.ReportAllocs(); a
// parent sub-benchmark may report allocations on the outer b or on the inner
// benchmark b. An accompanying //tops:ack G-32 comment with a rationale of at
// least three words also satisfies the law.
package g32

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/acks"
)

const (
	diagLegacy = "benchmark uses legacy b.N loop; use for b.Loop() (G-32)"
	diagLoop   = "benchmark must loop with b.Loop(); add //tops:ack G-32 <reason> (G-32)"
	diagAllocs = "benchmark must call b.ReportAllocs(); add //tops:ack G-32 <reason> (G-32)"
)

type benchChild struct {
	param string
	pos   token.Pos
	body  *ast.BlockStmt
}

type benchInfo struct {
	hasLoop   bool
	hasAllocs bool
	legacyPos token.Pos
	children  []benchChild
}

// Analyzer reports benchmarks that use b.N, lack b.Loop, or omit b.ReportAllocs.
var Analyzer = &analysis.Analyzer{
	Name: "g32",
	Doc:  "flags benchmarks without b.Loop and b.ReportAllocs (G-32)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range pass.Files {
		if !isTestFile(pass, f) || ast.IsGenerated(f) {
			continue
		}
		inspectFile(pass, f)
	}
	return nil, nil
}

func inspectFile(pass *analysis.Pass, f *ast.File) {
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Recv != nil {
			continue
		}
		if !strings.HasPrefix(fd.Name.Name, "Benchmark") {
			continue
		}
		param, ok := benchParam(pass, fd.Type)
		if !ok {
			continue
		}
		analyzeNode(pass, f, fd.Pos(), param, fd.Body, false, false)
	}
}

func analyzeNode(pass *analysis.Pass, f *ast.File, funcPos token.Pos, param string, body *ast.BlockStmt, inheritedAllocs, inheritedAck bool) bool {
	info := scanBody(pass, f, param, body)
	acked := inheritedAck || nodeAcked(pass, f, funcPos, body)
	if !acked {
		reportLegacyOrLoop(pass, funcPos, info)
	}
	selfAllocs := inheritedAllocs || info.hasAllocs
	if selfAllocs {
		for _, ch := range info.children {
			analyzeNode(pass, f, ch.pos, ch.param, ch.body, true, acked)
		}
		return true
	}
	if len(info.children) == 0 {
		if !acked {
			pass.Reportf(funcPos, "%s", diagAllocs)
		}
		return false
	}
	allOK := true
	for _, ch := range info.children {
		if !analyzeNode(pass, f, ch.pos, ch.param, ch.body, false, acked) {
			allOK = false
		}
	}
	return allOK
}

func reportLegacyOrLoop(pass *analysis.Pass, funcPos token.Pos, info benchInfo) {
	if info.legacyPos != token.NoPos {
		pass.Reportf(info.legacyPos, "%s", diagLegacy)
		return
	}
	if info.hasLoop || len(info.children) > 0 {
		return
	}
	pass.Reportf(funcPos, "%s", diagLoop)
}

func scanBody(pass *analysis.Pass, f *ast.File, param string, body *ast.BlockStmt) benchInfo {
	var info benchInfo
	ast.Inspect(body, func(n ast.Node) bool {
		return collectNode(pass, param, n, &info)
	})
	return info
}

func collectNode(pass *analysis.Pass, param string, n ast.Node, info *benchInfo) bool {
	switch x := n.(type) {
	case *ast.FuncLit:
		return collectChild(pass, x, info)
	case *ast.CallExpr:
		collectCall(x, param, info)
	case *ast.SelectorExpr:
		collectLegacy(x, param, info)
	}
	return true
}

func collectChild(pass *analysis.Pass, lit *ast.FuncLit, info *benchInfo) bool {
	param, ok := benchParam(pass, lit.Type)
	if !ok || lit.Body == nil {
		return true
	}
	info.children = append(info.children, benchChild{param: param, pos: lit.Pos(), body: lit.Body})
	return false
}

func collectCall(call *ast.CallExpr, param string, info *benchInfo) {
	method, ok := methodName(call.Fun)
	if !ok {
		return
	}
	switch method {
	case "Loop":
		info.hasLoop = true
	case "ReportAllocs":
		info.hasAllocs = true
	}
}

func collectLegacy(sel *ast.SelectorExpr, param string, info *benchInfo) {
	if sel.Sel.Name != "N" || info.legacyPos != token.NoPos {
		return
	}
	id, ok := sel.X.(*ast.Ident)
	if ok && id.Name == param {
		info.legacyPos = sel.Pos()
	}
}

func methodName(fun ast.Expr) (string, bool) {
	sel, ok := unparen(fun).(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	return sel.Sel.Name, true
}

func benchParam(pass *analysis.Pass, ft *ast.FuncType) (string, bool) {
	if ft == nil || ft.Params == nil || len(ft.Params.List) != 1 {
		return "", false
	}
	field := ft.Params.List[0]
	if len(field.Names) != 1 || !isTestingB(pass, field.Type) {
		return "", false
	}
	return field.Names[0].Name, true
}

func isTestingB(pass *analysis.Pass, expr ast.Expr) bool {
	if pass.TypesInfo != nil {
		if t := pass.TypesInfo.TypeOf(expr); t != nil {
			return isTestingBPtr(t)
		}
	}
	return syntacticTestingPtr(expr, "B")
}

func isTestingBPtr(t types.Type) bool {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == "testing" && obj.Name() == "B"
}

func syntacticTestingPtr(expr ast.Expr, typeName string) bool {
	star, ok := unparen(expr).(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := unparen(star.X).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "testing" && sel.Sel.Name == typeName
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

func nodeAcked(pass *analysis.Pass, f *ast.File, funcPos token.Pos, body *ast.BlockStmt) bool {
	start := pass.Fset.Position(funcPos).Line
	end := pass.Fset.Position(body.End()).Line
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			cline := pass.Fset.Position(c.Slash).Line
			if cline < start-1 || cline > end {
				continue
			}
			if isG32Ack(c.Text) {
				return true
			}
		}
	}
	return false
}

func isG32Ack(text string) bool {
	law, _, ok := acks.Comment(text)
	return ok && law == "G-32"
}
