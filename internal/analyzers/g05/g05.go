// Package g05 implements G-05: no unbuffered channel send inside a goroutine
// that can strand it on an early return.
//
// The analyzer records unbuffered channels created by make(chan T) with the
// capacity omitted or a compile-time constant zero, follows those channels
// through local variables, assignments and struct literal fields with go/types,
// and inspects go statements whose call operand is a function literal. A send
// on a tracked unbuffered channel is reported unless its nearest enclosing
// select has a cancellation/done receive case or a default clause, or a
// //tops:ack G-05 comment with a rationale of at least three words sits at the
// send.
package g05

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/acks"
)

const diagStrand = "unbuffered channel send in goroutine can strand; guard it with a select done/default case or add //tops:ack G-05 <reason> (G-05)"

// Analyzer reports unbuffered channel sends in goroutine literals without a
// select guard or ack.
var Analyzer = &analysis.Analyzer{
	Name: "g05",
	Doc:  "flags unbuffered channel sends in goroutines without a select done/default guard or ack (G-05)",
	Run:  run,
}

var doneNames = map[string]bool{
	"done": true, "stop": true, "quit": true, "cancel": true, "shutdown": true,
}

type tracker struct {
	pass       *analysis.Pass
	assigns    map[types.Object][]ast.Expr
	unbuffered map[types.Object]bool
}

func run(pass *analysis.Pass) (any, error) {
	files := eligibleFiles(pass)
	if len(files) == 0 {
		return nil, nil
	}
	tr := newTracker(pass, files)
	tr.compute()
	for _, f := range files {
		tr.inspectFile(f)
	}
	return nil, nil
}

func eligibleFiles(pass *analysis.Pass) []*ast.File {
	var files []*ast.File
	for _, f := range pass.Files {
		if isTestFile(pass, f) || ast.IsGenerated(f) {
			continue
		}
		files = append(files, f)
	}
	return files
}

func newTracker(pass *analysis.Pass, files []*ast.File) *tracker {
	tr := &tracker{
		pass:       pass,
		assigns:    map[types.Object][]ast.Expr{},
		unbuffered: map[types.Object]bool{},
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ValueSpec:
				tr.collectValueSpec(x)
			case *ast.AssignStmt:
				tr.collectAssign(x)
			case *ast.CompositeLit:
				tr.collectCompositeLit(x)
			}
			return true
		})
	}
	return tr
}

func (tr *tracker) collectValueSpec(spec *ast.ValueSpec) {
	if len(spec.Values) == 0 {
		return
	}
	if len(spec.Values) != len(spec.Names) {
		for _, name := range spec.Names {
			if obj := tr.pass.TypesInfo.Defs[name]; isChanObject(obj) {
				tr.addAssign(obj, nil)
			}
		}
		return
	}
	for i, name := range spec.Names {
		obj := tr.pass.TypesInfo.Defs[name]
		if isChanObject(obj) {
			tr.addAssign(obj, spec.Values[i])
		}
	}
}

func (tr *tracker) collectAssign(stmt *ast.AssignStmt) {
	if len(stmt.Lhs) != len(stmt.Rhs) {
		for _, lhs := range stmt.Lhs {
			if obj := tr.lhsObject(lhs, stmt.Tok); isChanObject(obj) {
				tr.addAssign(obj, nil)
			}
		}
		return
	}
	for i, lhs := range stmt.Lhs {
		obj := tr.lhsObject(lhs, stmt.Tok)
		if isChanObject(obj) {
			tr.addAssign(obj, stmt.Rhs[i])
		}
	}
}

func (tr *tracker) lhsObject(expr ast.Expr, tok token.Token) types.Object {
	switch x := unparen(expr).(type) {
	case *ast.Ident:
		if tok == token.DEFINE {
			if obj := tr.pass.TypesInfo.Defs[x]; obj != nil {
				return obj
			}
		}
		return tr.pass.TypesInfo.Uses[x]
	case *ast.SelectorExpr:
		return fieldObject(tr.pass.TypesInfo, x)
	}
	return nil
}

func (tr *tracker) collectCompositeLit(lit *ast.CompositeLit) {
	st, ok := structType(tr.pass.TypesInfo.TypeOf(lit))
	if !ok {
		return
	}
	for i, elt := range lit.Elts {
		field, value := compositeField(st, i, elt)
		if field == nil {
			continue
		}
		if !isChanObject(field) {
			continue
		}
		tr.addAssign(field, value)
	}
}

func compositeField(st *types.Struct, index int, elt ast.Expr) (*types.Var, ast.Expr) {
	if kv, ok := elt.(*ast.KeyValueExpr); ok {
		key, ok := unparen(kv.Key).(*ast.Ident)
		if !ok {
			return nil, nil
		}
		for i := 0; i < st.NumFields(); i++ {
			if st.Field(i).Name() == key.Name {
				return st.Field(i), kv.Value
			}
		}
		return nil, nil
	}
	if index < st.NumFields() {
		return st.Field(index), elt
	}
	return nil, nil
}

func structType(t types.Type) (*types.Struct, bool) {
	if t == nil {
		return nil, false
	}
	for {
		t = types.Unalias(t).Underlying()
		p, ok := t.(*types.Pointer)
		if !ok {
			break
		}
		t = p.Elem()
	}
	st, ok := t.(*types.Struct)
	return st, ok
}

func (tr *tracker) addAssign(obj types.Object, expr ast.Expr) {
	if obj == nil {
		return
	}
	tr.assigns[obj] = append(tr.assigns[obj], expr)
}

func (tr *tracker) compute() {
	for {
		if !tr.propagate() {
			return
		}
	}
}

func (tr *tracker) propagate() bool {
	changed := false
	for obj, exprs := range tr.assigns {
		if tr.unbuffered[obj] {
			continue
		}
		if tr.allUnbuffered(exprs) {
			tr.unbuffered[obj] = true
			changed = true
		}
	}
	return changed
}

func (tr *tracker) allUnbuffered(exprs []ast.Expr) bool {
	for _, expr := range exprs {
		if !tr.isUnbufferedExpr(expr, tr.unbuffered) {
			return false
		}
	}
	return true
}

func (tr *tracker) isUnbufferedExpr(expr ast.Expr, state map[types.Object]bool) bool {
	if expr == nil {
		return false
	}
	if call, ok := unparen(expr).(*ast.CallExpr); ok {
		return isUnbufferedMake(tr.pass.TypesInfo, call)
	}
	obj := tr.channelObject(expr)
	if obj == nil {
		return false
	}
	return state[obj]
}

func (tr *tracker) channelObject(expr ast.Expr) types.Object {
	if expr == nil {
		return nil
	}
	switch x := unparen(expr).(type) {
	case *ast.Ident:
		return tr.pass.TypesInfo.Uses[x]
	case *ast.SelectorExpr:
		return fieldObject(tr.pass.TypesInfo, x)
	}
	return nil
}

func fieldObject(info *types.Info, sel *ast.SelectorExpr) types.Object {
	if info == nil {
		return nil
	}
	if selection, ok := info.Selections[sel]; ok {
		if obj, ok := selection.Obj().(*types.Var); ok {
			return obj
		}
	}
	if obj, ok := info.Uses[sel.Sel].(*types.Var); ok {
		return obj
	}
	return nil
}

func isChanObject(obj types.Object) bool {
	if obj == nil || obj.Type() == nil {
		return false
	}
	_, ok := types.Unalias(obj.Type()).Underlying().(*types.Chan)
	return ok
}

func isUnbufferedMake(info *types.Info, call *ast.CallExpr) bool {
	if info == nil || call == nil {
		return false
	}
	if !isMakeCall(info, call.Fun) {
		return false
	}
	if len(call.Args) == 0 || !isChanType(info.TypeOf(call.Args[0])) {
		return false
	}
	if len(call.Args) == 1 {
		return true
	}
	if len(call.Args) != 2 {
		return false
	}
	return isZeroIntConst(info, call.Args[1])
}

func isMakeCall(info *types.Info, fun ast.Expr) bool {
	id, ok := unparen(fun).(*ast.Ident)
	if !ok {
		return false
	}
	builtin, ok := info.Uses[id].(*types.Builtin)
	return ok && builtin.Name() == "make"
}

func isChanType(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := types.Unalias(t).Underlying().(*types.Chan)
	return ok
}

func isZeroIntConst(info *types.Info, expr ast.Expr) bool {
	tv, ok := info.Types[expr]
	if !ok {
		return false
	}
	if tv.Value == nil {
		return false
	}
	return tv.Value.String() == "0"
}

func (tr *tracker) inspectFile(f *ast.File) {
	parents := parentMap(f)
	ast.Inspect(f, func(n ast.Node) bool {
		g, ok := n.(*ast.GoStmt)
		if !ok {
			return true
		}
		lit, ok := unparen(g.Call.Fun).(*ast.FuncLit)
		if !ok {
			return true
		}
		tr.inspectGo(f, parents, g, lit)
		return true
	})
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

func (tr *tracker) inspectGo(f *ast.File, parents map[ast.Node]ast.Node, g *ast.GoStmt, lit *ast.FuncLit) {
	extra := tr.paramBindings(lit, g.Call.Args)
	walkGoroutineBody(lit.Body, func(send *ast.SendStmt) {
		if !tr.isTrackedSend(send.Chan, extra) {
			return
		}
		if hasAck(tr.pass, f, send.Pos()) || selectGuarded(parents, send) {
			return
		}
		tr.pass.Reportf(send.Pos(), diagStrand)
	})
}

// walkGoroutineBody visits sends in a goroutine body, including sends inside
// nested function literals, but skips nested go statements because each go
// statement is visited as its own goroutine.
func walkGoroutineBody(root ast.Node, visit func(*ast.SendStmt)) {
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			return true
		}
		if _, ok := n.(*ast.GoStmt); ok {
			return false
		}
		if send, ok := n.(*ast.SendStmt); ok {
			visit(send)
		}
		return true
	})
}

func (tr *tracker) paramBindings(lit *ast.FuncLit, args []ast.Expr) map[types.Object]bool {
	out := map[types.Object]bool{}
	params := funcLitParams(lit)
	if params == nil {
		return out
	}
	for i, obj := range tr.paramObjects(params) {
		if i >= len(args) {
			break
		}
		if isChanObject(obj) && tr.isUnbufferedExpr(args[i], tr.unbuffered) {
			out[obj] = true
		}
	}
	return out
}

func funcLitParams(lit *ast.FuncLit) *ast.FieldList {
	if lit == nil || lit.Type == nil {
		return nil
	}
	return lit.Type.Params
}

func (tr *tracker) paramObjects(params *ast.FieldList) []types.Object {
	var out []types.Object
	for _, field := range params.List {
		if len(field.Names) == 0 {
			out = append(out, nil)
			continue
		}
		for _, name := range field.Names {
			out = append(out, tr.pass.TypesInfo.Defs[name])
		}
	}
	return out
}

func (tr *tracker) isTrackedSend(expr ast.Expr, extra map[types.Object]bool) bool {
	if tr.isUnbufferedExpr(expr, tr.unbuffered) {
		return true
	}
	obj := tr.channelObject(expr)
	if obj == nil {
		return false
	}
	return extra[obj]
}

func selectGuarded(parents map[ast.Node]ast.Node, send *ast.SendStmt) bool {
	cc, ok := parents[send].(*ast.CommClause)
	if !ok {
		return false
	}
	if cc.Comm != send {
		return false
	}
	block, ok := parents[cc].(*ast.BlockStmt)
	if !ok {
		return false
	}
	sel, ok := parents[block].(*ast.SelectStmt)
	if !ok {
		return false
	}
	return selectHasGuard(sel)
}

func selectHasGuard(sel *ast.SelectStmt) bool {
	for _, stmt := range sel.Body.List {
		cc, ok := stmt.(*ast.CommClause)
		if !ok {
			continue
		}
		if cc.Comm == nil || isDoneComm(cc.Comm) {
			return true
		}
	}
	return false
}

func isDoneComm(comm ast.Stmt) bool {
	switch x := comm.(type) {
	case *ast.ExprStmt:
		return isDoneRecv(x.X)
	case *ast.AssignStmt:
		for _, rhs := range x.Rhs {
			if isDoneRecv(rhs) {
				return true
			}
		}
	}
	return false
}

func isDoneRecv(expr ast.Expr) bool {
	u, ok := unparen(expr).(*ast.UnaryExpr)
	if !ok {
		return false
	}
	if u.Op != token.ARROW {
		return false
	}
	return isDoneChan(u.X)
}

func isDoneChan(expr ast.Expr) bool {
	switch x := unparen(expr).(type) {
	case *ast.CallExpr:
		sel, ok := unparen(x.Fun).(*ast.SelectorExpr)
		return ok && sel.Sel.Name == "Done"
	case *ast.Ident:
		return doneNames[x.Name]
	case *ast.SelectorExpr:
		return doneNames[x.Sel.Name]
	}
	return false
}

func hasAck(pass *analysis.Pass, f *ast.File, pos token.Pos) bool {
	line := pass.Fset.Position(pos).Line
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			cline := pass.Fset.Position(c.Slash).Line
			if cline != line && cline != line-1 {
				continue
			}
			if law, _, ok := acks.Comment(c.Text); ok && law == "G-05" {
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
