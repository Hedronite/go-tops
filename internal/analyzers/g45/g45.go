// Package g45 implements G-45 (GO-06): no statically typed-nil error returns.
//
// It inspects functions, methods and function literals whose last result type
// is builtin error (or an identical interface) in non-generated files,
// including tests. It flags concrete typed-nil conversions, concrete nilable
// error locals returned without a guaranteed non-nil assignment, and interface
// error locals assigned a typed-nil concrete value. G-45 is severity R, so
// //tops:ack does not suppress a finding.
package g45

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

const diagTypedNil = "statically typed-nil error return %s; return nil, a non-nil value, or a constructor result (G-45)"

// Analyzer reports statically typed-nil error returns.
var Analyzer = &analysis.Analyzer{
	Name: "g45",
	Doc:  "flags statically typed-nil error returns in functions, methods and function literals (G-45)",
	Run:  run,
}

type valueState int

const (
	stateUnknown valueState = iota
	stateNil
	stateTypedNil
	stateNonNil
)

type funcContext struct {
	pass      *analysis.Pass
	info      *types.Info
	errorType types.Type
	vals      map[types.Object]valueState
	nResults  int
}

func run(pass *analysis.Pass) (any, error) {
	errorType := types.Universe.Lookup("error").Type()
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		inspectFile(pass, f, errorType)
	}
	return nil, nil
}

func inspectFile(pass *analysis.Pass, f *ast.File, errorType types.Type) {
	ast.Inspect(f, func(n ast.Node) bool {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if fn.Body != nil {
				processFunc(pass, fn.Body, declSignature(pass, fn), errorType)
			}
		case *ast.FuncLit:
			if fn.Body != nil {
				processFunc(pass, fn.Body, litSignature(pass, fn), errorType)
			}
		}
		return true
	})
}

func declSignature(pass *analysis.Pass, fn *ast.FuncDecl) *types.Signature {
	obj := pass.TypesInfo.Defs[fn.Name]
	if obj == nil {
		return nil
	}
	sig, ok := obj.Type().(*types.Signature)
	if !ok {
		return nil
	}
	return sig
}

func litSignature(pass *analysis.Pass, fn *ast.FuncLit) *types.Signature {
	t := pass.TypesInfo.TypeOf(fn)
	if t == nil {
		return nil
	}
	sig, ok := t.(*types.Signature)
	if !ok {
		return nil
	}
	return sig
}

func processFunc(pass *analysis.Pass, body *ast.BlockStmt, sig *types.Signature, errorType types.Type) {
	if sig == nil {
		return
	}
	results := sig.Results()
	if results.Len() == 0 {
		return
	}
	last := results.At(results.Len() - 1).Type()
	if !isErrorInterface(last, errorType) {
		return
	}
	c := &funcContext{
		pass:      pass,
		info:      pass.TypesInfo,
		errorType: errorType,
		vals:      map[types.Object]valueState{},
		nResults:  results.Len(),
	}
	c.walkBlock(body)
}

func isErrorInterface(t types.Type, errorType types.Type) bool {
	if t == nil {
		return false
	}
	if types.Identical(t, errorType) {
		return true
	}
	return types.Identical(t.Underlying(), errorType.Underlying())
}

func (c *funcContext) walkBlock(block *ast.BlockStmt) {
	if block == nil {
		return
	}
	for _, stmt := range block.List {
		c.walkStmt(stmt)
	}
}

func (c *funcContext) walkStmt(stmt ast.Stmt) {
	if c.walkBasicStmt(stmt) {
		return
	}
	c.walkControlStmt(stmt)
}

func (c *funcContext) walkBasicStmt(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		c.walkBlock(s)
	case *ast.DeclStmt:
		c.declStmt(s)
	case *ast.AssignStmt:
		c.assignStmt(s)
	case *ast.ReturnStmt:
		c.returnStmt(s)
	case *ast.LabeledStmt:
		c.walkStmt(s.Stmt)
	default:
		return false
	}
	return true
}

func (c *funcContext) walkControlStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.IfStmt:
		c.ifStmt(s)
	case *ast.ForStmt:
		c.forStmt(s)
	case *ast.RangeStmt:
		c.rangeStmt(s)
	case *ast.SwitchStmt:
		c.switchStmt(s)
	case *ast.TypeSwitchStmt:
		c.typeSwitchStmt(s)
	case *ast.SelectStmt:
		c.selectStmt(s)
	}
}

func cloneVals(in map[types.Object]valueState) map[types.Object]valueState {
	out := make(map[types.Object]valueState, len(in))
	for obj, state := range in {
		out[obj] = state
	}
	return out
}

func mergeVals(a, b map[types.Object]valueState) map[types.Object]valueState {
	out := cloneVals(a)
	for obj, sv := range b {
		sa, ok := out[obj]
		if !ok {
			out[obj] = sv
			continue
		}
		out[obj] = mergeState(sa, sv)
	}
	return out
}

func mergeState(a, b valueState) valueState {
	if a == b {
		return a
	}
	if a == stateTypedNil || b == stateTypedNil {
		return stateTypedNil
	}
	return stateUnknown
}

func (c *funcContext) declStmt(d *ast.DeclStmt) {
	gd, ok := d.Decl.(*ast.GenDecl)
	if !ok {
		return
	}
	if gd.Tok != token.VAR {
		return
	}
	for _, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		c.valueSpec(vs)
	}
}

func (c *funcContext) valueSpec(vs *ast.ValueSpec) {
	if len(vs.Values) == 0 {
		c.zeroSpec(vs.Names)
		return
	}
	if len(vs.Values) != len(vs.Names) {
		return
	}
	c.assignSpecValues(vs)
}

func (c *funcContext) zeroSpec(names []*ast.Ident) {
	for _, name := range names {
		obj := c.info.Defs[name]
		if obj != nil {
			c.vals[obj] = c.zeroState(obj.Type())
		}
	}
}

func (c *funcContext) assignSpecValues(vs *ast.ValueSpec) {
	next := make([]valueState, len(vs.Names))
	for i, name := range vs.Names {
		obj := c.info.Defs[name]
		if obj == nil {
			continue
		}
		next[i] = c.stateForAssignment(obj.Type(), vs.Values[i])
	}
	for i, name := range vs.Names {
		if obj := c.info.Defs[name]; obj != nil {
			c.vals[obj] = next[i]
		}
	}
}

func (c *funcContext) assignStmt(s *ast.AssignStmt) {
	if len(s.Lhs) != len(s.Rhs) {
		for _, lhs := range s.Lhs {
			if obj := c.lhsObject(lhs, s.Tok); obj != nil {
				c.vals[obj] = stateUnknown
			}
		}
		return
	}
	next := make([]valueState, len(s.Lhs))
	for i, lhs := range s.Lhs {
		obj := c.lhsObject(lhs, s.Tok)
		if obj == nil {
			continue
		}
		next[i] = c.stateForAssignment(obj.Type(), s.Rhs[i])
	}
	for i, lhs := range s.Lhs {
		if obj := c.lhsObject(lhs, s.Tok); obj != nil {
			c.vals[obj] = next[i]
		}
	}
}

func (c *funcContext) lhsObject(expr ast.Expr, tok token.Token) types.Object {
	id, ok := unparen(expr).(*ast.Ident)
	if !ok {
		return nil
	}
	if tok == token.DEFINE {
		if obj := c.info.Defs[id]; obj != nil {
			return obj
		}
	}
	return c.info.Uses[id]
}

func (c *funcContext) zeroState(t types.Type) valueState {
	if t == nil {
		return stateUnknown
	}
	if isInterfaceType(t) {
		return stateNil
	}
	if c.isNilableConcreteError(t) {
		return stateTypedNil
	}
	return stateUnknown
}

func (c *funcContext) stateForAssignment(target types.Type, rhs ast.Expr) valueState {
	if target == nil {
		return stateUnknown
	}
	if isInterfaceType(target) {
		return c.interfaceRHSState(rhs)
	}
	if c.isNilableConcreteError(target) {
		return c.concreteRHSState(rhs)
	}
	return stateUnknown
}

func (c *funcContext) concreteRHSState(expr ast.Expr) valueState {
	expr = unparen(expr)
	if isNilLiteral(c.info, expr) {
		return stateTypedNil
	}
	if c.isTypedNilConversion(expr) {
		return stateTypedNil
	}
	switch x := expr.(type) {
	case *ast.Ident:
		return c.identConcreteState(x)
	case *ast.UnaryExpr:
		if x.Op == token.AND {
			return stateNonNil
		}
	case *ast.CompositeLit, *ast.CallExpr, *ast.SelectorExpr:
		return stateNonNil
	}
	return stateUnknown
}

func (c *funcContext) identConcreteState(id *ast.Ident) valueState {
	obj := c.info.Uses[id]
	if obj == nil {
		return stateUnknown
	}
	if st, ok := c.vals[obj]; ok {
		return st
	}
	return stateNonNil
}

func (c *funcContext) interfaceRHSState(expr ast.Expr) valueState {
	e := unparen(expr)
	if isNilLiteral(c.info, e) {
		return stateNil
	}
	if operand, ok := c.conversionOperand(e); ok {
		return c.interfaceConversionState(e, operand)
	}
	t := c.info.TypeOf(e)
	if t == nil {
		return stateUnknown
	}
	if isInterfaceType(t) {
		return c.interfaceIdentState(e)
	}
	if isNilableType(t) {
		return c.concreteRHSState(e)
	}
	return stateNonNil
}

func (c *funcContext) interfaceConversionState(expr ast.Expr, operand ast.Expr) valueState {
	if isNilLiteral(c.info, operand) {
		return c.nilInterfaceConversionState(expr)
	}
	if operandIsNonNilableValue(c.info.TypeOf(operand)) {
		return stateNonNil
	}
	return c.concreteRHSState(operand)
}

func (c *funcContext) nilInterfaceConversionState(expr ast.Expr) valueState {
	if c.isTypedNilConversion(expr) {
		return stateTypedNil
	}
	return stateNil
}

func operandIsNonNilableValue(t types.Type) bool {
	if t == nil {
		return false
	}
	if isNilableType(t) {
		return false
	}
	return !isInterfaceType(t)
}

func (c *funcContext) interfaceIdentState(expr ast.Expr) valueState {
	id, ok := expr.(*ast.Ident)
	if !ok {
		return stateUnknown
	}
	obj := c.info.Uses[id]
	if obj == nil {
		return stateUnknown
	}
	if st, ok := c.vals[obj]; ok {
		return st
	}
	return stateUnknown
}

func (c *funcContext) conversionOperand(expr ast.Expr) (ast.Expr, bool) {
	call, ok := unparen(expr).(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	if len(call.Args) != 1 {
		return nil, false
	}
	tv, ok := c.info.Types[call.Fun]
	if !ok {
		return nil, false
	}
	if !tv.IsType() {
		return nil, false
	}
	return call.Args[0], true
}

func (c *funcContext) isTypedNilConversion(expr ast.Expr) bool {
	operand, ok := c.conversionOperand(expr)
	if !ok {
		return false
	}
	if !isNilLiteral(c.info, operand) {
		return false
	}
	call, ok := unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	target := c.info.TypeOf(call)
	if target == nil {
		return false
	}
	if isInterfaceType(target) {
		return false
	}
	if !isNilableType(target) {
		return false
	}
	return types.AssignableTo(target, c.errorType)
}

func (c *funcContext) isNilableConcreteError(t types.Type) bool {
	if t == nil {
		return false
	}
	if isInterfaceType(t) {
		return false
	}
	if !isNilableType(t) {
		return false
	}
	return types.AssignableTo(t, c.errorType)
}

func isNilableType(t types.Type) bool {
	if t == nil {
		return false
	}
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map, *types.Signature, *types.Chan:
		return true
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	}
	return false
}

func isInterfaceType(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := types.Unalias(t).Underlying().(*types.Interface)
	return ok
}

func isNilLiteral(info *types.Info, expr ast.Expr) bool {
	id, ok := unparen(expr).(*ast.Ident)
	if !ok || id.Name != "nil" {
		return false
	}
	if info == nil {
		return false
	}
	obj := info.Uses[id]
	if obj == nil {
		return true
	}
	return obj == types.Universe.Lookup("nil")
}

func (c *funcContext) returnStmt(ret *ast.ReturnStmt) {
	if len(ret.Results) == 0 {
		return
	}
	if len(ret.Results) != c.nResults {
		return
	}
	expr := ret.Results[len(ret.Results)-1]
	if expr == nil {
		return
	}
	t := c.info.TypeOf(expr)
	if t == nil {
		return
	}
	if isInterfaceType(t) {
		c.checkInterfaceReturn(expr)
		return
	}
	if !c.isNilableConcreteError(t) {
		return
	}
	c.checkConcreteReturn(expr)
}

func (c *funcContext) checkConcreteReturn(expr ast.Expr) {
	if c.isTypedNilConversion(expr) {
		c.pass.Reportf(expr.Pos(), diagTypedNil, "conversion")
		return
	}
	id, ok := unparen(expr).(*ast.Ident)
	if !ok {
		return
	}
	obj := c.info.Uses[id]
	if obj == nil {
		return
	}
	if st, tracked := c.vals[obj]; tracked && st == stateTypedNil {
		c.pass.Reportf(expr.Pos(), diagTypedNil, "local "+id.Name)
	}
}

func (c *funcContext) checkInterfaceReturn(expr ast.Expr) {
	e := unparen(expr)
	if operand, ok := c.conversionOperand(e); ok {
		if c.concreteExprTypedNil(operand) {
			c.pass.Reportf(expr.Pos(), diagTypedNil, "interface conversion")
		}
		return
	}
	if id, ok := e.(*ast.Ident); ok {
		obj := c.info.Uses[id]
		if obj != nil {
			if st, tracked := c.vals[obj]; tracked && st == stateTypedNil {
				c.pass.Reportf(expr.Pos(), diagTypedNil, "interface local "+id.Name)
			}
		}
	}
}

func (c *funcContext) concreteExprTypedNil(expr ast.Expr) bool {
	if c.isTypedNilConversion(expr) {
		return true
	}
	id, ok := unparen(expr).(*ast.Ident)
	if !ok {
		return false
	}
	obj := c.info.Uses[id]
	if obj == nil {
		return false
	}
	st, tracked := c.vals[obj]
	return tracked && st == stateTypedNil
}

func (c *funcContext) ifStmt(s *ast.IfStmt) {
	if s.Init != nil {
		c.walkStmt(s.Init)
	}
	before := cloneVals(c.vals)
	c.walkBlock(s.Body)
	thenVals := c.vals
	elseVals := cloneVals(before)
	if s.Else != nil {
		c.vals = cloneVals(before)
		c.walkStmt(s.Else)
		elseVals = c.vals
	}
	c.vals = mergeVals(thenVals, elseVals)
}

func (c *funcContext) forStmt(s *ast.ForStmt) {
	if s.Init != nil {
		c.walkStmt(s.Init)
	}
	before := cloneVals(c.vals)
	c.walkBlock(s.Body)
	afterVals := c.vals
	if s.Post != nil {
		c.vals = cloneVals(afterVals)
		c.walkStmt(s.Post)
		afterVals = c.vals
	}
	c.vals = mergeVals(before, afterVals)
}

func (c *funcContext) rangeStmt(s *ast.RangeStmt) {
	before := cloneVals(c.vals)
	c.walkBlock(s.Body)
	c.vals = mergeVals(before, c.vals)
}

func (c *funcContext) switchStmt(s *ast.SwitchStmt) {
	if s.Init != nil {
		c.walkStmt(s.Init)
	}
	before := cloneVals(c.vals)
	var states []map[types.Object]valueState
	hasDefault := false
	for _, item := range s.Body.List {
		cc, ok := item.(*ast.CaseClause)
		if !ok {
			continue
		}
		if cc.List == nil {
			hasDefault = true
		}
		c.vals = cloneVals(before)
		for _, stmt := range cc.Body {
			c.walkStmt(stmt)
		}
		states = append(states, c.vals)
	}
	c.vals = mergeClauseStates(before, states, !hasDefault)
}

func (c *funcContext) typeSwitchStmt(s *ast.TypeSwitchStmt) {
	if s.Init != nil {
		c.walkStmt(s.Init)
	}
	before := cloneVals(c.vals)
	var states []map[types.Object]valueState
	hasDefault := false
	for _, item := range s.Body.List {
		cc, ok := item.(*ast.CaseClause)
		if !ok {
			continue
		}
		if cc.List == nil {
			hasDefault = true
		}
		c.vals = cloneVals(before)
		for _, stmt := range cc.Body {
			c.walkStmt(stmt)
		}
		states = append(states, c.vals)
	}
	c.vals = mergeClauseStates(before, states, !hasDefault)
}

func (c *funcContext) selectStmt(s *ast.SelectStmt) {
	before := cloneVals(c.vals)
	var states []map[types.Object]valueState
	hasDefault := false
	for _, item := range s.Body.List {
		cc, ok := item.(*ast.CommClause)
		if !ok {
			continue
		}
		if cc.Comm == nil {
			hasDefault = true
		}
		c.vals = cloneVals(before)
		for _, stmt := range cc.Body {
			c.walkStmt(stmt)
		}
		states = append(states, c.vals)
	}
	c.vals = mergeClauseStates(before, states, !hasDefault)
}

func mergeClauseStates(before map[types.Object]valueState, states []map[types.Object]valueState, includeBefore bool) map[types.Object]valueState {
	merged := map[types.Object]valueState{}
	if includeBefore {
		merged = cloneVals(before)
	}
	for _, state := range states {
		merged = mergeVals(merged, state)
	}
	return merged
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
