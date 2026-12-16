package g20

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

func runSource(t *testing.T, src string) []analysis.Diagnostic {
	t.Helper()
	fset, f := parseFile(t, "p.go", src)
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

func TestRunReportsReadAllAndCopy(t *testing.T) {
	diags := runSource(t, `package p
import "io"
func f(r io.Reader) {
	_, _ = io.ReadAll(r)
	_, _ = io.Copy(&bytes.Buffer{}, r)
	_, _ = io.CopyBuffer(new(bytes.Buffer), r, nil)
	_, _ = io.CopyN(&bytes.Buffer{}, r, 4)
	_, _ = io.Copy(r, r)
}
`)
	if len(diags) != 3 {
		t.Fatalf("diagnostics = %d, want 3", len(diags))
	}
	if diags[0].Message != diagReadAll || diags[1].Message != diagCopy || diags[2].Message != diagCopy {
		t.Fatalf("messages = %q, %q, %q", diags[0].Message, diags[1].Message, diags[2].Message)
	}
}

func TestRunSkipsTestFiles(t *testing.T) {
	fset, f := parseFile(t, "p_test.go", `package p
import "io"
func f(r io.Reader) { _, _ = io.ReadAll(r) }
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

func TestBoundedLocalsAndReassignments(t *testing.T) {
	diags := runSource(t, `package p
import "io"
func f(r io.Reader) {
	bound := io.LimitReader(r, 8)
	_, _ = io.ReadAll(bound)
	bound = r
	_, _ = io.ReadAll(bound)
	var lim = io.LimitReader(r, 8)
	_, _ = io.ReadAll(lim)
	var x io.Reader
	_ = x
}
`)
	if len(diags) != 1 {
		t.Fatalf("diagnostics = %d, want 1", len(diags))
	}
}

func TestTupleAssignmentClearsBounded(t *testing.T) {
	diags := runSource(t, `package p
import "io"
func pair(r io.Reader) (io.Reader, error) { return r, nil }
func f(r io.Reader) {
	lim := io.LimitReader(r, 8)
	lim, _ = pair(r)
	_, _ = io.ReadAll(lim)
}
`)
	if len(diags) != 1 {
		t.Fatalf("diagnostics = %d, want 1", len(diags))
	}
}

func TestDeclarationsWithoutBodiesAndPackageVars(t *testing.T) {
	diags := runSource(t, `package p
import "io"
var body, _ = io.ReadAll(nil)
func decl()
`)
	if len(diags) != 1 {
		t.Fatalf("diagnostics = %d, want 1", len(diags))
	}
}

func TestTopLevelNonValueDeclAndNonIdentAssignment(t *testing.T) {
	fset, f := parseFile(t, "p.go", `package p
import "io"
type T struct{}
func (t T) f(r io.Reader) { _, _ = io.ReadAll(r) }
`)
	var reports int
	pass := &analysis.Pass{
		Analyzer: Analyzer, Fset: fset, Files: []*ast.File{f},
		Report: func(analysis.Diagnostic) { reports++ },
	}
	inspectFile(pass, f)
	if reports != 1 {
		t.Fatalf("reports = %d, want 1", reports)
	}
	clearBounded([]ast.Expr{&ast.SelectorExpr{X: ast.NewIdent("x"), Sel: ast.NewIdent("y")}}, map[string]bool{"x": true})
}

func TestMalformedCallsAndOtherPackages(t *testing.T) {
	diags := runSource(t, `package p
func f(r any) {
	io.ReadAll()
	io.ReadAll(r, r)
	other.ReadAll(r)
	other.Copy(r, r)
	io.Copy(r)
	io.CopyBuffer(r, r)
	io.CopyBuffer(r, r, r, r)
	io.CopyN(r, r, 1)
	_ = (io.ReadAll)(r)
}
`)
	if len(diags) != 1 {
		t.Fatalf("diagnostics = %d, want 1", len(diags))
	}
}

func TestAlocatedBoundedSyntactic(t *testing.T) {
	diags := runSource(t, `package p
import "io"
func f(r io.Reader) {
	_, _ = io.ReadAll(io.LimitReader(r, 1))
	_, _ = io.ReadAll(io.LimitedReader{R: r, N: 1})
	_, _ = io.ReadAll(&io.LimitedReader{R: r, N: 1})
	_, _ = io.ReadAll(&other.Reader{})
	_, _ = io.ReadAll((r))
}
`)
	if len(diags) != 2 {
		t.Fatalf("diagnostics = %d, want 2", len(diags))
	}
}

func TestAckMatching(t *testing.T) {
	if !isG20Ack("//tops:ack G-20 bounded by reverse proxy limit") {
		t.Fatal("valid G-20 ack")
	}
	if isG20Ack("//tops:ack G-19 three valid words") {
		t.Fatal("wrong law")
	}
	if isG20Ack("//tops:ack G-20 two words") {
		t.Fatal("short reason")
	}
	if isG20Ack("// ordinary comment three words") {
		t.Fatal("ordinary comment")
	}
}

func TestHasAckLines(t *testing.T) {
	fset, f := parseFile(t, "p.go", `package p
func a() {
	_ = 1 //tops:ack G-20 same line rationale
}
func b() {
	//tops:ack G-20 preceding line rationale
	_ = 2
}
func c() {
	//tops:ack G-20 too far above rationale
	x := 1
	_ = 3
	_ = x
}
func d() {
	_ = 4
	//tops:ack G-20 too far below rationale
}
`)
	targets := map[int]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if b, ok := n.(*ast.BasicLit); ok {
			targets[fset.Position(b.Pos()).Line] = hasAck(&analysis.Pass{Fset: fset}, f, b.Pos())
		}
		return true
	})
	if !targets[3] || !targets[7] || targets[12] || targets[15] {
		t.Fatalf("ack lines = %v", targets)
	}
}

func TestCalleeResolution(t *testing.T) {
	ioPkg := types.NewPackage("io", "io")
	fnReadAll := types.NewFunc(token.NoPos, ioPkg, "ReadAll", types.NewSignatureType(nil, nil, nil, nil, nil, false))
	fnNoPkg := types.NewFunc(token.NoPos, nil, "ReadAll", types.NewSignatureType(nil, nil, nil, nil, nil, false))
	sel := &ast.SelectorExpr{X: ast.NewIdent("x"), Sel: ast.NewIdent("ReadAll")}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{sel.Sel: fnReadAll}}
	pkg, name, ok := callee(&analysis.Pass{TypesInfo: info}, sel)
	if !ok || pkg != "io" || name != "ReadAll" {
		t.Fatalf("typed callee = %q %q %v", pkg, name, ok)
	}
	info.Uses[sel.Sel] = types.NewVar(token.NoPos, nil, "ReadAll", nil)
	if gotPkg, gotName, gotOK := callee(&analysis.Pass{TypesInfo: info}, sel); !gotOK || gotPkg != "x" || gotName != "ReadAll" {
		t.Fatalf("fallback callee = %q %q %v", gotPkg, gotName, gotOK)
	}
	info.Uses[sel.Sel] = fnNoPkg
	if gotPkg, gotName, gotOK := callee(&analysis.Pass{TypesInfo: info}, sel); !gotOK || gotPkg != "x" || gotName != "ReadAll" {
		t.Fatalf("nil-pkg fallback callee = %q %q %v", gotPkg, gotName, gotOK)
	}
	if _, _, ok := callee(&analysis.Pass{}, &ast.SelectorExpr{X: &ast.SelectorExpr{X: ast.NewIdent("a"), Sel: ast.NewIdent("b")}, Sel: ast.NewIdent("ReadAll")}); ok {
		t.Fatal("nested selector must not resolve")
	}
	if _, _, ok := syntacticCallee(&ast.BasicLit{Kind: token.STRING, Value: `"x"`}); ok {
		t.Fatal("literal must not resolve")
	}
	pkg, name, ok = syntacticCallee(&ast.Ident{Name: "ReadAll"})
	if !ok || pkg != "" || name != "ReadAll" {
		t.Fatalf("ident callee = %q %q %v", pkg, name, ok)
	}
	if !readAllCalls[qualified{"io/ioutil", "ReadAll"}] {
		t.Fatal("ioutil alias entry")
	}
}

func TestBoundedCallsAndTypes(t *testing.T) {
	pass := &analysis.Pass{}
	call := func(src string) ast.Expr {
		fset, f := parseFile(t, "p.go", src)
		var out ast.Expr
		ast.Inspect(f, func(n ast.Node) bool {
			if e, ok := n.(*ast.CallExpr); ok && out == nil {
				out = e
			}
			return true
		})
		_ = fset
		return out
	}
	for _, src := range []string{
		"package p; func f(){ io.LimitReader(nil,1) }",
		"package p; func f(){ http.MaxBytesReader(nil,nil,1) }",
		"package p; func f(){ bytes.NewReader(nil) }",
		"package p; func f(){ strings.NewReader(\"x\") }",
	} {
		if !isBoundedReader(pass, call(src), map[string]bool{}) {
			t.Errorf("bounded call not recognized: %s", src)
		}
	}
	if isBoundedReader(pass, call("package p; func f(){ other.NewReader(nil) }"), map[string]bool{}) {
		t.Fatal("other.NewReader must not be bounded")
	}
	if !isBoundedReader(pass, &ast.Ident{Name: "lim"}, map[string]bool{"lim": true}) {
		t.Fatal("bounded ident")
	}
	if isBoundedReader(pass, &ast.BasicLit{Kind: token.INT, Value: "1"}, map[string]bool{}) {
		t.Fatal("literal is not a reader")
	}
	if !isBoundedCalls(qualified{"net/http", "MaxBytesReader"}) || !isBoundedCalls(qualified{"http", "MaxBytesReader"}) {
		t.Fatal("MaxBytesReader package variants")
	}
	if isBoundedCalls(qualified{"io", "ReadAll"}) {
		t.Fatal("ReadAll is not a bounded constructor")
	}
}

func isBoundedCalls(q qualified) bool { return boundedCalls[q] }

func TestLimitedReaderLitVariants(t *testing.T) {
	ioPkg := types.NewPackage("io", "io")
	obj := types.NewTypeName(token.NoPos, ioPkg, "LimitedReader", nil)
	named := types.NewNamed(obj, types.NewStruct(nil, nil), nil)
	fset, f := parseFile(t, "p.go", `package p
func f(r any) {
	_ = &io.LimitedReader{}
	_ = &other.Reader{}
}
`)
	var lits []*ast.CompositeLit
	ast.Inspect(f, func(n ast.Node) bool {
		if lit, ok := n.(*ast.CompositeLit); ok {
			lits = append(lits, lit)
		}
		return true
	})
	if len(lits) != 2 {
		t.Fatalf("lits = %d", len(lits))
	}
	typed := &analysis.Pass{Fset: fset, TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{
		lits[0]: {Type: named},
		lits[1]: {Type: types.NewNamed(types.NewTypeName(token.NoPos, types.NewPackage("other", "other"), "Reader", nil), types.NewStruct(nil, nil), nil)},
	}}}
	if !isLimitedReaderLit(typed, lits[0]) || isLimitedReaderLit(typed, lits[1]) {
		t.Fatal("typed LimitedReader detection")
	}
	if !isLimitedReaderLit(&analysis.Pass{Fset: fset}, lits[0]) || isLimitedReaderLit(&analysis.Pass{Fset: fset}, lits[1]) {
		t.Fatal("syntactic LimitedReader detection")
	}
	if isLimitedReaderLit(&analysis.Pass{}, &ast.Ident{Name: "x"}) {
		t.Fatal("ident is not LimitedReader literal")
	}
	if isLimitedReaderLit(&analysis.Pass{Fset: fset}, &ast.CompositeLit{Type: &ast.SelectorExpr{X: &ast.SelectorExpr{X: ast.NewIdent("a"), Sel: ast.NewIdent("b")}, Sel: ast.NewIdent("LimitedReader")}}) {
		t.Fatal("nested selector type is not LimitedReader")
	}
	if isLimitedReaderLit(&analysis.Pass{Fset: fset}, &ast.CompositeLit{Type: &ast.SelectorExpr{X: ast.NewIdent("io"), Sel: ast.NewIdent("Reader")}}) {
		t.Fatal("io.Reader is not io.LimitedReader")
	}
	if isLimitedReaderLit(&analysis.Pass{Fset: fset}, &ast.CompositeLit{Type: &ast.SelectorExpr{X: ast.NewIdent("other"), Sel: ast.NewIdent("LimitedReader")}}) {
		t.Fatal("other.LimitedReader is not io.LimitedReader")
	}
	sel := &ast.SelectorExpr{X: &ast.SelectorExpr{X: ast.NewIdent("a"), Sel: ast.NewIdent("b")}, Sel: ast.NewIdent("Other")}
	if isLimitedReaderLit(&analysis.Pass{Fset: fset}, &ast.CompositeLit{Type: sel}) {
		t.Fatal("nested selector type is not LimitedReader")
	}
	empty := &analysis.Pass{Fset: fset, TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}}
	if !isLimitedReaderLit(empty, lits[0]) {
		t.Fatal("nil TypeOf falls back to syntax")
	}
	typePass := &analysis.Pass{Fset: fset, TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{
		lits[0]: {Type: named},
	}}}
	if !isLimitedReaderLit(typePass, lits[0]) {
		t.Fatal("typed path")
	}
}

func TestBufferDestVariants(t *testing.T) {
	bytesPkg := types.NewPackage("bytes", "bytes")
	stringsPkg := types.NewPackage("strings", "strings")
	otherPkg := types.NewPackage("other", "other")
	bufObj := types.NewTypeName(token.NoPos, bytesPkg, "Buffer", nil)
	bufNamed := types.NewNamed(bufObj, types.NewStruct(nil, nil), nil)
	builderObj := types.NewTypeName(token.NoPos, stringsPkg, "Builder", nil)
	builderNamed := types.NewNamed(builderObj, types.NewStruct(nil, nil), nil)
	otherObj := types.NewTypeName(token.NoPos, otherPkg, "Buffer", nil)
	otherNamed := types.NewNamed(otherObj, types.NewStruct(nil, nil), nil)
	noPkgNamed := types.NewNamed(types.NewTypeName(token.NoPos, nil, "Buffer", nil), types.NewStruct(nil, nil), nil)
	if !isBufferType(bufNamed) || !isBufferType(types.NewPointer(bufNamed)) {
		t.Fatal("bytes.Buffer and *bytes.Buffer")
	}
	if !isBufferType(builderNamed) || !isBufferType(types.NewPointer(builderNamed)) {
		t.Fatal("strings.Builder and *strings.Builder")
	}
	if isBufferType(otherNamed) || isBufferType(noPkgNamed) || isBufferType(types.Typ[types.Int]) {
		t.Fatal("non-buffer types")
	}
	if !isNamedType(bufNamed, "bytes", "Buffer") {
		t.Fatal("named type match")
	}
	if isNamedType(bufNamed, "bytes", "Other") || isNamedType(bufNamed, "other", "Buffer") {
		t.Fatal("named type mismatch")
	}
	if isNamedType(types.Typ[types.Int], "bytes", "Buffer") {
		t.Fatal("basic type is not named")
	}

	fset, f := parseFile(t, "p.go", `package p
import "bytes"
import "strings"
func f(r any) {
	var b bytes.Buffer
	var s strings.Builder
	_, _ = io.Copy(&b, r)
	_, _ = io.Copy(&s, r)
	_, _ = io.Copy(new(bytes.Buffer), r)
	_, _ = io.Copy(new(strings.Builder), r)
	_, _ = io.Copy(make(bytes.Buffer), r)
	_, _ = io.Copy(other.Copy, r)
	_, _ = io.Copy(-b, r)
}
`)
	var calls []*ast.CompositeLit
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && len(c.Args) > 0 && isCallName(c.Fun) == "io.Copy" {
			calls = append(calls, &ast.CompositeLit{Type: &ast.SelectorExpr{X: ast.NewIdent("bytes"), Sel: ast.NewIdent("Buffer")}})
		}
		return true
	})
	pass := &analysis.Pass{Fset: fset}
	for _, expr := range exprsOf(f) {
		_ = isBufferDest(pass, expr)
		_ = isBufferDest(&analysis.Pass{Fset: fset, TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}}, expr)
	}
	_ = calls
	if !syntacticBufferDest(&ast.UnaryExpr{Op: token.AND, X: &ast.CompositeLit{Type: &ast.SelectorExpr{X: ast.NewIdent("bytes"), Sel: ast.NewIdent("Buffer")}}}) {
		t.Fatal("syntactic &bytes.Buffer")
	}
	if !syntacticBufferDest(&ast.UnaryExpr{Op: token.AND, X: &ast.CompositeLit{Type: &ast.SelectorExpr{X: ast.NewIdent("strings"), Sel: ast.NewIdent("Builder")}}}) {
		t.Fatal("syntactic &strings.Builder")
	}
	if syntacticBufferDest(&ast.UnaryExpr{Op: token.SUB, X: &ast.Ident{Name: "x"}}) {
		t.Fatal("unary minus is not a buffer dest")
	}
	if !isNewBuffer(&ast.CallExpr{Fun: ast.NewIdent("new"), Args: []ast.Expr{&ast.SelectorExpr{X: ast.NewIdent("bytes"), Sel: ast.NewIdent("Buffer")}}}) {
		t.Fatal("new(bytes.Buffer)")
	}
	if isNewBuffer(&ast.CallExpr{Fun: ast.NewIdent("new"), Args: []ast.Expr{&ast.SelectorExpr{X: ast.NewIdent("other"), Sel: ast.NewIdent("Buffer")}}}) {
		t.Fatal("new(other.Buffer)")
	}
	if isNewBuffer(&ast.CallExpr{Fun: ast.NewIdent("new")}) || isNewBuffer(&ast.CallExpr{Fun: ast.NewIdent("new"), Args: []ast.Expr{&ast.Ident{Name: "x"}, &ast.Ident{Name: "y"}}}) {
		t.Fatal("new arg count")
	}
	if isNewBuffer(&ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("p"), Sel: ast.NewIdent("new")}, Args: []ast.Expr{&ast.SelectorExpr{X: ast.NewIdent("bytes"), Sel: ast.NewIdent("Buffer")}}}) {
		t.Fatal("selector new")
	}
	if isNewBuffer(&ast.CallExpr{Fun: ast.NewIdent("make"), Args: []ast.Expr{&ast.SelectorExpr{X: ast.NewIdent("bytes"), Sel: ast.NewIdent("Buffer")}}}) {
		t.Fatal("make is not new")
	}
	if !isBufferTypeExpr(&ast.CompositeLit{Type: &ast.SelectorExpr{X: ast.NewIdent("bytes"), Sel: ast.NewIdent("Buffer")}}) {
		t.Fatal("bytes.Buffer composite type")
	}
	if isBufferTypeExpr(&ast.Ident{Name: "Buffer"}) {
		t.Fatal("ident is not package selector")
	}
	if isBufferTypeExpr(&ast.SelectorExpr{X: &ast.SelectorExpr{X: ast.NewIdent("a"), Sel: ast.NewIdent("b")}, Sel: ast.NewIdent("Buffer")}) {
		t.Fatal("nested selector is not package type")
	}
	if syntaxPkgName(&ast.SelectorExpr{X: ast.NewIdent("other"), Sel: ast.NewIdent("Buffer")}, "bytes", "Buffer") {
		t.Fatal("wrong package")
	}
	if syntaxPkgName(&ast.SelectorExpr{X: ast.NewIdent("bytes"), Sel: ast.NewIdent("Other")}, "bytes", "Buffer") {
		t.Fatal("wrong name")
	}
	typedPass := &analysis.Pass{Fset: fset, TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}}
	if isBufferDest(typedPass, &ast.Ident{Name: "b"}) {
		t.Fatal("nil TypeOf falls back to syntax and finds no buffer")
	}
}

func isCallName(expr ast.Expr) string {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}
	return id.Name + "." + sel.Sel.Name
}

func exprsOf(f *ast.File) []ast.Expr {
	var out []ast.Expr
	ast.Inspect(f, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok {
			out = append(out, e)
		}
		return true
	})
	return out
}

func TestCopySourceArg(t *testing.T) {
	if i, ok := copySourceArg("Copy", 2); !ok || i != 1 {
		t.Fatalf("Copy = %d %v", i, ok)
	}
	if i, ok := copySourceArg("CopyBuffer", 3); !ok || i != 1 {
		t.Fatalf("CopyBuffer = %d %v", i, ok)
	}
	if _, ok := copySourceArg("Copy", 1); ok {
		t.Fatal("Copy wrong arity")
	}
	if _, ok := copySourceArg("CopyBuffer", 2); ok {
		t.Fatal("CopyBuffer wrong arity")
	}
	if _, ok := copySourceArg("Other", 2); ok {
		t.Fatal("other name")
	}
}
