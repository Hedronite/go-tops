package g15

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

func TestSyntacticContext(t *testing.T) {
	sel := &ast.SelectorExpr{X: &ast.Ident{Name: "context"}, Sel: &ast.Ident{Name: "Context"}}
	if !syntacticContext(sel) {
		t.Fatal("context.Context selector")
	}
	if syntacticContext(&ast.Ident{Name: "Context"}) {
		t.Fatal("ident is not selector")
	}
	if syntacticContext(&ast.SelectorExpr{X: &ast.Ident{Name: "other"}, Sel: &ast.Ident{Name: "Context"}}) {
		t.Fatal("wrong package")
	}
	if syntacticContext(&ast.SelectorExpr{X: &ast.Ident{Name: "context"}, Sel: &ast.Ident{Name: "Other"}}) {
		t.Fatal("wrong name")
	}
}

func TestIsContextTypeWithoutTypesInfo(t *testing.T) {
	pass := &analysis.Pass{}
	sel := &ast.SelectorExpr{X: &ast.Ident{Name: "context"}, Sel: &ast.Ident{Name: "Context"}}
	if !isContextType(pass, sel) {
		t.Fatal("syntactic fallback")
	}
	if isContextType(pass, &ast.Ident{Name: "int"}) {
		t.Fatal("int is not context.Context")
	}
}

func TestIsContextTypeWithMissingType(t *testing.T) {
	pass := &analysis.Pass{TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}}
	sel := &ast.SelectorExpr{X: &ast.Ident{Name: "context"}, Sel: &ast.Ident{Name: "Context"}}
	if !isContextType(pass, sel) {
		t.Fatal("nil TypeOf falls back to syntax")
	}
}

func TestNamedContext(t *testing.T) {
	ctxPkg := types.NewPackage("context", "context")
	obj := types.NewTypeName(token.NoPos, ctxPkg, "Context", nil)
	named := types.NewNamed(obj, types.NewInterfaceType(nil, nil), nil)
	if !namedContext(named) {
		t.Fatal("context.Context must match")
	}
	otherPkg := types.NewPackage("example.com/other", "other")
	otherObj := types.NewTypeName(token.NoPos, otherPkg, "Context", nil)
	other := types.NewNamed(otherObj, types.NewInterfaceType(nil, nil), nil)
	if namedContext(other) {
		t.Fatal("other package Context must not match")
	}
	nameObj := types.NewTypeName(token.NoPos, ctxPkg, "Other", nil)
	nameOther := types.NewNamed(nameObj, types.NewInterfaceType(nil, nil), nil)
	if namedContext(nameOther) {
		t.Fatal("other context name must not match")
	}
	if namedContext(types.Typ[types.Int]) {
		t.Fatal("basic type must not match")
	}
	noPkg := types.NewNamed(types.NewTypeName(token.NoPos, nil, "Context", nil), types.NewInterfaceType(nil, nil), nil)
	if namedContext(noPkg) {
		t.Fatal("type without package must not match")
	}
}

func TestCheckFuncTypeReportsNonFirst(t *testing.T) {
	fset, f := parseFile(t, "p.go", `package p
import "context"
func a(name string, ctx context.Context) {}
func b(a, ctx context.Context) {}
func c(a, b string, ctx context.Context) {}
func d(ctx context.Context, name string) {}
func e(context.Context) {}
func g(string, context.Context) {}
func h(name string, ctx context.Context, other context.Context) {}
`)
	var reports int
	pass := &analysis.Pass{
		Fset: fset, Files: []*ast.File{f},
		Report: func(analysis.Diagnostic) { reports++ },
	}
	if _, err := run(pass); err != nil {
		t.Fatal(err)
	}
	// a, c, g and h: first parameter is not context.Context; b (grouped
	// first declaration), d and e: context.Context is first.
	if reports != 4 {
		t.Fatalf("reports = %d, want 4", reports)
	}
}

func TestCheckFuncTypeNilParams(t *testing.T) {
	pass := &analysis.Pass{Report: func(analysis.Diagnostic) { t.Fatal("no report") }}
	checkFuncType(pass, &ast.FuncType{Params: nil})
}

func TestCheckStructType(t *testing.T) {
	fset, f := parseFile(t, "p.go", `package p
import "context"
type A struct { ctx context.Context }
type B struct { context.Context }
type C struct { name string }
type D struct { fn func(context.Context) }
`)
	var reports int
	pass := &analysis.Pass{
		Fset: fset, Files: []*ast.File{f},
		Report: func(analysis.Diagnostic) { reports++ },
	}
	if _, err := run(pass); err != nil {
		t.Fatal(err)
	}
	if reports != 2 {
		t.Fatalf("reports = %d, want 2", reports)
	}
}

func TestCheckStructTypeNilFields(t *testing.T) {
	pass := &analysis.Pass{Report: func(analysis.Diagnostic) { t.Fatal("no report") }}
	checkStructType(pass, &ast.StructType{Fields: nil})
}

func TestIsTestFile(t *testing.T) {
	fset, f := parseFile(t, "p.go", "package p\n")
	if isTestFile(&analysis.Pass{Fset: fset}, f) {
		t.Fatal("plain file")
	}
	fset2, f2 := parseFile(t, "p_test.go", "package p\n")
	if !isTestFile(&analysis.Pass{Fset: fset2}, f2) {
		t.Fatal("test file")
	}
}

func TestRunSkipsTestFiles(t *testing.T) {
	fset, f := parseFile(t, "p_test.go", `package p
import "context"
type H struct { ctx context.Context }
func bad(name string, ctx context.Context) {}
`)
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

func TestParamPosUnnamed(t *testing.T) {
	field := &ast.Field{Type: &ast.Ident{Name: "int"}}
	if field.Type.Pos() != paramPos(field) {
		t.Fatal("unnamed param uses type position")
	}
	named := &ast.Field{Names: []*ast.Ident{ast.NewIdent("ctx")}, Type: ast.NewIdent("int")}
	if named.Names[0].Pos() != paramPos(named) {
		t.Fatal("named param uses name position")
	}
}
