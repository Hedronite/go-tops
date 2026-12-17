// Package g44 implements G-44 (GO-23): bound-aware loop fan-out.
//
// A go statement, sync.WaitGroup.Go call or errgroup.Group.Go call inside a
// for or range loop in non-test, non-generated code is reported unless the
// loop is bound-aware: every enclosing loop has a fixed constant or
// runtime.NumCPU/runtime.GOMAXPROCS count, the innermost loop acquires a
// semaphore slot before the launch, the errgroup receiver has SetLimit set, or
// the launch carries a //tops:ack G-44 comment with a rationale of at least
// three words.
package g44

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/acks"
)

const diagFanOut = "unbounded fan-out in loop: %s needs a fixed worker count, semaphore, errgroup.SetLimit or //tops:ack G-44 <reason> (G-44)"

// Analyzer reports launch calls in loops without a recognized bound or ack.
// G7 activation hook: register g44.Analyzer in internal/analyzers.All and
// LawID and add "G-44": true to laws.liveReaders and analyzerLaws (plus the
// launch profiles and docs counts) when protocol 1.1.0 activates the law.
var Analyzer = &analysis.Analyzer{
	Name: "g44",
	Doc:  "flags unbounded loop fan-out from go, WaitGroup.Go and errgroup.Group.Go (G-44)",
	Run:  run,
}

type launch struct {
	node ast.Node
	pos  token.Pos
	recv ast.Expr // nil for a go statement; receiver of .Go for a method call
	kind string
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
	parents := parentMap(f)
	for _, l := range launches(pass, f, parents) {
		processLaunch(pass, f, l, parents)
	}
}

func parentMap(f *ast.File) map[ast.Node]ast.Node {
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	return parents
}

func launches(pass *analysis.Pass, f *ast.File, parents map[ast.Node]ast.Node) []launch {
	var out []launch
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt:
			out = append(out, launch{node: x, pos: x.Pos(), kind: "go statement"})
		case *ast.CallExpr:
			if _, isGo := parents[x].(*ast.GoStmt); isGo {
				return true
			}
			if sel, ok := isLaunchCall(pass, x); ok {
				out = append(out, launch{node: x, pos: x.Pos(), recv: sel.X, kind: "goroutine launch .Go call"})
			}
		}
		return true
	})
	return out
}

func isLaunchCall(pass *analysis.Pass, call *ast.CallExpr) (*ast.SelectorExpr, bool) {
	sel, ok := unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Go" || pass.TypesInfo == nil {
		return nil, false
	}
	path, name, ok := namedPathName(pass.TypesInfo.TypeOf(sel.X))
	if !ok || !launchType(path, name) {
		return nil, false
	}
	return sel, true
}

func launchType(path, name string) bool {
	switch path {
	case "sync":
		return name == "WaitGroup"
	case "golang.org/x/sync/errgroup":
		return name == "Group"
	}
	return false
}

func namedPathName(t types.Type) (string, string, bool) {
	if t == nil {
		return "", "", false
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return "", "", false
	}
	obj := named.Obj()
	if obj.Pkg() == nil {
		return "", "", false
	}
	return obj.Pkg().Path(), obj.Name(), true
}

func processLaunch(pass *analysis.Pass, f *ast.File, l launch, parents map[ast.Node]ast.Node) {
	loops, fn := enclosing(l.node, parents)
	if len(loops) == 0 || launchAcked(pass, f, l.pos) {
		return
	}
	if launchBounded(pass, fn, l, loops) {
		return
	}
	pass.Reportf(l.pos, diagFanOut, l.kind)
}

func enclosing(node ast.Node, parents map[ast.Node]ast.Node) (loops []ast.Node, fn ast.Node) {
	for cur := parents[node]; cur != nil; cur = parents[cur] {
		switch cur.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			loops = append(loops, cur)
		case *ast.FuncDecl, *ast.FuncLit:
			return loops, cur
		}
	}
	return loops, nil
}

func launchBounded(pass *analysis.Pass, fn ast.Node, l launch, loops []ast.Node) bool {
	if l.recv != nil && hasSetLimit(pass, fn, l.recv, l.pos) {
		return true
	}
	vars := boundVars(pass, fn)
	if allFixedBoundLoops(pass, loops, vars) {
		return true
	}
	return semaphoreBefore(pass, loops[0], l.pos)
}

func allFixedBoundLoops(pass *analysis.Pass, loops []ast.Node, vars map[string]bool) bool {
	if len(loops) == 0 {
		return false
	}
	for _, loop := range loops {
		if !fixedBoundLoop(pass, loop, vars) {
			return false
		}
	}
	return true
}

func fixedBoundLoop(pass *analysis.Pass, loop ast.Node, vars map[string]bool) bool {
	switch x := loop.(type) {
	case *ast.RangeStmt:
		return fixedBoundExpr(pass, x.X, vars)
	case *ast.ForStmt:
		name := loopVarName(x.Init)
		if name == "" {
			return false
		}
		if x.Cond == nil {
			return false
		}
		return boundCond(pass, x.Cond, vars, name)
	}
	return false
}

func loopVarName(init ast.Stmt) string {
	as, ok := init.(*ast.AssignStmt)
	if !ok {
		return ""
	}
	if len(as.Lhs) != 1 {
		return ""
	}
	id, ok := as.Lhs[0].(*ast.Ident)
	if !ok {
		return ""
	}
	return id.Name
}

func boundCond(pass *analysis.Pass, cond ast.Expr, vars map[string]bool, loopVar string) bool {
	bin, ok := unparen(cond).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	if !isCompareOp(bin.Op) {
		return false
	}
	if isNamedIdent(bin.X, loopVar) && !isNamedIdent(bin.Y, loopVar) && fixedBoundExpr(pass, bin.Y, vars) {
		return true
	}
	return isNamedIdent(bin.Y, loopVar) && !isNamedIdent(bin.X, loopVar) && fixedBoundExpr(pass, bin.X, vars)
}

func isCompareOp(op token.Token) bool {
	switch op {
	case token.LSS, token.LEQ, token.GTR, token.GEQ, token.NEQ:
		return true
	}
	return false
}

func isNamedIdent(e ast.Expr, name string) bool {
	id, ok := unparen(e).(*ast.Ident)
	return ok && id.Name == name
}

func fixedBoundExpr(pass *analysis.Pass, expr ast.Expr, vars map[string]bool) bool {
	expr = unparen(expr)
	if call, ok := expr.(*ast.CallExpr); ok {
		if isRuntimeBoundCall(pass, call) || isMinWorkerBound(pass, call, vars) {
			return true
		}
	}
	if id, ok := expr.(*ast.Ident); ok && vars[id.Name] {
		return true
	}
	if isWorkerConfigCap(expr) {
		return true
	}
	return isIntConstant(pass, expr)
}

// isMinWorkerBound recognizes a capped worker pool such as
// min(opts.Workers, len(jobs)) or min(runtime.NumCPU(), len(jobs)): the loop
// is bounded by a worker cap even when the other side is a collection length.
func isMinWorkerBound(pass *analysis.Pass, call *ast.CallExpr, vars map[string]bool) bool {
	if !isBuiltinMin(pass, call.Fun) {
		return false
	}
	if len(call.Args) < 2 {
		return false
	}
	for _, arg := range call.Args {
		if isWorkerConfigCap(unparen(arg)) || isBoundArg(pass, arg, vars) {
			return true
		}
	}
	return false
}

func isBoundArg(pass *analysis.Pass, arg ast.Expr, vars map[string]bool) bool {
	arg = unparen(arg)
	if call, ok := arg.(*ast.CallExpr); ok && isRuntimeBoundCall(pass, call) {
		return true
	}
	if id, ok := arg.(*ast.Ident); ok && vars[id.Name] {
		return true
	}
	return isIntConstant(pass, arg)
}

func isBuiltinMin(pass *analysis.Pass, fun ast.Expr) bool {
	id, ok := unparen(fun).(*ast.Ident)
	if !ok || id.Name != "min" {
		return false
	}
	if pass.TypesInfo == nil {
		return true
	}
	obj, ok := pass.TypesInfo.Uses[id].(*types.Builtin)
	return ok && obj.Name() == "min"
}

// isWorkerConfigCap recognizes a configuration field naming a worker count,
// such as opts.Workers or cfg.MaxWorkers.
func isWorkerConfigCap(expr ast.Expr) bool {
	sel, ok := unparen(expr).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return workerLimitName(sel.Sel.Name)
}

func workerLimitName(name string) bool {
	low := strings.ToLower(name)
	for _, word := range []string{"worker", "concurrency", "parallel", "limit", "poolsize"} {
		if strings.Contains(low, word) {
			return true
		}
	}
	return false
}

func isRuntimeBoundCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	sel, ok := unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || (sel.Sel.Name != "NumCPU" && sel.Sel.Name != "GOMAXPROCS") {
		return false
	}
	id, ok := unparen(sel.X).(*ast.Ident)
	if !ok {
		return false
	}
	if pass.TypesInfo == nil {
		return id.Name == "runtime"
	}
	obj, ok := pass.TypesInfo.Uses[id].(*types.PkgName)
	return ok && obj.Imported().Path() == "runtime"
}

func isIntConstant(pass *analysis.Pass, expr ast.Expr) bool {
	if pass != nil && pass.TypesInfo != nil {
		if tv, ok := pass.TypesInfo.Types[expr]; ok && tv.Value != nil {
			return tv.Value.Kind().String() == "Int"
		}
	}
	lit, ok := expr.(*ast.BasicLit)
	return ok && lit.Kind == token.INT
}

// boundVars collects local variables of fn whose assignments all have a fixed
// bound expression (a constant or runtime.NumCPU/GOMAXPROCS), such as
// workers := 4 or workers := runtime.NumCPU().
func boundVars(pass *analysis.Pass, fn ast.Node) map[string]bool {
	if fn == nil {
		return nil
	}
	state := map[string]bool{}
	recordParams(fn, state)
	ast.Inspect(fn, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if isNestedFuncLit(fn, n) {
			return false
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			recordAssign(pass, x.Lhs, x.Rhs, state)
		case *ast.ValueSpec:
			recordValueSpec(pass, x, state)
		}
		return true
	})
	return trueKeys(state)
}

func trueKeys(state map[string]bool) map[string]bool {
	out := map[string]bool{}
	for name, ok := range state {
		if ok {
			out[name] = true
		}
	}
	return out
}

func isNestedFuncLit(root, n ast.Node) bool {
	if _, ok := n.(*ast.FuncLit); !ok {
		return false
	}
	return n != root
}

func recordParams(fn ast.Node, state map[string]bool) {
	ft := funcType(fn)
	if ft == nil {
		return
	}
	if ft.Params == nil {
		return
	}
	for _, field := range ft.Params.List {
		for _, name := range field.Names {
			if workerLimitName(name.Name) {
				state[name.Name] = true
			}
		}
	}
}

func funcType(fn ast.Node) *ast.FuncType {
	switch x := fn.(type) {
	case *ast.FuncDecl:
		return x.Type
	case *ast.FuncLit:
		return x.Type
	}
	return nil
}

func recordAssign(pass *analysis.Pass, lhs, rhs []ast.Expr, state map[string]bool) {
	if len(lhs) != len(rhs) {
		return
	}
	for i, l := range lhs {
		if id, ok := l.(*ast.Ident); ok {
			recordBinding(pass, id.Name, rhs[i], state)
		}
	}
}

func recordValueSpec(pass *analysis.Pass, spec *ast.ValueSpec, state map[string]bool) {
	if len(spec.Values) != len(spec.Names) {
		return
	}
	for i, name := range spec.Names {
		recordBinding(pass, name.Name, spec.Values[i], state)
	}
}

func recordBinding(pass *analysis.Pass, name string, rhs ast.Expr, state map[string]bool) {
	bound := isStaticBound(pass, rhs)
	prev, seen := state[name]
	if !seen {
		state[name] = bound
		return
	}
	state[name] = prev && bound
}

func isStaticBound(pass *analysis.Pass, expr ast.Expr) bool {
	if call, ok := unparen(expr).(*ast.CallExpr); ok && isRuntimeBoundCall(pass, call) {
		return true
	}
	return isIntConstant(pass, expr)
}

func semaphoreBefore(pass *analysis.Pass, loop ast.Node, target token.Pos) bool {
	body := loopBody(loop)
	if body == nil {
		return false
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found || n == nil {
			return false
		}
		if stopSemaphoreScan(n, target) {
			return false
		}
		if isSemaphoreAcquire(pass, n) {
			found = true
			return false
		}
		return true
	})
	return found
}

func stopSemaphoreScan(n ast.Node, target token.Pos) bool {
	if _, ok := n.(*ast.FuncLit); ok {
		return true
	}
	return n.Pos() >= target
}

func isSemaphoreAcquire(pass *analysis.Pass, n ast.Node) bool {
	switch x := n.(type) {
	case *ast.SendStmt:
		return isSemaphoreSend(pass, x)
	case *ast.UnaryExpr:
		return x.Op == token.ARROW && isSemaphoreRecv(pass, x)
	case *ast.CallExpr:
		return isSemaphoreHelperCall(pass, x)
	}
	return false
}

func loopBody(loop ast.Node) *ast.BlockStmt {
	switch x := loop.(type) {
	case *ast.ForStmt:
		return x.Body
	case *ast.RangeStmt:
		return x.Body
	}
	return nil
}

func isSemaphoreSend(pass *analysis.Pass, send *ast.SendStmt) bool {
	return isChanOfEmptyStruct(pass, send.Chan) && isEmptyStructValue(pass, send.Value)
}

// isSemaphoreHelperCall recognizes a permit taken through a helper, such as
// if !acquire(ctx, sem) { continue }: a non-builtin call before the launch
// that takes a chan struct{} permit channel, or an Acquire method.
func isSemaphoreHelperCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	if pass.TypesInfo == nil || isBuiltinCall(pass, call.Fun) {
		return false
	}
	if isAcquireMethod(call.Fun) {
		return true
	}
	return anyChanArg(pass, call.Args)
}

func isBuiltinCall(pass *analysis.Pass, fun ast.Expr) bool {
	id, ok := unparen(fun).(*ast.Ident)
	if !ok {
		return false
	}
	_, builtin := pass.TypesInfo.Uses[id].(*types.Builtin)
	return builtin
}

func isAcquireMethod(fun ast.Expr) bool {
	sel, ok := unparen(fun).(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Acquire"
}

func anyChanArg(pass *analysis.Pass, args []ast.Expr) bool {
	for _, arg := range args {
		if isChanOfEmptyStruct(pass, arg) {
			return true
		}
	}
	return false
}

func isSemaphoreRecv(pass *analysis.Pass, recv *ast.UnaryExpr) bool {
	switch unparen(recv.X).(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return isChanOfEmptyStruct(pass, recv.X)
	}
	return false
}

func isChanOfEmptyStruct(pass *analysis.Pass, expr ast.Expr) bool {
	if pass.TypesInfo == nil {
		return false
	}
	t := pass.TypesInfo.TypeOf(expr)
	if t == nil {
		return false
	}
	ch, ok := t.Underlying().(*types.Chan)
	return ok && isEmptyStructType(ch.Elem())
}

func isEmptyStructValue(pass *analysis.Pass, expr ast.Expr) bool {
	if pass.TypesInfo == nil {
		return false
	}
	t := pass.TypesInfo.TypeOf(expr)
	return t != nil && isEmptyStructType(t)
}

func isEmptyStructType(t types.Type) bool {
	st, ok := t.Underlying().(*types.Struct)
	return ok && st.NumFields() == 0
}

func hasSetLimit(pass *analysis.Pass, fn ast.Node, recv ast.Expr, before token.Pos) bool {
	if fn == nil || pass.TypesInfo == nil {
		return false
	}
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if isNestedFuncLit(fn, n) {
			return false
		}
		if isSetLimitCall(pass, n, recv, before) {
			found = true
		}
		return true
	})
	return found
}

func isSetLimitCall(pass *analysis.Pass, n ast.Node, recv ast.Expr, before token.Pos) bool {
	call, ok := n.(*ast.CallExpr)
	if !ok || call.Pos() >= before {
		return false
	}
	sel, ok := unparen(call.Fun).(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "SetLimit" && sameExpr(sel.X, recv)
}

func sameExpr(a, b ast.Expr) bool {
	switch x := unparen(a).(type) {
	case *ast.Ident:
		y, ok := unparen(b).(*ast.Ident)
		return ok && x.Name == y.Name
	case *ast.SelectorExpr:
		y, ok := unparen(b).(*ast.SelectorExpr)
		return ok && x.Sel.Name == y.Sel.Name && sameExpr(x.X, y.X)
	}
	return false
}

func launchAcked(pass *analysis.Pass, f *ast.File, pos token.Pos) bool {
	line := pass.Fset.Position(pos).Line
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			cline := pass.Fset.Position(c.Slash).Line
			if cline != line && cline != line-1 {
				continue
			}
			if law, _, ok := acks.Comment(c.Text); ok && law == "G-44" {
				return true
			}
		}
	}
	return false
}

func isTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(f.Pos()).Filename, "_test.go")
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
