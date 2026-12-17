package g23

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func parseFile(t *testing.T, name, src string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	return fset, f
}

func runSource(t *testing.T, name, src string) []analysis.Diagnostic {
	t.Helper()
	fset, f := parseFile(t, name, src)
	var out []analysis.Diagnostic
	pass := &analysis.Pass{
		Analyzer: Analyzer, Fset: fset, Files: []*ast.File{f},
		Report: func(d analysis.Diagnostic) { out = append(out, d) },
	}
	if _, err := run(pass); err != nil {
		t.Fatal(err)
	}
	return out
}

func checkedPass(t *testing.T, src string) (*analysis.Pass, *ast.File) {
	t.Helper()
	fset, f := parseFile(t, "p.go", src)
	info := &types.Info{
		Uses:  map[*ast.Ident]types.Object{},
		Defs:  map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	conf := types.Config{}
	if _, err := conf.Check("p", fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	return &analysis.Pass{Fset: fset, Files: []*ast.File{f}, TypesInfo: info}, f
}

func firstCall(f *ast.File) *ast.CallExpr {
	var out *ast.CallExpr
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && out == nil {
			out = c
		}
		return true
	})
	return out
}

func TestIsInitVariants(t *testing.T) {
	cases := []struct {
		name string
		fn   string
		recv bool
		want bool
	}{
		{"init", "init", false, true},
		{"method init", "init", true, false},
		{"other", "main", false, false},
	}
	for _, c := range cases {
		fd := &ast.FuncDecl{Name: ast.NewIdent(c.fn)}
		if c.recv {
			fd.Recv = &ast.FieldList{}
		}
		if got := isInit(fd); got != c.want {
			t.Errorf("%s: isInit = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestIsBuiltinSyntactic(t *testing.T) {
	pass := &analysis.Pass{}
	cases := []struct {
		name string
		expr ast.Expr
		want bool
	}{
		{"append", ast.NewIdent("append"), true},
		{"len", ast.NewIdent("len"), true},
		{"paren append", &ast.ParenExpr{X: ast.NewIdent("append")}, true},
		{"other", ast.NewIdent("other"), false},
		{"selector", &ast.SelectorExpr{X: ast.NewIdent("x"), Sel: ast.NewIdent("append")}, false},
	}
	for _, c := range cases {
		if got := isBuiltin(pass, c.expr); got != c.want {
			t.Errorf("%s: isBuiltin = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestIsBuiltinWithTypes(t *testing.T) {
	builtinPass, builtinFile := checkedPass(t, "package p\nfunc f() { _ = append([]int{}, 1) }\n")
	if !isBuiltin(builtinPass, firstCall(builtinFile).Fun) {
		t.Fatal("builtin append should be allowed")
	}
	panicPass, panicFile := checkedPass(t, "package p\nfunc f() { panic(\"x\") }\n")
	if isBuiltin(panicPass, firstCall(panicFile).Fun) {
		t.Fatal("builtin panic is not a registration builtin")
	}
	shadowPass, shadowFile := checkedPass(t, "package p\nfunc append() {}\nfunc f() { append() }\n")
	call := firstCall(shadowFile)
	if call == nil || isBuiltin(shadowPass, call.Fun) {
		t.Fatal("shadowed append must not be a builtin")
	}
	plainPass, plainFile := checkedPass(t, "package p\nfunc g() {}\nfunc f() { g() }\n")
	if isBuiltin(plainPass, firstCall(plainFile).Fun) {
		t.Fatal("plain function is not a builtin")
	}
	empty := &analysis.Pass{TypesInfo: &types.Info{Uses: map[*ast.Ident]types.Object{}}}
	if !isBuiltin(empty, ast.NewIdent("append")) {
		t.Fatal("unknown identifier falls back to syntax")
	}
}

func TestIsConversion(t *testing.T) {
	if isConversion(&analysis.Pass{}, ast.NewIdent("T")) {
		t.Fatal("nil TypesInfo has no conversions")
	}
	pass, f := checkedPass(t, "package p\ntype T int\nfunc f() { _ = T(1) }\n")
	if !isConversion(pass, firstCall(f).Fun) {
		t.Fatal("T(1) is a conversion")
	}
	expr := ast.NewIdent("v")
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{expr: {}}}
	if isConversion(&analysis.Pass{TypesInfo: info}, expr) {
		t.Fatal("value expression is not a conversion")
	}
}

func TestCallNameVariants(t *testing.T) {
	id := ast.NewIdent("Register")
	sel := &ast.SelectorExpr{X: ast.NewIdent("x"), Sel: ast.NewIdent("MustRegister")}
	cases := []struct {
		expr ast.Expr
		want string
		ok   bool
	}{
		{id, "Register", true},
		{sel, "MustRegister", true},
		{&ast.ParenExpr{X: id}, "Register", true},
		{&ast.IndexExpr{X: id}, "Register", true},
		{&ast.IndexListExpr{X: id}, "Register", true},
		{&ast.BasicLit{Kind: token.STRING, Value: `"x"`}, "", false},
	}
	for _, c := range cases {
		got, ok := callName(c.expr)
		if got != c.want || ok != c.ok {
			t.Errorf("callName(%T) = %q, %v; want %q, %v", c.expr, got, ok, c.want, c.ok)
		}
	}
}

func TestIsRegistration(t *testing.T) {
	for name, want := range map[string]bool{
		"Register":     true,
		"MustRegister": true,
		"registerAll":  true,
		"work":         false,
		"":             false,
	} {
		if got := isRegistration(name); got != want {
			t.Errorf("isRegistration(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestRunSourceDiagnostics(t *testing.T) {
	diags := runSource(t, "p.go", `package p
type T struct{}
var x = 1
func (T) init() { work() }
func init() {
	RegisterThing("a")
	_ = append([]int{}, 1)
	_ = len([]int{})
	work()
	//tops:ack G-23 startup wiring already reviewed here
	work()
	go func() { work() }()
	work() //tops:ack G-23 inline rationale three words
}
func work() {}
`)
	if len(diags) != 2 {
		t.Fatalf("diagnostics = %d, want 2: %+v", len(diags), diags)
	}
	if diags[0].Message != diagCall || diags[1].Message != diagGo {
		t.Fatalf("messages = %q, %q", diags[0].Message, diags[1].Message)
	}
}

func TestRunSkipsTestsAndBodylessInit(t *testing.T) {
	if diags := runSource(t, "p_test.go", "package p\nfunc init() { work() }\nfunc work() {}\n"); len(diags) != 0 {
		t.Fatalf("test file diagnostics = %d, want 0", len(diags))
	}
	if diags := runSource(t, "p.go", "package p\nfunc init()\n"); len(diags) != 0 {
		t.Fatalf("bodyless init diagnostics = %d, want 0", len(diags))
	}
	generated := "// Code generated by a tool. DO NOT EDIT.\n\npackage p\nfunc init() { work() }\nfunc work() {}\n"
	if diags := runSource(t, "p.go", generated); len(diags) != 0 {
		t.Fatalf("generated file diagnostics = %d, want 0", len(diags))
	}
}

func TestAckMatching(t *testing.T) {
	if !isG23Ack("//tops:ack G-23 registration reviewed and approved") {
		t.Fatal("valid G-23 ack")
	}
	if isG23Ack("//tops:ack G-22 three valid words") {
		t.Fatal("wrong law")
	}
	if isG23Ack("//tops:ack G-23 two words") {
		t.Fatal("short reason")
	}
	if isG23Ack("// ordinary comment three words") {
		t.Fatal("ordinary comment")
	}
}

func TestHasAckLines(t *testing.T) {
	fset, f := parseFile(t, "p.go", `package p
func init() {
	work() //tops:ack G-23 same line rationale
	//tops:ack G-23 preceding line rationale
	work()
	//tops:ack G-23 too far above rationale
	x := 1
	work()
	_ = x
	work()
	//tops:ack G-23 too far below rationale
}
func work() {}
`)
	var got []bool
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "work" {
			got = append(got, hasAck(&analysis.Pass{Fset: fset}, f, call.Pos()))
		}
		return true
	})
	want := []bool{true, true, false, false}
	if len(got) != len(want) {
		t.Fatalf("work calls = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ack results = %v, want %v", got, want)
		}
	}
}
