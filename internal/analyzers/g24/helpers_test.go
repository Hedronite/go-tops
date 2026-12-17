package g24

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

func TestAllBlank(t *testing.T) {
	cases := []struct {
		name  string
		names []*ast.Ident
		want  bool
	}{
		{"nil", nil, false},
		{"single blank", []*ast.Ident{ast.NewIdent("_")}, true},
		{"two blanks", []*ast.Ident{ast.NewIdent("_"), ast.NewIdent("_")}, true},
		{"mixed", []*ast.Ident{ast.NewIdent("_"), ast.NewIdent("x")}, false},
		{"named", []*ast.Ident{ast.NewIdent("x")}, false},
	}
	for _, c := range cases {
		if got := allBlank(c.names); got != c.want {
			t.Errorf("%s: allBlank = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestEmbedDoc(t *testing.T) {
	if embedDoc(nil) {
		t.Fatal("nil comment group is not embed")
	}
	ordinary := &ast.CommentGroup{List: []*ast.Comment{{Text: "// ordinary comment"}}}
	if embedDoc(ordinary) {
		t.Fatal("ordinary comment is not embed")
	}
	embed := &ast.CommentGroup{List: []*ast.Comment{{Text: "//go:embed testdata.txt"}}}
	if !embedDoc(embed) {
		t.Fatal("embed directive should match")
	}
	mixed := &ast.CommentGroup{List: []*ast.Comment{{Text: "// docs"}, {Text: " //go:embed x "}}}
	if !embedDoc(mixed) {
		t.Fatal("embed after another comment should match")
	}
}

func TestHasEmbed(t *testing.T) {
	embed := &ast.CommentGroup{List: []*ast.Comment{{Text: "//go:embed x"}}}
	if !hasEmbed(&ast.GenDecl{Doc: embed}, &ast.ValueSpec{}) {
		t.Fatal("GenDecl doc embed")
	}
	if !hasEmbed(&ast.GenDecl{}, &ast.ValueSpec{Doc: embed}) {
		t.Fatal("ValueSpec doc embed")
	}
	if hasEmbed(&ast.GenDecl{}, &ast.ValueSpec{}) {
		t.Fatal("no doc groups is not embed")
	}
}

func TestImmutable(t *testing.T) {
	pass := &analysis.Pass{}
	cases := []struct {
		name string
		vs   *ast.ValueSpec
		want bool
	}{
		{"no values", &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("x")}}, false},
		{"mismatch", &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("a"), ast.NewIdent("b")}, Values: []ast.Expr{&ast.BasicLit{}}}, false},
		{"mismatch allowed value", &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("a"), ast.NewIdent("b")}, Values: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("errors"), Sel: ast.NewIdent("New")}}}}, false},
		{"literal", &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("x")}, Values: []ast.Expr{&ast.BasicLit{Kind: token.INT, Value: "1"}}}, false},
		{"errors New", &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("x")}, Values: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("errors"), Sel: ast.NewIdent("New")}}}}, true},
		{"pair", &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("a"), ast.NewIdent("b")}, Values: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("errors"), Sel: ast.NewIdent("New")}}, &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("fmt"), Sel: ast.NewIdent("Errorf")}}}}, true},
		{"second literal", &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("a"), ast.NewIdent("b")}, Values: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("errors"), Sel: ast.NewIdent("New")}}, &ast.BasicLit{}}}, false},
	}
	// A CallExpr needs an argument list of the right shape only for syntax.
	for _, c := range cases {
		if got := immutable(pass, c.vs); got != c.want {
			t.Errorf("%s: immutable = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestIsImmutableInit(t *testing.T) {
	pass := &analysis.Pass{}
	call := func(pkg, name string) ast.Expr {
		return &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent(pkg), Sel: ast.NewIdent(name)}}
	}
	cases := []struct {
		name string
		expr ast.Expr
		want bool
	}{
		{"errors New", call("errors", "New"), true},
		{"fmt Errorf", call("fmt", "Errorf"), true},
		{"regexp MustCompile", call("regexp", "MustCompile"), true},
		{"regexp MustCompilePOSIX", call("regexp", "MustCompilePOSIX"), true},
		{"paren", &ast.ParenExpr{X: call("errors", "New")}, true},
		{"regexp Compile", call("regexp", "Compile"), false},
		{"other New", call("other", "New"), false},
		{"like errors", call("other", "Errorf"), false},
		{"like regexp", call("other", "MustCompile"), false},
		{"non-call", &ast.BasicLit{Kind: token.INT, Value: "1"}, false},
		{"ident callee", &ast.CallExpr{Fun: ast.NewIdent("New")}, false},
	}
	for _, c := range cases {
		if got := isImmutableInit(pass, c.expr); got != c.want {
			t.Errorf("%s: isImmutableInit = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCalleeWithTypesInfo(t *testing.T) {
	sel := &ast.SelectorExpr{X: ast.NewIdent("errs"), Sel: ast.NewIdent("New")}
	errPkg := types.NewPackage("errors", "errors")
	fn := types.NewFunc(token.NoPos, errPkg, "New", types.NewSignatureType(nil, nil, nil, nil, nil, false))
	info := &types.Info{Uses: map[*ast.Ident]types.Object{sel.Sel: fn}}
	pkg, name, ok := callee(&analysis.Pass{TypesInfo: info}, sel)
	if !ok || pkg != "errors" || name != "New" {
		t.Fatalf("typed callee = %q %q %v", pkg, name, ok)
	}
	info.Uses[sel.Sel] = types.NewVar(token.NoPos, nil, "New", nil)
	pkg, name, ok = callee(&analysis.Pass{TypesInfo: info}, sel)
	if !ok || pkg != "errs" || name != "New" {
		t.Fatalf("fallback callee = %q %q %v", pkg, name, ok)
	}
	info.Uses[sel.Sel] = types.NewFunc(token.NoPos, nil, "New", types.NewSignatureType(nil, nil, nil, nil, nil, false))
	pkg, name, ok = callee(&analysis.Pass{TypesInfo: info}, sel)
	if !ok || pkg != "errs" || name != "New" {
		t.Fatalf("nil-pkg callee = %q %q %v", pkg, name, ok)
	}
	nested := &ast.SelectorExpr{X: &ast.SelectorExpr{X: ast.NewIdent("a"), Sel: ast.NewIdent("b")}, Sel: ast.NewIdent("New")}
	if _, _, ok := callee(&analysis.Pass{}, nested); ok {
		t.Fatal("nested selector must not resolve")
	}
	if _, _, ok := callee(&analysis.Pass{}, ast.NewIdent("New")); ok {
		t.Fatal("ident is not a selector callee")
	}
	pkg, name, ok = callee(&analysis.Pass{}, &ast.SelectorExpr{X: ast.NewIdent("errors"), Sel: ast.NewIdent("New")})
	if !ok || pkg != "errors" || name != "New" {
		t.Fatalf("syntactic callee = %q %q %v", pkg, name, ok)
	}
}

func TestRunSourceDiagnostics(t *testing.T) {
	diags := runSource(t, "p.go", `package p
import (
	"embed"
	"errors"
	"fmt"
	"regexp"
)
var a = 1
var _ interface{ F() } = (*T)(nil)
var Err = errors.New("x")
var Wrapped = fmt.Errorf("w %w", Err)
var re = regexp.MustCompile("x")
var rePOSIX = regexp.MustCompilePOSIX("x")
var notCall = errors.New
var ErrA, ErrB = errors.New("a"), errors.New("b")
var mismatch = func() {}
const c = 1
type T struct{}
var (
	_     = errors.New("blank")
	ok    = fmt.Errorf("ok")
	bad   = map[string]int{}
)
//go:embed testdata.txt
var embedded string
//go:embed testdata.txt
var embeddedFS embed.FS
//tops:ack G-24 registration table initialized once at startup
var acked = map[string]int{}
var ackedSame = map[string]int{} //tops:ack G-24 same line rationale words
func f() {}
`)
	if len(diags) != 4 {
		t.Fatalf("diagnostics = %d, want 4: %+v", len(diags), diags)
	}
	for _, d := range diags {
		if d.Message != diagVar {
			t.Errorf("message = %q", d.Message)
		}
	}
}

func TestInspectGenDeclSkipsNonValueSpecs(t *testing.T) {
	var reports int
	pass := &analysis.Pass{Report: func(analysis.Diagnostic) { reports++ }}
	gd := &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ImportSpec{}}}
	fset, f := parseFile(t, "p.go", "package p\n")
	inspectGenDecl(pass, f, gd)
	if reports != 0 {
		t.Fatalf("reports = %d, want 0", reports)
	}
	_ = fset
}

func TestRunSkipsTests(t *testing.T) {
	if diags := runSource(t, "p_test.go", "package p\nvar x = 1\n"); len(diags) != 0 {
		t.Fatalf("test file diagnostics = %d, want 0", len(diags))
	}
	generated := "// Code generated by a tool. DO NOT EDIT.\n\npackage p\nvar x = 1\n"
	if diags := runSource(t, "p.go", generated); len(diags) != 0 {
		t.Fatalf("generated file diagnostics = %d, want 0", len(diags))
	}
}

func TestAckMatching(t *testing.T) {
	if !isG24Ack("//tops:ack G-24 registration table owned by startup") {
		t.Fatal("valid G-24 ack")
	}
	if isG24Ack("//tops:ack G-22 three valid words") {
		t.Fatal("wrong law")
	}
	if isG24Ack("//tops:ack G-24 two words") {
		t.Fatal("short reason")
	}
	if isG24Ack("// ordinary comment three words") {
		t.Fatal("ordinary comment")
	}
}

func TestHasAckLines(t *testing.T) {
	fset, f := parseFile(t, "p.go", `package p
var a = 1 //tops:ack G-24 same line rationale
//tops:ack G-24 preceding line rationale
var b = 1
//tops:ack G-24 too far above rationale
func f() {}
var d = 1
//tops:ack G-24 too far below rationale
`)
	targets := map[int]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok {
			targets[fset.Position(lit.Pos()).Line] = hasAck(&analysis.Pass{Fset: fset}, f, lit.Pos())
		}
		return true
	})
	want := map[int]bool{2: true, 4: true, 7: false}
	for line, wantOK := range want {
		if targets[line] != wantOK {
			t.Fatalf("ack line %d = %v, want %v (all %v)", line, targets[line], wantOK, targets)
		}
	}
}
