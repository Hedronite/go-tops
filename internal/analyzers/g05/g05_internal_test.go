package g05

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func TestIsUnbufferedMake(t *testing.T) {
	const src = `package p

const zero = 0

func f(n int) {
	_ = make(chan int)
	_ = make(chan int, 0)
	_ = make(chan int, zero)
	_ = make(chan int, 1-1)
	_ = make(chan int, 1)
	_ = make(chan int, n)
	_ = make([]int, 0)
	_ = new(int)
}
`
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
	var calls []*ast.CallExpr
	ast.Inspect(file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			calls = append(calls, call)
		}
		return true
	})
	if len(calls) != 8 {
		t.Fatalf("snippet has %d calls, want 8", len(calls))
	}
	want := []bool{true, true, true, true, false, false, false, false}
	for i, call := range calls {
		if got := isUnbufferedMake(info, call); got != want[i] {
			t.Errorf("call %d = %v, want %v", i, got, want[i])
		}
	}
	call := calls[0]
	if isUnbufferedMake(nil, call) {
		t.Error("nil info reported unbuffered")
	}
	if isUnbufferedMake(info, nil) {
		t.Error("nil call reported unbuffered")
	}
	selectorFun := &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("x"), Sel: ast.NewIdent("make")}, Args: call.Args}
	if isUnbufferedMake(info, selectorFun) {
		t.Error("selector fun reported unbuffered")
	}
	nonBuiltin := &ast.CallExpr{Fun: ast.NewIdent("pair"), Args: call.Args}
	if isUnbufferedMake(info, nonBuiltin) {
		t.Error("non-builtin reported unbuffered")
	}
	threeArgs := &ast.CallExpr{Fun: call.Fun, Args: []ast.Expr{call.Args[0], call.Args[0], call.Args[0]}}
	if isUnbufferedMake(info, threeArgs) {
		t.Error("three args reported unbuffered")
	}

	makeID := ast.NewIdent("make")
	makeInfo := &types.Info{
		Uses:  map[*ast.Ident]types.Object{makeID: types.Universe.Lookup("make")},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	if isUnbufferedMake(makeInfo, &ast.CallExpr{Fun: makeID}) {
		t.Error("make with no args reported unbuffered")
	}
	chanArg := ast.NewIdent("chanArg")
	makeInfo.Types[chanArg] = types.TypeAndValue{Type: types.NewChan(types.SendRecv, types.Typ[types.Int])}
	missingCap := ast.NewIdent("missingCap")
	if isUnbufferedMake(makeInfo, &ast.CallExpr{Fun: makeID, Args: []ast.Expr{chanArg, missingCap}}) {
		t.Error("missing cap type info reported unbuffered")
	}
	noType := ast.NewIdent("noType")
	noTypeInfo := &types.Info{
		Uses:  map[*ast.Ident]types.Object{makeID: types.Universe.Lookup("make")},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	if isUnbufferedMake(noTypeInfo, &ast.CallExpr{Fun: makeID, Args: []ast.Expr{noType}}) {
		t.Error("make of untyped arg reported unbuffered")
	}
}

func TestStructType(t *testing.T) {
	st := types.NewStruct(nil, nil)
	if got, ok := structType(st); !ok || got != st {
		t.Fatalf("structType(struct) = %v, %v", got, ok)
	}
	if got, ok := structType(types.NewPointer(st)); !ok || got != st {
		t.Fatalf("structType(pointer) = %v, %v", got, ok)
	}
	pkg := types.NewPackage("example.com/x", "x")
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "S", nil), st, nil)
	if got, ok := structType(named); !ok || got != st {
		t.Fatalf("structType(named) = %v, %v", got, ok)
	}
	if _, ok := structType(types.Typ[types.Int]); ok {
		t.Fatal("structType(int) reported struct")
	}
	if _, ok := structType(nil); ok {
		t.Fatal("structType(nil) reported struct")
	}
}

func TestCompositeField(t *testing.T) {
	chanType := types.NewChan(types.SendRecv, types.Typ[types.Int])
	field := types.NewVar(token.NoPos, types.NewPackage("example.com/x", "x"), "ch", chanType)
	st := types.NewStruct([]*types.Var{field}, []string{""})
	value := ast.NewIdent("v")
	keyed := &ast.KeyValueExpr{Key: ast.NewIdent("ch"), Value: value}
	if got, gotValue := compositeField(st, 0, keyed); got != field || gotValue != value {
		t.Fatalf("keyed field = %v, %v", got, gotValue)
	}
	badKey := &ast.KeyValueExpr{Key: ast.NewIdent("missing"), Value: value}
	if got, _ := compositeField(st, 0, badKey); got != nil {
		t.Fatal("missing keyed field resolved")
	}
	nonIdent := &ast.KeyValueExpr{Key: &ast.BasicLit{Kind: token.INT, Value: "0"}, Value: value}
	if got, _ := compositeField(st, 0, nonIdent); got != nil {
		t.Fatal("non-ident keyed field resolved")
	}
	if got, gotValue := compositeField(st, 0, value); got != field || gotValue != value {
		t.Fatalf("unkeyed field = %v, %v", got, gotValue)
	}
	if got, _ := compositeField(st, 1, value); got != nil {
		t.Fatal("out-of-range unkeyed field resolved")
	}
}

func TestParamBindingsShortArgs(t *testing.T) {
	paramName := ast.NewIdent("ch")
	obj := types.NewVar(token.NoPos, types.NewPackage("example.com/x", "x"), "ch", types.NewChan(types.SendRecv, types.Typ[types.Int]))
	pass := &analysis.Pass{TypesInfo: &types.Info{Defs: map[*ast.Ident]types.Object{paramName: obj}}}
	tr := &tracker{pass: pass, assigns: map[types.Object][]ast.Expr{}, unbuffered: map[types.Object]bool{}}
	lit := &ast.FuncLit{Type: &ast.FuncType{Params: &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{paramName}}}}}}
	if got := tr.paramBindings(lit, nil); len(got) != 0 {
		t.Fatalf("paramBindings with no args = %v, want empty", got)
	}
	if got := tr.paramBindings(nil, nil); len(got) != 0 {
		t.Fatalf("paramBindings(nil) = %v, want empty", got)
	}
}

func TestDoneGuards(t *testing.T) {
	doneCall := &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("ctx"), Sel: ast.NewIdent("Done")}}
	if !isDoneChan(doneCall) {
		t.Fatal("ctx.Done() not recognized as done channel")
	}
	if isDoneChan(&ast.CallExpr{Fun: ast.NewIdent("f")}) {
		t.Fatal("plain call recognized as done channel")
	}
	if isDoneChan(&ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("ctx"), Sel: ast.NewIdent("Err")}}) {
		t.Fatal("non-Done call recognized as done channel")
	}
	if !isDoneChan(ast.NewIdent("done")) || !isDoneChan(ast.NewIdent("shutdown")) {
		t.Fatal("named done channel not recognized")
	}
	if isDoneChan(ast.NewIdent("other")) {
		t.Fatal("unrelated ident recognized as done channel")
	}
	if !isDoneChan(&ast.SelectorExpr{X: ast.NewIdent("h"), Sel: ast.NewIdent("stop")}) {
		t.Fatal("field done channel not recognized")
	}
	if isDoneChan(&ast.SelectorExpr{X: ast.NewIdent("h"), Sel: ast.NewIdent("other")}) {
		t.Fatal("unrelated field recognized as done channel")
	}
	if isDoneChan(&ast.BasicLit{Kind: token.INT, Value: "0"}) {
		t.Fatal("literal recognized as done channel")
	}

	doneRecv := &ast.UnaryExpr{Op: token.ARROW, X: ast.NewIdent("done")}
	if !isDoneRecv(doneRecv) {
		t.Fatal("done receive not recognized")
	}
	if isDoneRecv(ast.NewIdent("done")) {
		t.Fatal("non-receive recognized as receive")
	}
	if isDoneRecv(&ast.UnaryExpr{Op: token.SUB, X: ast.NewIdent("done")}) {
		t.Fatal("negation recognized as receive")
	}
	if !isDoneComm(&ast.ExprStmt{X: doneRecv}) {
		t.Fatal("expression-statement done receive not recognized")
	}
	if !isDoneComm(&ast.AssignStmt{Rhs: []ast.Expr{doneRecv}}) {
		t.Fatal("assignment done receive not recognized")
	}
	if isDoneComm(&ast.SendStmt{}) {
		t.Fatal("send comm recognized as done receive")
	}

	withDefault := &ast.SelectStmt{Body: &ast.BlockStmt{List: []ast.Stmt{
		&ast.CommClause{Comm: &ast.SendStmt{Chan: ast.NewIdent("ch")}},
		&ast.CommClause{},
	}}}
	if !selectHasGuard(withDefault) {
		t.Fatal("select with default not guarded")
	}
	withDone := &ast.SelectStmt{Body: &ast.BlockStmt{List: []ast.Stmt{
		&ast.CommClause{Comm: &ast.ExprStmt{X: doneRecv}},
	}}}
	if !selectHasGuard(withDone) {
		t.Fatal("select with done receive not guarded")
	}
	unguarded := &ast.SelectStmt{Body: &ast.BlockStmt{List: []ast.Stmt{
		&ast.CommClause{Comm: &ast.SendStmt{Chan: ast.NewIdent("ch")}},
	}}}
	if selectHasGuard(unguarded) {
		t.Fatal("select without default or done receive reported guarded")
	}

	send := &ast.SendStmt{Chan: ast.NewIdent("ch")}
	if selectGuarded(map[ast.Node]ast.Node{}, send) {
		t.Fatal("send with no parents reported guarded")
	}
	cc := &ast.CommClause{Comm: send}
	guardedParents := map[ast.Node]ast.Node{
		send:          cc,
		cc:            withDone.Body,
		withDone.Body: withDone,
	}
	if !selectGuarded(guardedParents, send) {
		t.Fatal("send as guarded select comm not guarded")
	}
	unguardedParents := map[ast.Node]ast.Node{
		send:           cc,
		cc:             unguarded.Body,
		unguarded.Body: unguarded,
	}
	if selectGuarded(unguardedParents, send) {
		t.Fatal("send as unguarded select comm reported guarded")
	}

	bodySend := &ast.SendStmt{Chan: ast.NewIdent("ch")}
	caseClause := &ast.CommClause{Comm: &ast.ExprStmt{X: doneRecv}, Body: []ast.Stmt{bodySend}}
	bodyParents := map[ast.Node]ast.Node{
		bodySend:      caseClause,
		caseClause:    withDone.Body,
		withDone.Body: withDone,
	}
	if selectGuarded(bodyParents, bodySend) {
		t.Fatal("send inside select case body reported guarded")
	}

	otherSend := &ast.SendStmt{Chan: ast.NewIdent("other")}
	mismatched := &ast.CommClause{Comm: otherSend}
	mismatchParents := map[ast.Node]ast.Node{
		send:          mismatched,
		mismatched:    withDone.Body,
		withDone.Body: withDone,
	}
	if selectGuarded(mismatchParents, send) {
		t.Fatal("send not the comm clause reported guarded")
	}

	notBlock := map[ast.Node]ast.Node{send: cc, cc: withDone}
	if selectGuarded(notBlock, send) {
		t.Fatal("comm clause without block parent reported guarded")
	}
	notSelect := map[ast.Node]ast.Node{send: cc, cc: withDone.Body, withDone.Body: &ast.BlockStmt{}}
	if selectGuarded(notSelect, send) {
		t.Fatal("comm clause block without select parent reported guarded")
	}
	notComm := map[ast.Node]ast.Node{send: &ast.BlockStmt{}}
	if selectGuarded(notComm, send) {
		t.Fatal("send whose parent is not a comm clause reported guarded")
	}
}
