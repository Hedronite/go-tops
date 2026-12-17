package g44

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func mustExpr(t *testing.T, src string) ast.Expr {
	t.Helper()
	e, err := parser.ParseExpr(src)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	return e
}

func mustCall(t *testing.T, src string) *ast.CallExpr {
	t.Helper()
	call, ok := mustExpr(t, src).(*ast.CallExpr)
	if !ok {
		t.Fatalf("%q is not a call", src)
	}
	return call
}

func mustSelector(t *testing.T, src string) *ast.SelectorExpr {
	t.Helper()
	sel, ok := mustExpr(t, src).(*ast.SelectorExpr)
	if !ok {
		t.Fatalf("%q is not a selector", src)
	}
	return sel
}

func mustFuncLit(t *testing.T, src string) *ast.FuncLit {
	t.Helper()
	lit, ok := mustExpr(t, src).(*ast.FuncLit)
	if !ok {
		t.Fatalf("%q is not a func literal", src)
	}
	return lit
}

func typedFile(t *testing.T, src string) (*token.FileSet, *ast.File, *types.Info, *analysis.Pass) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Scopes:     map[ast.Node]*types.Scope{},
	}
	pkg, err := (&types.Config{}).Check("p", fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatalf("typecheck: %v", err)
	}
	return fset, f, info, &analysis.Pass{Fset: fset, Files: []*ast.File{f}, TypesInfo: info, Pkg: pkg}
}

func firstFunc(t *testing.T, f *ast.File, name string) *ast.FuncDecl {
	t.Helper()
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name {
			return fd
		}
	}
	t.Fatalf("no func %s", name)
	return nil
}

func TestLaunchTypeMappings(t *testing.T) {
	cases := []struct {
		path, name string
		want       bool
	}{
		{"sync", "WaitGroup", true},
		{"sync", "Mutex", false},
		{"golang.org/x/sync/errgroup", "Group", true},
		{"golang.org/x/sync/errgroup", "WaitGroup", false},
		{"example.com/other", "Group", false},
	}
	for _, c := range cases {
		if got := launchType(c.path, c.name); got != c.want {
			t.Errorf("launchType(%q, %q) = %v, want %v", c.path, c.name, got, c.want)
		}
	}
}

func TestNamedPathNameBranches(t *testing.T) {
	if _, _, ok := namedPathName(nil); ok {
		t.Error("nil type accepted")
	}
	if _, _, ok := namedPathName(types.Typ[types.Int]); ok {
		t.Error("basic type accepted")
	}
	if _, _, ok := namedPathName(types.Universe.Lookup("error").Type()); ok {
		t.Error("universe named type with no package accepted")
	}
	pkg := types.NewPackage("sync", "sync")
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "WaitGroup", nil), types.NewStruct(nil, nil), nil)
	path, name, ok := namedPathName(named)
	if !ok || path != "sync" || name != "WaitGroup" {
		t.Fatalf("named = %q %q %v", path, name, ok)
	}
	path, name, ok = namedPathName(types.NewPointer(named))
	if !ok || path != "sync" || name != "WaitGroup" {
		t.Fatalf("pointer = %q %q %v", path, name, ok)
	}
}

func TestIsLaunchCallBranches(t *testing.T) {
	if sel, ok := isLaunchCall(&analysis.Pass{}, mustCall(t, "l.Go(func(){})")); ok || sel != nil {
		t.Error("nil TypesInfo accepted")
	}
	pass := &analysis.Pass{TypesInfo: &types.Info{}}
	for _, src := range []string{"foo()", "l.Wait()", "l.Go()"} {
		if _, ok := isLaunchCall(pass, mustCall(t, src)); ok {
			t.Errorf("isLaunchCall(%q) accepted", src)
		}
	}
	// A typed WaitGroup receiver resolves through namedPathName.
	call := mustCall(t, "wg.Go(func(){})")
	selExpr, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		t.Fatal("fun not selector")
	}
	pkg := types.NewPackage("sync", "sync")
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "WaitGroup", nil), types.NewStruct(nil, nil), nil)
	typed := &analysis.Pass{TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{selExpr.X: {Type: named}}}}
	if sel, ok := isLaunchCall(typed, call); !ok || sel == nil {
		t.Error("sync.WaitGroup.Go refused")
	}
}

func TestFixedBoundHelpers(t *testing.T) {
	pass := &analysis.Pass{}
	if allFixedBoundLoops(pass, nil, nil) {
		t.Error("no loops must not be bounded")
	}
	if fixedBoundLoop(pass, &ast.Ident{Name: "x"}, nil) {
		t.Error("non-loop bounded")
	}
	if fixedBoundLoop(pass, &ast.ForStmt{}, nil) {
		t.Error("empty for bounded")
	}
	validInit := &ast.AssignStmt{Lhs: []ast.Expr{&ast.Ident{Name: "i"}}, Tok: token.DEFINE}
	if fixedBoundLoop(pass, &ast.ForStmt{Init: validInit}, nil) {
		t.Error("for without cond bounded")
	}
	nonAssignInit := &ast.ExprStmt{}
	if fixedBoundLoop(pass, &ast.ForStmt{Init: nonAssignInit, Cond: mustExpr(t, "i < 4")}, nil) {
		t.Error("for with non-assign init bounded")
	}
	if !fixedBoundLoop(pass, &ast.ForStmt{Init: validInit, Cond: mustExpr(t, "i < 4")}, nil) {
		t.Error("fixed for loop refused")
	}
	if got := loopVarName(nil); got != "" {
		t.Errorf("nil init = %q", got)
	}
	if got := loopVarName(&ast.ExprStmt{}); got != "" {
		t.Errorf("non-assign init = %q", got)
	}
	if got := loopVarName(&ast.AssignStmt{Lhs: []ast.Expr{&ast.Ident{Name: "i"}, &ast.Ident{Name: "j"}}}); got != "" {
		t.Errorf("multi-lhs = %q", got)
	}
	sel := &ast.SelectorExpr{X: &ast.Ident{Name: "x"}, Sel: &ast.Ident{Name: "i"}}
	if got := loopVarName(&ast.AssignStmt{Lhs: []ast.Expr{sel}}); got != "" {
		t.Errorf("non-ident lhs = %q", got)
	}
	if got := loopVarName(&ast.AssignStmt{Lhs: []ast.Expr{&ast.Ident{Name: "i"}}}); got != "i" {
		t.Errorf("ident lhs = %q", got)
	}
	cond := func(src string) bool { return boundCond(pass, mustExpr(t, src), nil, "i") }
	if cond("f()") || cond("i + 4") || cond("i < i") || cond("j < 4") || cond("i < x") {
		t.Error("non-bounded condition accepted")
	}
	if !cond("i < 4") || !cond("4 > i") || !cond("i <= 4") || !cond("i != 4") {
		t.Error("bounded condition refused")
	}
}

func TestMinAndWorkerBoundHelpers(t *testing.T) {
	pass := &analysis.Pass{}
	cases := []struct {
		src  string
		vars map[string]bool
		want bool
	}{
		{"min(2, len(xs))", nil, true},
		{"min(runtime.NumCPU(), len(xs))", nil, true},
		{"min(n, len(xs))", map[string]bool{"n": true}, true},
		{"min(cfg.Workers, len(xs))", nil, true},
		{"min(len(xs), len(ys))", nil, false},
		{"min(4)", nil, false},
		{"add(4, 2)", nil, false},
	}
	for _, c := range cases {
		call := mustCall(t, c.src)
		if got := isMinWorkerBound(pass, call, c.vars); got != c.want {
			t.Errorf("isMinWorkerBound(%q) = %v, want %v", c.src, got, c.want)
		}
	}
	if !isWorkerConfigCap(mustExpr(t, "cfg.Workers")) || isWorkerConfigCap(mustExpr(t, "x")) {
		t.Error("isWorkerConfigCap")
	}
	for name, want := range map[string]bool{"workers": true, "maxConcurrency": true, "parallelism": true, "limit": true, "poolSize": true, "size": false} {
		if got := workerLimitName(name); got != want {
			t.Errorf("workerLimitName(%q) = %v, want %v", name, got, want)
		}
	}
	if !isBuiltinMin(pass, &ast.Ident{Name: "min"}) || isBuiltinMin(pass, &ast.Ident{Name: "max"}) || isBuiltinMin(pass, mustExpr(t, "p.min")) {
		t.Error("isBuiltinMin fallback")
	}
	if obj := types.Universe.Lookup("min"); obj != nil {
		id := &ast.Ident{Name: "min"}
		typed := &analysis.Pass{TypesInfo: &types.Info{Uses: map[*ast.Ident]types.Object{id: obj}}}
		if !isBuiltinMin(typed, id) {
			t.Error("typed builtin min refused")
		}
		id2 := &ast.Ident{Name: "min"}
		typed.TypesInfo.Uses[id2] = types.NewVar(token.NoPos, nil, "min", types.Typ[types.Int])
		if isBuiltinMin(typed, id2) {
			t.Error("shadowed min accepted")
		}
	}
}

func TestRuntimeBoundCallAndConstants(t *testing.T) {
	if !isRuntimeBoundCall(&analysis.Pass{}, mustCall(t, "runtime.NumCPU()")) {
		t.Error("syntactic runtime.NumCPU refused")
	}
	if !isRuntimeBoundCall(&analysis.Pass{}, mustCall(t, "(runtime).GOMAXPROCS(0)")) {
		t.Error("syntactic runtime.GOMAXPROCS refused")
	}
	for _, src := range []string{"other.NumCPU()", "runtime.Sleep(1)", "f()", "get().NumCPU()"} {
		if isRuntimeBoundCall(&analysis.Pass{}, mustCall(t, src)) {
			t.Errorf("%q accepted", src)
		}
	}
	call := mustCall(t, "runtime.NumCPU()")
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		t.Fatal("call fun is not a selector")
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		t.Fatal("selector receiver is not an ident")
	}
	obj := types.NewPkgName(token.NoPos, types.NewPackage("test", "test"), "runtime", types.NewPackage("runtime", "runtime"))
	pass := &analysis.Pass{TypesInfo: &types.Info{Uses: map[*ast.Ident]types.Object{id: obj}}}
	if !isRuntimeBoundCall(pass, call) {
		t.Error("typed runtime package refused")
	}
	other := types.NewPkgName(token.NoPos, types.NewPackage("test", "test"), "other", types.NewPackage("other", "other"))
	pass.TypesInfo.Uses[id] = other
	if isRuntimeBoundCall(pass, call) {
		t.Error("other package accepted")
	}
	pass.TypesInfo.Uses[id] = types.NewVar(token.NoPos, nil, "runtime", types.Typ[types.Int])
	if isRuntimeBoundCall(pass, call) {
		t.Error("shadowed runtime var accepted")
	}
	if !isIntConstant(nil, &ast.BasicLit{Kind: token.INT, Value: "1"}) || isIntConstant(nil, &ast.BasicLit{Kind: token.STRING, Value: `"1"`}) || isIntConstant(nil, &ast.Ident{Name: "x"}) {
		t.Error("isIntConstant fallback")
	}
	_, f, _, p := typedFile(t, "package p\nconst c = 1\nconst s = \"x\"\nvar a = c\nvar b = s\n")
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		vs, ok := gd.Specs[0].(*ast.ValueSpec)
		if !ok || len(vs.Values) == 0 {
			continue
		}
		call := vs.Values[0]
		wantInt := vs.Names[0].Name == "c" || vs.Names[0].Name == "a"
		if got := isIntConstant(p, call); got != wantInt {
			t.Errorf("%s isIntConstant = %v, want %v", vs.Names[0].Name, got, wantInt)
		}
	}
}

func TestBoundVarAndRecordHelpers(t *testing.T) {
	pass := &analysis.Pass{}
	if boundVars(pass, nil) != nil {
		t.Error("nil fn must give nil vars")
	}
	state := map[string]bool{}
	recordParams(&ast.Ident{}, state)
	recordParams(&ast.FuncDecl{Type: &ast.FuncType{}}, state)
	if len(state) != 0 {
		t.Errorf("empty declarations populated %v", state)
	}
	lit := &ast.BasicLit{Kind: token.INT, Value: "1"}
	recordAssign(pass, []ast.Expr{&ast.Ident{Name: "a"}, &ast.Ident{Name: "b"}}, []ast.Expr{lit}, state)
	if len(state) != 0 {
		t.Errorf("mismatched assign populated %v", state)
	}
	recordValueSpec(pass, &ast.ValueSpec{Names: []*ast.Ident{{Name: "a"}, {Name: "b"}}, Values: []ast.Expr{lit}}, state)
	if len(state) != 0 {
		t.Errorf("mismatched value spec populated %v", state)
	}
	recordValueSpec(pass, &ast.ValueSpec{Names: []*ast.Ident{{Name: "a"}}, Values: []ast.Expr{lit}}, state)
	if !state["a"] {
		t.Fatal("value spec not recorded")
	}
	recordBinding(pass, "x", lit, state)
	if !state["x"] {
		t.Error("first binding true")
	}
	recordBinding(pass, "x", &ast.Ident{Name: "y"}, state)
	if state["x"] {
		t.Error("true && false must become false")
	}
	st2 := map[string]bool{"z": false}
	recordBinding(pass, "z", lit, st2)
	if st2["z"] {
		t.Error("false && true must stay false")
	}
	st3 := map[string]bool{"w": true}
	recordBinding(pass, "w", lit, st3)
	if !st3["w"] {
		t.Error("true && true must stay true")
	}
	if funcType(&ast.FuncDecl{Type: &ast.FuncType{}}) == nil {
		t.Error("FuncDecl type missing")
	}
	if funcType(&ast.Ident{Name: "x"}) != nil {
		t.Error("non-function funcType")
	}
	if ft := funcType(&ast.FuncLit{Type: &ast.FuncType{}}); ft == nil {
		t.Error("FuncLit type missing")
	}
	if !isNestedFuncLit(&ast.Ident{}, &ast.FuncLit{}) {
		t.Error("nested func lit not detected")
	}
	fl := &ast.FuncLit{}
	if isNestedFuncLit(fl, fl) || isNestedFuncLit(fl, &ast.Ident{}) {
		t.Error("root func lit must not be nested")
	}
	if got := trueKeys(map[string]bool{"a": true, "b": false}); len(got) != 1 || !got["a"] {
		t.Errorf("trueKeys = %v", got)
	}
	_, f, _, _ := typedFile(t, "package p\nfunc f(x string) { n := 4; _ = n; f := func() { n = len(x) }; _ = f }\n")
	fn := firstFunc(t, f, "f")
	got := boundVars(pass, fn)
	if !got["n"] || len(got) != 1 {
		t.Errorf("boundVars = %v, want n only (nested func lit skipped)", got)
	}
	_ = boundVars(pass, mustFuncLit(t, "func() { for i := 0; i < 2; i++ {} }"))
}

func TestSemaphoreHelpers(t *testing.T) {
	if loopBody(&ast.Ident{}) != nil {
		t.Error("non-loop has body")
	}
	if loopBody(&ast.ForStmt{Body: &ast.BlockStmt{}}) == nil || loopBody(&ast.RangeStmt{Body: &ast.BlockStmt{}}) == nil {
		t.Error("loop bodies missing")
	}
	pass := &analysis.Pass{}
	if semaphoreBefore(pass, &ast.Ident{}, token.NoPos) {
		t.Error("loop without body")
	}
	if isSemaphoreAcquire(pass, &ast.Ident{}) || isSemaphoreAcquire(pass, &ast.SendStmt{}) || isSemaphoreAcquire(pass, &ast.UnaryExpr{Op: token.ADD}) {
		t.Error("unexpected acquire node")
	}
	if isSemaphoreHelperCall(pass, mustCall(t, "noarg()")) {
		t.Error("nil TypesInfo accepted")
	}
	typedPass := &analysis.Pass{TypesInfo: &types.Info{Uses: map[*ast.Ident]types.Object{}}}
	if isSemaphoreHelperCall(typedPass, mustCall(t, "noarg()")) {
		t.Error("plain call accepted as acquire")
	}
	if !isAcquireMethod(mustSelector(t, "sem.Acquire")) || isAcquireMethod(mustSelector(t, "sem.Release")) {
		t.Error("isAcquireMethod")
	}

	// Typed snippet with sends, receives and a semaphore helper call.
	src := `package p
func f() {
	sem := make(chan struct{}, 1)
	other := make(chan int, 1)
	n := 1
	_ = n
	for {
		sem <- struct{}{}
		other <- n
		func() { sem <- struct{}{} }()
		_ = len(sem)
		<-sem
		<-other
	}
}
`
	fset, f, info, p := typedFile(t, src)
	fn := firstFunc(t, f, "f")
	var forStmt *ast.ForStmt
	var sends []*ast.SendStmt
	var recvs []*ast.UnaryExpr
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ForStmt:
			forStmt = x
		case *ast.SendStmt:
			sends = append(sends, x)
		case *ast.UnaryExpr:
			if x.Op == token.ARROW {
				recvs = append(recvs, x)
			}
		}
		return true
	})
	if forStmt == nil || len(sends) != 3 || len(recvs) < 2 {
		t.Fatalf("fixture nodes: for=%v sends=%d recvs=%d", forStmt != nil, len(sends), len(recvs))
	}
	if !isSemaphoreSend(p, sends[0]) || isSemaphoreSend(p, sends[1]) {
		t.Error("isSemaphoreSend")
	}
	_, af, _, ap := typedFile(t, "package p\nfunc f() { anys := make(chan any, 1); anys <- struct{}{}; _ = anys }\n")
	var mixed *ast.SendStmt
	ast.Inspect(firstFunc(t, af, "f").Body, func(n ast.Node) bool {
		if x, ok := n.(*ast.SendStmt); ok {
			mixed = x
		}
		return true
	})
	if mixed == nil || isSemaphoreSend(ap, mixed) {
		t.Error("send of empty struct to a chan any must not count as a semaphore")
	}
	if !isSemaphoreRecv(p, recvs[0]) || isSemaphoreRecv(p, recvs[1]) {
		t.Error("isSemaphoreRecv")
	}
	if isSemaphoreRecv(p, &ast.UnaryExpr{Op: token.ARROW, X: mustExpr(t, "f()")}) {
		t.Error("call receive accepted")
	}
	if !semaphoreBefore(p, forStmt, sends[0].Pos()+1) {
		t.Error("send before target not recognized")
	}
	if semaphoreBefore(p, forStmt, sends[0].Pos()) {
		t.Error("send at target must not count")
	}
	var sentExpr ast.Expr
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if x, ok := n.(*ast.SendStmt); ok && sentExpr == nil {
			sentExpr = x.Chan
		}
		return true
	})
	if !isChanOfEmptyStruct(p, sentExpr) {
		t.Error("sem chan refused")
	}

	// FuncLit body must stop the semaphore scan; len(sem) is a builtin, not a helper.
	litSrc := `package p
func g() {
	sem := make(chan struct{}, 1)
	for {
		func() { sem <- struct{}{} }()
		_ = sem
	}
}
func h() {
	sem := make(chan struct{}, 1)
	for {
		_ = len(sem)
		_ = sem
	}
}
func m() {
	var a acquireStub
	for {
		a.Acquire()
		_ = a
	}
}
type acquireStub struct{}
func (*acquireStub) Acquire() {}
`
	_, lf, _, lp := typedFile(t, litSrc)
	for name, want := range map[string]bool{"g": false, "h": false, "m": true} {
		fd := firstFunc(t, lf, name)
		var loop *ast.ForStmt
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if x, ok := n.(*ast.ForStmt); ok {
				loop = x
			}
			return true
		})
		if loop == nil {
			t.Fatalf("%s: no loop", name)
		}
		if got := semaphoreBefore(lp, loop, loop.Body.End()); got != want {
			t.Errorf("%s semaphoreBefore = %v, want %v", name, got, want)
		}
	}
	_ = fset
	_ = info
	_ = f

	if isChanOfEmptyStruct(pass, sentExpr) || isChanOfEmptyStruct(&analysis.Pass{TypesInfo: &types.Info{}}, sentExpr) {
		t.Error("nil TypesInfo chan accepted")
	}
	_, ef, _, ep := typedFile(t, "package p\nfunc e(){ _ = struct{}{}; _ = struct{ X int }{}; _ = 1 }\n")
	var exprs []ast.Expr
	ast.Inspect(firstFunc(t, ef, "e").Body, func(n ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok && len(as.Rhs) == 1 {
			exprs = append(exprs, as.Rhs[0])
		}
		return true
	})
	if len(exprs) != 3 {
		t.Fatalf("exprs %d", len(exprs))
	}
	if !isEmptyStructValue(ep, exprs[0]) || isEmptyStructValue(ep, exprs[1]) || isEmptyStructValue(ep, exprs[2]) {
		t.Error("isEmptyStructValue")
	}
	if isEmptyStructValue(pass, exprs[0]) || isEmptyStructValue(&analysis.Pass{TypesInfo: &types.Info{}}, &ast.Ident{Name: "z"}) {
		t.Error("nil type info accepted as empty struct")
	}
	if !isEmptyStructType(types.NewStruct(nil, nil)) || isEmptyStructType(types.NewStruct([]*types.Var{types.NewVar(token.NoPos, nil, "X", types.Typ[types.Int])}, nil)) || isEmptyStructType(types.Typ[types.Int]) {
		t.Error("isEmptyStructType")
	}
}

func TestSetLimitAndSameExprHelpers(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"g", "g", true},
		{"g", "h", false},
		{"g", "s.g", false},
		{"s.g", "s.g", true},
		{"s.g", "s.h", false},
		{"s.g", "t.g", false},
		{"s.g", "g", false},
		{"1", "1", false},
		{"(g)", "g", true},
	}
	for _, c := range cases {
		if got := sameExpr(mustExpr(t, c.a), mustExpr(t, c.b)); got != c.want {
			t.Errorf("sameExpr(%s, %s) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
	pass := &analysis.Pass{}
	if hasSetLimit(pass, nil, &ast.Ident{Name: "g"}, token.NoPos) {
		t.Error("nil fn")
	}
	typedEmpty := &analysis.Pass{TypesInfo: &types.Info{}}
	if hasSetLimit(typedEmpty, nil, &ast.Ident{Name: "g"}, token.NoPos) {
		t.Error("nil fn with type info")
	}
	if hasSetLimit(&analysis.Pass{}, &ast.Ident{}, &ast.Ident{Name: "g"}, token.NoPos) {
		t.Error("nil TypesInfo")
	}
	_, hf, _, hp := typedFile(t, "package p\nfunc f() { var g group; g.SetLimit(2); _ = g }\ntype group struct{}\nfunc (*group) SetLimit(int) {}\n")
	fd := firstFunc(t, hf, "f")
	noInfo := &analysis.Pass{}
	if hasSetLimit(noInfo, fd, mustExpr(t, "g"), fd.Body.End()) {
		t.Error("nil TypesInfo must not scan")
	}
	_ = hp
	call := mustCall(t, "g.SetLimit(2)")
	if isSetLimitCall(pass, &ast.Ident{}, mustExpr(t, "g"), token.NoPos) {
		t.Error("non-call counted")
	}
	if isSetLimitCall(pass, call, mustExpr(t, "g"), call.Pos()) {
		t.Error("SetLimit at the launch position must not count")
	}
	if !isSetLimitCall(pass, call, mustExpr(t, "g"), call.Pos()+1) {
		t.Error("SetLimit before launch not recognized")
	}
	if isSetLimitCall(pass, call, mustExpr(t, "h"), call.Pos()+1) {
		t.Error("SetLimit on another receiver counted")
	}
	if isSetLimitCall(pass, mustExpr(t, "g.Wait()"), mustExpr(t, "g"), token.NoPos) {
		t.Error("non-SetLimit call counted")
	}
}
