package g45

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func typecheckSnippet(t *testing.T, src string) (*token.FileSet, *ast.File, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Scopes:     map[ast.Node]*types.Scope{},
	}
	conf := types.Config{}
	if _, err := conf.Check("example.com/x", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	return fset, file, info
}

func runSnippet(t *testing.T, src string) int {
	t.Helper()
	fset, file, info := typecheckSnippet(t, src)
	count := 0
	pass := &analysis.Pass{
		Analyzer:  Analyzer,
		Fset:      fset,
		Files:     []*ast.File{file},
		TypesInfo: info,
		Report:    func(analysis.Diagnostic) { count++ },
	}
	if _, err := Analyzer.Run(pass); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestRunComplexBranches(t *testing.T) {
	const src = `package p

type T struct{}
func (*T) Error() string { return "T" }

type val int
func (val) Error() string { return "v" }

type namedErr interface{ Error() string }

func pair() (*T, *T) { return &T{}, &T{} }
func mk() *T { return &T{} }

func goodWrapNonNil() error { e := &T{}; return error(e) }
func goodErrorNilConvert() error { return error(nil) }
func goodIfaceValueErr() error { var err error = val(0); return err }
func goodNamed() namedErr { return nil }
func goodNaked() (err error) { return }
func goodMulti() (int, error) { return 1, nil }
func goodCall() error { var e error = mk(); return e }
func goodFuncLit() func() error { return func() error { e := &T{}; return e } }
func goodDeclMulti() error { var a, b = pair(); _ = b; return a }
func goodAssignMulti() error { a, b := pair(); a, b = pair(); _ = b; return a }
func goodLabeled() error {
	var e *T
	e = &T{}
L:
	for {
		break L
	}
	return e
}
func goodDeclNonVar() error {
	type local int
	var e *T
	e = &T{}
	return e
}
func goodIfInit(cond bool) error {
	var e *T
	if c := cond; c {
		e = &T{}
	} else {
		e = new(T)
	}
	return e
}
func goodForPost() error {
	var e *T
	e = &T{}
	for i := 0; i < 1; i++ {
		_ = i
	}
	return e
}
func goodTypeSwitchDefault(v any) error {
	var e *T
	switch v.(type) {
	case int:
		e = &T{}
	default:
		e = new(T)
	}
	return e
}
func goodSelectDefault(ch <-chan int) error {
	var e *T
	select {
	case <-ch:
		e = &T{}
	default:
		e = new(T)
	}
	return e
}
`
	if got := runSnippet(t, src); got != 0 {
		t.Fatalf("complex TN snippet produced %d findings, want 0", got)
	}
}

func TestInterfaceConversionLocalTypedNil(t *testing.T) {
	const src = `package p

type T struct{}
func (*T) Error() string { return "T" }

func bad() error {
	var e *T
	return error(e)
}
`
	if got := runSnippet(t, src); got != 1 {
		t.Fatalf("interface conversion local produced %d findings, want 1", got)
	}
}

func TestNilableAndInterfaceTypes(t *testing.T) {
	if isNilableType(nil) {
		t.Fatal("nil type reported nilable")
	}
	if isNilableType(types.Typ[types.Int]) {
		t.Fatal("int reported nilable")
	}
	if !isNilableType(types.Typ[types.UnsafePointer]) {
		t.Fatal("unsafe.Pointer not reported nilable")
	}
	if !isNilableType(types.NewPointer(types.Typ[types.Int])) {
		t.Fatal("pointer not reported nilable")
	}
	if !isNilableType(types.NewSlice(types.Typ[types.Int])) {
		t.Fatal("slice not reported nilable")
	}
	if !isNilableType(types.NewMap(types.Typ[types.String], types.Typ[types.Int])) {
		t.Fatal("map not reported nilable")
	}
	if !isNilableType(types.NewChan(types.SendRecv, types.Typ[types.Int])) {
		t.Fatal("chan not reported nilable")
	}
	if !isNilableType(types.NewSignatureType(nil, nil, nil, nil, nil, false)) {
		t.Fatal("func not reported nilable")
	}
	if isNilableType(types.NewStruct(nil, nil)) {
		t.Fatal("struct reported nilable")
	}

	if isInterfaceType(nil) || isInterfaceType(types.Typ[types.Int]) {
		t.Fatal("non-interface reported interface")
	}
	errorType := types.Universe.Lookup("error").Type()
	if !isInterfaceType(errorType) {
		t.Fatal("error not reported interface")
	}
	if isErrorInterface(nil, errorType) || isErrorInterface(types.Typ[types.Int], errorType) {
		t.Fatal("non-error reported error interface")
	}
	if !isErrorInterface(errorType, errorType) {
		t.Fatal("error not identical to itself")
	}
	pkg := types.NewPackage("example.com/x", "x")
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "MyErr", nil), errorType.Underlying(), nil)
	if !isErrorInterface(named, errorType) {
		t.Fatal("named identical interface not recognized")
	}
}

func TestNilLiteralAndStates(t *testing.T) {
	if isNilLiteral(nil, ast.NewIdent("nil")) {
		t.Fatal("nil info recognized nil literal")
	}
	if isNilLiteral(nil, nil) {
		t.Fatal("nil expr recognized nil literal")
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	nilID := ast.NewIdent("nil")
	if !isNilLiteral(info, nilID) {
		t.Fatal("unresolved nil ident not recognized")
	}
	other := ast.NewIdent("other")
	if isNilLiteral(info, other) {
		t.Fatal("non-nil ident recognized nil literal")
	}
	if isNilLiteral(info, &ast.BasicLit{}) {
		t.Fatal("literal recognized nil literal")
	}
	shadowed := ast.NewIdent("nil")
	info.Uses[shadowed] = types.NewVar(token.NoPos, nil, "nil", types.Typ[types.Int])
	if isNilLiteral(info, shadowed) {
		t.Fatal("shadowed nil recognized nil literal")
	}

	errorType := types.Universe.Lookup("error").Type()
	c := &funcContext{info: info, errorType: errorType, vals: map[types.Object]valueState{}}
	if got := c.zeroState(nil); got != stateUnknown {
		t.Fatalf("zeroState(nil) = %v", got)
	}
	if got := c.zeroState(errorType); got != stateNil {
		t.Fatalf("zeroState(error) = %v", got)
	}
	if got := c.zeroState(types.Typ[types.Int]); got != stateUnknown {
		t.Fatalf("zeroState(int) = %v", got)
	}
	if got := mergeState(stateNonNil, stateNonNil); got != stateNonNil {
		t.Fatalf("merge same = %v", got)
	}
	if got := mergeState(stateTypedNil, stateNonNil); got != stateTypedNil {
		t.Fatalf("merge typednil = %v", got)
	}
	if got := mergeState(stateNil, stateUnknown); got != stateUnknown {
		t.Fatalf("merge differing = %v", got)
	}
	errObj := types.NewVar(token.NoPos, nil, "err", errorType)
	a := map[types.Object]valueState{errObj: stateNil}
	obj := types.NewVar(token.NoPos, nil, "v", types.Typ[types.Int])
	b := map[types.Object]valueState{obj: stateNonNil}
	merged := mergeVals(a, b)
	if merged[errObj] != stateNil || merged[obj] != stateNonNil {
		t.Fatalf("mergeVals = %v", merged)
	}
	id, ok := unparen(&ast.ParenExpr{X: &ast.ParenExpr{X: ast.NewIdent("x")}}).(*ast.Ident)
	if !ok || id.Name != "x" {
		t.Fatal("unparen did not unwrap nested parens")
	}
}

func TestConversionAndRHSHelpers(t *testing.T) {
	errorType := types.Universe.Lookup("error").Type()
	const src = `package p

type T struct{}
func (*T) Error() string { return "T" }

func g() error {
	var e *T
	_ = (*T)(nil)
	_ = (*T)(&T{})
	_ = int(0)
	_ = (*int)(nil)
	_ = error((*T)(nil))
	_ = e
	return nil
}
`
	_, file, info := typecheckSnippet(t, src)
	c := &funcContext{info: info, errorType: errorType, vals: map[types.Object]valueState{}}
	var calls []*ast.CallExpr
	ast.Inspect(file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			calls = append(calls, call)
		}
		return true
	})
	// calls: (*T)(nil), (*T)(&T{}), int(0), (*int)(nil), (*T)(nil) inner, error(...)
	if len(calls) < 6 {
		t.Fatalf("snippet calls = %d, want at least 6", len(calls))
	}
	if !c.isTypedNilConversion(calls[0]) {
		t.Fatal("typed-nil error cast not recognized")
	}
	if c.isTypedNilConversion(calls[1]) {
		t.Fatal("non-nil conversion recognized")
	}
	if c.isTypedNilConversion(calls[2]) {
		t.Fatal("value conversion recognized")
	}
	if c.isTypedNilConversion(calls[3]) {
		t.Fatal("non-error pointer cast recognized")
	}
	if c.isTypedNilConversion(calls[4]) {
		t.Fatal("interface conversion recognized as concrete typed-nil")
	}
	if !c.isTypedNilConversion(calls[5]) {
		t.Fatal("inner concrete cast not recognized")
	}
	if c.isTypedNilConversion(ast.NewIdent("x")) {
		t.Fatal("non-call reported typed-nil conversion")
	}
	nonTypeCall := &ast.CallExpr{Fun: ast.NewIdent("f"), Args: []ast.Expr{ast.NewIdent("nil")}}
	if c.isTypedNilConversion(nonTypeCall) {
		t.Fatal("function call reported typed-nil conversion")
	}
	twoArgs := &ast.CallExpr{Fun: calls[0].Fun, Args: []ast.Expr{ast.NewIdent("nil"), ast.NewIdent("nil")}}
	if c.isTypedNilConversion(twoArgs) {
		t.Fatal("two-arg conversion reported typed-nil")
	}
	noTarget := &ast.CallExpr{Fun: calls[0].Fun, Args: calls[0].Args}
	if c.isTypedNilConversion(noTarget) {
		t.Fatal("missing target type reported typed-nil")
	}
	ptrType := types.NewPointer(types.Typ[types.Int])
	ptrErr := c.info.TypeOf(calls[0])
	if !c.isNilableConcreteError(ptrErr) {
		t.Fatal("nilable pointer error not recognized")
	}
	if c.isNilableConcreteError(nil) || c.isNilableConcreteError(errorType) || c.isNilableConcreteError(ptrType) {
		t.Fatal("non-nilable-concrete-error accepted")
	}
	if !operandIsNonNilableValue(types.Typ[types.Int]) {
		t.Fatal("value type not non-nilable")
	}
	if operandIsNonNilableValue(nil) || operandIsNonNilableValue(ptrErr) || operandIsNonNilableValue(errorType) {
		t.Fatal("nilable/interface type reported non-nilable value")
	}
	if got := c.nilInterfaceConversionState(calls[0]); got != stateTypedNil {
		t.Fatalf("typed-nil interface conversion state = %v", got)
	}
	if got := c.nilInterfaceConversionState(calls[4]); got != stateNil {
		t.Fatalf("nil interface conversion state = %v", got)
	}

	if got := c.concreteRHSState(&ast.BasicLit{Kind: token.INT, Value: "1"}); got != stateUnknown {
		t.Fatalf("unrecognized concrete RHS = %v", got)
	}
	if got := c.concreteRHSState(&ast.UnaryExpr{Op: token.SUB, X: ast.NewIdent("x")}); got != stateUnknown {
		t.Fatalf("unary non-address RHS = %v", got)
	}
	if got := c.concreteRHSState(&ast.UnaryExpr{Op: token.AND, X: &ast.CompositeLit{}}); got != stateNonNil {
		t.Fatalf("address RHS = %v", got)
	}
	if got := c.concreteRHSState(&ast.CompositeLit{}); got != stateNonNil {
		t.Fatalf("composite RHS = %v", got)
	}
	if got := c.concreteRHSState(&ast.CallExpr{}); got != stateNonNil {
		t.Fatalf("call RHS = %v", got)
	}
	if got := c.concreteRHSState(&ast.SelectorExpr{}); got != stateNonNil {
		t.Fatalf("selector RHS = %v", got)
	}
	unknownID := ast.NewIdent("unknown")
	if got := c.concreteRHSState(unknownID); got != stateUnknown {
		t.Fatalf("unknown ident RHS = %v", got)
	}
	obj := types.NewVar(token.NoPos, nil, "e", types.Typ[types.Int])
	id := ast.NewIdent("e")
	info.Uses[id] = obj
	if got := c.concreteRHSState(id); got != stateNonNil {
		t.Fatalf("untracked local RHS = %v", got)
	}
	c.vals[obj] = stateTypedNil
	if got := c.concreteRHSState(id); got != stateTypedNil {
		t.Fatalf("tracked local RHS = %v", got)
	}

	if got := c.interfaceIdentState(ast.NewIdent("x")); got != stateUnknown {
		t.Fatalf("non-ident interface = %v", got)
	}
	if got := c.interfaceIdentState(id); got != stateTypedNil {
		t.Fatalf("tracked interface ident = %v", got)
	}
	if got := c.zeroState(ptrType); got != stateUnknown {
		t.Fatalf("zeroState(non-error pointer) = %v", got)
	}
	if got := c.stateForAssignment(nil, &ast.BasicLit{}); got != stateUnknown {
		t.Fatalf("nil target state = %v", got)
	}
}
