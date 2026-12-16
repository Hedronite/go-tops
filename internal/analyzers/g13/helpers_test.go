package g13

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func parseFile(t *testing.T, src string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	return fset, f
}

func TestFunNameVariants(t *testing.T) {
	id := &ast.Ident{Name: "MustCompile"}
	sel := &ast.SelectorExpr{X: &ast.Ident{Name: "regexp"}, Sel: &ast.Ident{Name: "MustParse"}}
	cases := []struct {
		expr ast.Expr
		want string
		ok   bool
	}{
		{id, "MustCompile", true},
		{sel, "MustParse", true},
		{&ast.ParenExpr{X: id}, "MustCompile", true},
		{&ast.IndexExpr{X: id}, "MustCompile", true},
		{&ast.IndexListExpr{X: id}, "MustCompile", true},
		{&ast.BasicLit{Kind: token.STRING, Value: `"x"`}, "", false},
	}
	for _, c := range cases {
		got, ok := funName(c.expr)
		if got != c.want || ok != c.ok {
			t.Errorf("funName(%T) = %q, %v; want %q, %v", c.expr, got, ok, c.want, c.ok)
		}
	}
}

func TestIsMustCall(t *testing.T) {
	if !isMustCall(&ast.CallExpr{Fun: &ast.Ident{Name: "MustCompile"}}) {
		t.Fatal("want MustCompile flagged")
	}
	if isMustCall(&ast.CallExpr{Fun: &ast.Ident{Name: "Compile"}}) {
		t.Fatal("Compile is not Must*")
	}
	if isMustCall(&ast.CallExpr{Fun: &ast.BasicLit{Kind: token.INT, Value: "1"}}) {
		t.Fatal("literal is not a call name")
	}
}

func TestIsPanicCallWithoutTypes(t *testing.T) {
	call := &ast.CallExpr{Fun: &ast.Ident{Name: "panic"}}
	if !isPanicCall(&analysis.Pass{}, call) {
		t.Fatal("builtin panic by name")
	}
	if isPanicCall(&analysis.Pass{}, &ast.CallExpr{Fun: &ast.Ident{Name: "other"}}) {
		t.Fatal("non-panic name")
	}
	if isPanicCall(&analysis.Pass{}, &ast.CallExpr{Fun: &ast.SelectorExpr{X: &ast.Ident{Name: "x"}, Sel: &ast.Ident{Name: "panic"}}}) {
		t.Fatal("selector is not builtin panic")
	}
}

func TestIsPanicCallWithTypes(t *testing.T) {
	fset, f := parseFile(t, "package p\nfunc f() { panic(1) }")
	var id *ast.Ident
	ast.Inspect(f, func(n ast.Node) bool {
		if x, ok := n.(*ast.Ident); ok && x.Name == "panic" {
			id = x
		}
		return true
	})
	if id == nil {
		t.Fatal("panic ident not found")
	}
	call := &ast.CallExpr{Fun: id}
	pass := &analysis.Pass{Fset: fset, TypesInfo: &types.Info{Uses: map[*ast.Ident]types.Object{id: types.Universe.Lookup("panic")}}}
	if !isPanicCall(pass, call) {
		t.Fatal("want builtin panic")
	}
	pass.TypesInfo.Uses[id] = types.NewVar(token.NoPos, nil, "panic", nil)
	if isPanicCall(pass, call) {
		t.Fatal("shadowed panic must not be flagged")
	}
}

func TestIsInit(t *testing.T) {
	initFn := &ast.FuncDecl{Name: ast.NewIdent("init")}
	if !isInit(initFn) {
		t.Fatal("func init is init")
	}
	method := &ast.FuncDecl{Recv: &ast.FieldList{}, Name: ast.NewIdent("init")}
	if isInit(method) {
		t.Fatal("method named init is not the init function")
	}
	other := &ast.FuncDecl{Name: ast.NewIdent("main")}
	if isInit(other) {
		t.Fatal("main is not init")
	}
}

func TestIsTestFile(t *testing.T) {
	fset, f := parseFile(t, "package p\n")
	pass := &analysis.Pass{Fset: fset}
	if isTestFile(pass, f) {
		t.Fatal("plain file is not a test file")
	}
	fset2 := token.NewFileSet()
	f2, err := parser.ParseFile(fset2, "p_test.go", "package p\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !isTestFile(&analysis.Pass{Fset: fset2}, f2) {
		t.Fatal("p_test.go is a test file")
	}
}

func TestAckMatching(t *testing.T) {
	if !isG13Ack("//tops:ack G-13 programmer invariant checked here") {
		t.Fatal("valid G-13 ack")
	}
	if isG13Ack("//tops:ack G-12 three valid words") {
		t.Fatal("wrong law")
	}
	if isG13Ack("//tops:ack G-13 two words") {
		t.Fatal("short reason")
	}
	if isG13Ack("// ordinary comment three words") {
		t.Fatal("ordinary comment")
	}
}

func TestHasAckSameAndPrecedingLines(t *testing.T) {
	fset, f := parseFile(t, `package p
func a() {
	panic("x") //tops:ack G-13 same line rationale
}
func b() {
	//tops:ack G-13 preceding line rationale
	panic("y")
}
func c() {
	//tops:ack G-13 too far above rationale
	x := 1
	_ = x
	panic("z")
}
`)
	var calls []token.Pos
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			calls = append(calls, c.Pos())
		}
		return true
	})
	if len(calls) != 3 {
		t.Fatalf("calls = %d, want 3", len(calls))
	}
	pass := &analysis.Pass{Fset: fset, Files: []*ast.File{f}}
	if !hasAck(pass, f, calls[0]) {
		t.Error("same line ack")
	}
	if !hasAck(pass, f, calls[1]) {
		t.Error("preceding line ack")
	}
	if hasAck(pass, f, calls[2]) {
		t.Error("line two above is not accompanying")
	}
}

func TestRunReportsAndSkips(t *testing.T) {
	fset, f := parseFile(t, `package p
import "regexp"
var pkg = regexp.MustCompile("x")
func init() { panic("init") }
func f() {
	panic("a")
	_ = regexp.MustCompile("b")
	panic("c") //tops:ack G-13 valid ack rationale
}
`)
	var lines []int
	pass := &analysis.Pass{
		Analyzer: Analyzer, Fset: fset, Files: []*ast.File{f},
		Report: func(d analysis.Diagnostic) { lines = append(lines, fset.Position(d.Pos).Line) },
	}
	if _, err := run(pass); err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0] != 6 || lines[1] != 7 {
		t.Fatalf("reported lines %v, want [6 7]", lines)
	}
}

func TestRunSkipsTestFiles(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p_test.go", `package p
func f() { panic("test") }
`, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var reports int
	pass := &analysis.Pass{
		Analyzer: Analyzer, Fset: fset, Files: []*ast.File{f},
		Report: func(analysis.Diagnostic) { reports++ },
	}
	if _, err := run(pass); err != nil {
		t.Fatal(err)
	}
	if reports != 0 {
		t.Fatalf("reports = %d, want 0", reports)
	}
}
