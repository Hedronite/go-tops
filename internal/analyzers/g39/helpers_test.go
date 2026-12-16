package g39

import (
	"go/ast"
	"go/importer"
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

func TestRunReportsConversionsAndImport(t *testing.T) {
	diags := runSource(t, "p.go", `package p
import "html/template"
import "text/template"
func f(x string) {
	_ = template.HTML(x)
	_ = template.HTML("ok")
	_ = template.New("x")
	_ = textTemplate.New("x")
}
`)
	if len(diags) != 2 {
		t.Fatalf("diagnostics = %d, want 2", len(diags))
	}
	if diags[0].Message != diagTextTemplate {
		t.Fatalf("first = %q", diags[0].Message)
	}
	if diags[1].Message != "non-constant conversion to template.HTML bypasses html/template escaping; add //tops:ack G-39 <reason> (G-39)" {
		t.Fatalf("second = %q", diags[1].Message)
	}
}

func TestRunSkipsTestFiles(t *testing.T) {
	diags := runSource(t, "p_test.go", `package p
import "html/template"
import "text/template"
func f(x string) {
	_ = template.HTML(x)
	_ = textTemplate.New("x")
}
`)
	if len(diags) != 0 {
		t.Fatalf("diagnostics = %d, want 0", len(diags))
	}
}

func TestImportPathAndImportAcks(t *testing.T) {
	if got := importPath(&ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: "\"text/template\""}}); got != "text/template" {
		t.Fatalf("quoted path = %q", got)
	}
	if got := importPath(&ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: "`text/template`"}}); got != "text/template" {
		t.Fatalf("raw path = %q", got)
	}
	diags := runSource(t, "p.go", `package p
import "text/template" //tops:ack G-39 generated plain text only
import "other/text/template"
func f() { _ = template.New("x") }
`)
	if len(diags) != 0 {
		t.Fatalf("acked import diagnostics = %d, want 0", len(diags))
	}
}

func TestAckMatching(t *testing.T) {
	if !isG39Ack("//tops:ack G-39 trusted sanitizer output audited") {
		t.Fatal("valid G-39 ack")
	}
	if isG39Ack("//tops:ack G-20 three valid words") {
		t.Fatal("wrong law")
	}
	if isG39Ack("//tops:ack G-39 two words") {
		t.Fatal("short reason")
	}
	if isG39Ack("// ordinary comment three words") {
		t.Fatal("ordinary comment")
	}
}

func TestHasAckLines(t *testing.T) {
	fset, f := parseFile(t, "p.go", `package p
func a() {
	_ = 1 //tops:ack G-39 same line rationale
}
func b() {
	//tops:ack G-39 preceding line rationale
	_ = 2
}
func c() {
	//tops:ack G-39 too far above rationale
	x := 1
	_ = 3
	_ = x
}
func d() {
	_ = 4
	//tops:ack G-39 too far below rationale
}
`)
	targets := map[int]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if b, ok := n.(*ast.BasicLit); ok {
			targets[fset.Position(b.Pos()).Line] = hasAck(&analysis.Pass{Fset: fset}, f, b.Pos())
		}
		return true
	})
	if !targets[3] || !targets[7] || targets[12] || targets[16] {
		t.Fatalf("ack lines = %v", targets)
	}
}

func TestSyntacticSafeType(t *testing.T) {
	cases := []struct {
		expr ast.Expr
		want string
		ok   bool
	}{
		{&ast.SelectorExpr{X: ast.NewIdent("template"), Sel: ast.NewIdent("HTML")}, "HTML", true},
		{&ast.SelectorExpr{X: ast.NewIdent("template"), Sel: ast.NewIdent("Srcset")}, "Srcset", true},
		{&ast.SelectorExpr{X: ast.NewIdent("template"), Sel: ast.NewIdent("Template")}, "", false},
		{&ast.SelectorExpr{X: ast.NewIdent("other"), Sel: ast.NewIdent("HTML")}, "", false},
		{&ast.Ident{Name: "HTML"}, "", false},
		{&ast.SelectorExpr{X: &ast.SelectorExpr{X: ast.NewIdent("a"), Sel: ast.NewIdent("b")}, Sel: ast.NewIdent("HTML")}, "", false},
	}
	for _, c := range cases {
		got, ok := syntacticSafeType(c.expr)
		if got != c.want || ok != c.ok {
			t.Errorf("syntacticSafeType(%T) = %q, %v; want %q, %v", c.expr, got, ok, c.want, c.ok)
		}
	}
}

func TestTemplateSafeName(t *testing.T) {
	htmlPkg := types.NewPackage("html/template", "template")
	otherPkg := types.NewPackage("example.com/other", "other")
	for name := range safeTypes {
		obj := types.NewTypeName(token.NoPos, htmlPkg, name, nil)
		named := types.NewNamed(obj, types.NewStruct(nil, nil), nil)
		got, ok := templateSafeName(named)
		if !ok || got != name {
			t.Errorf("templateSafeName(%s) = %q, %v", name, got, ok)
		}
	}
	otherObj := types.NewTypeName(token.NoPos, otherPkg, "HTML", nil)
	if _, ok := templateSafeName(types.NewNamed(otherObj, types.NewStruct(nil, nil), nil)); ok {
		t.Fatal("other package HTML must not match")
	}
	noPkgObj := types.NewTypeName(token.NoPos, nil, "HTML", nil)
	if _, ok := templateSafeName(types.NewNamed(noPkgObj, types.NewStruct(nil, nil), nil)); ok {
		t.Fatal("type without package must not match")
	}
	unsafeObj := types.NewTypeName(token.NoPos, htmlPkg, "Template", nil)
	if _, ok := templateSafeName(types.NewNamed(unsafeObj, types.NewStruct(nil, nil), nil)); ok {
		t.Fatal("non-safe template type")
	}
	if _, ok := templateSafeName(types.Typ[types.String]); ok {
		t.Fatal("basic type must not match")
	}
}

func TestSafeConversionType(t *testing.T) {
	sel := &ast.SelectorExpr{X: ast.NewIdent("template"), Sel: ast.NewIdent("HTML")}
	arg := &ast.Ident{Name: "x"}
	call := &ast.CallExpr{Fun: sel, Args: []ast.Expr{arg}}
	name, ok := safeConversionType(&analysis.Pass{}, call)
	if !ok || name != "HTML" {
		t.Fatalf("syntactic conversion = %q, %v", name, ok)
	}
	if _, ok := safeConversionType(&analysis.Pass{}, &ast.CallExpr{Fun: sel, Args: nil}); ok {
		t.Fatal("no args is not a conversion")
	}
	if _, ok := safeConversionType(&analysis.Pass{}, &ast.CallExpr{Fun: sel, Args: []ast.Expr{arg, arg}}); ok {
		t.Fatal("two args is not a conversion")
	}
	tfset := token.NewFileSet()
	tf, err := parser.ParseFile(tfset, "p.go", `package p
import "html/template"
func f(x string) {
	_ = template.HTML(x)
	_ = template.New("x")
}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := types.Config{Importer: importer.Default()}
	if _, err := conf.Check("p", tfset, []*ast.File{tf}, info); err != nil {
		t.Fatal(err)
	}
	var typedCalls []*ast.CallExpr
	ast.Inspect(tf, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			typedCalls = append(typedCalls, c)
		}
		return true
	})
	if len(typedCalls) != 2 {
		t.Fatalf("typed calls = %d, want 2", len(typedCalls))
	}
	typed := &analysis.Pass{TypesInfo: info}
	if name, ok := safeConversionType(typed, typedCalls[0]); !ok || name != "HTML" {
		t.Fatalf("typed conversion = %q, %v", name, ok)
	}
	if _, ok := safeConversionType(typed, typedCalls[1]); ok {
		t.Fatal("non-type fun is not a conversion")
	}
	missing := &analysis.Pass{TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}}
	if name, ok := safeConversionType(missing, call); !ok || name != "HTML" {
		t.Fatalf("missing type falls back to syntax = %q, %v", name, ok)
	}
}

func TestIsConstant(t *testing.T) {
	_, f := parseFile(t, "p.go", `package p
const c = "x"
func f(x string) {
	_ = "a" + "b"
	_ = "a" + x
	_ = -1
	_ = true
	_ = false
	_ = iota
	_ = x
	_ = len(x)
	_ = constID
	_ = (("x"))
}
`)
	var exprs []ast.Expr
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "constID" {
			exprs = append(exprs, id)
		}
		if b, ok := n.(*ast.BinaryExpr); ok {
			exprs = append(exprs, b)
		}
		if b, ok := n.(*ast.BasicLit); ok {
			exprs = append(exprs, b)
		}
		if u, ok := n.(*ast.UnaryExpr); ok {
			exprs = append(exprs, u)
		}
		if c, ok := n.(*ast.CallExpr); ok {
			exprs = append(exprs, c)
		}
		if p, ok := n.(*ast.ParenExpr); ok {
			exprs = append(exprs, p)
		}
		return true
	})
	for _, e := range exprs {
		_ = isConstant(&analysis.Pass{}, e)
	}
	if !syntacticConstant(&ast.BasicLit{Kind: token.STRING, Value: `"x"`}) {
		t.Fatal("literal is constant")
	}
	if syntacticConstant(&ast.BinaryExpr{X: &ast.BasicLit{Kind: token.STRING, Value: `"a"`}, Y: &ast.Ident{Name: "x"}}) {
		t.Fatal("mixed binary is not constant")
	}
	if !syntacticConstant(&ast.BinaryExpr{X: &ast.BasicLit{Kind: token.STRING, Value: `"a"`}, Y: &ast.BasicLit{Kind: token.STRING, Value: `"b"`}}) {
		t.Fatal("all-literal binary is constant")
	}
	if !syntacticConstant(&ast.UnaryExpr{Op: token.SUB, X: &ast.BasicLit{Kind: token.INT, Value: "1"}}) {
		t.Fatal("unary constant")
	}
	for _, name := range []string{"true", "false", "iota"} {
		if !syntacticConstant(&ast.Ident{Name: name}) {
			t.Errorf("%s is constant", name)
		}
	}
	if syntacticConstant(&ast.Ident{Name: "x"}) {
		t.Fatal("variable ident is not constant")
	}
	if syntacticConstant(&ast.CallExpr{Fun: ast.NewIdent("len")}) {
		t.Fatal("call is not constant")
	}
	tfset := token.NewFileSet()
	tf, err := parser.ParseFile(tfset, "p.go", `package p
const c = "x"
func f(x string) {
	_ = c
	_ = x
}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	conf := types.Config{Importer: importer.Default()}
	if _, err := conf.Check("p", tfset, []*ast.File{tf}, info); err != nil {
		t.Fatal(err)
	}
	var useC, useX ast.Expr
	ast.Inspect(tf, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || info.Uses[id] == nil {
			return true
		}
		if id.Name == "c" {
			useC = id
		}
		if id.Name == "x" {
			useX = id
		}
		return true
	})
	if useC == nil || useX == nil {
		t.Fatal("typed uses not found")
	}
	typed := &analysis.Pass{TypesInfo: info}
	if !isConstant(typed, useC) {
		t.Fatal("typed constant")
	}
	if isConstant(typed, useX) {
		t.Fatal("typed non-constant")
	}
	missing := &analysis.Pass{TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}}
	if !isConstant(missing, &ast.BasicLit{Kind: token.STRING, Value: `"x"`}) {
		t.Fatal("missing type falls back to syntax")
	}
}
