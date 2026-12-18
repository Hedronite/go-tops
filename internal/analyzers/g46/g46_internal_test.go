package g46

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func newTestContext() *context {
	return &context{
		info: &types.Info{
			Types:      map[ast.Expr]types.TypeAndValue{},
			Uses:       map[*ast.Ident]types.Object{},
			Defs:       map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		},
		values:     map[types.Object][]ast.Expr{},
		splitBases: map[types.Object]bool{},
		relResults: map[types.Object]bool{},
		decoded:    map[types.Object]bool{},
	}
}

func symFunc(pkgPath, name string) (*types.Package, *types.Func) {
	pkg := types.NewPackage(pkgPath, pkgBase(pkgPath))
	sig := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	return pkg, types.NewFunc(token.NoPos, pkg, name, sig)
}

func pkgBase(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func strLit(s string) ast.Expr {
	return &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(s)}
}

func pkgCall(c *context, pkgPath, name string, args ...ast.Expr) *ast.CallExpr {
	_, fn := symFunc(pkgPath, name)
	sel := &ast.SelectorExpr{X: ast.NewIdent(pkgBase(pkgPath)), Sel: ast.NewIdent(name)}
	c.info.Uses[sel.Sel] = fn
	return &ast.CallExpr{Fun: sel, Args: args}
}

func testVar(name string) (*ast.Ident, *types.Var) {
	obj := types.NewVar(token.NoPos, types.NewPackage("example.com/x", "x"), name, types.Typ[types.String])
	id := ast.NewIdent(name)
	return id, obj
}

func TestCollectValueSpecAndAssign(t *testing.T) {
	c := newTestContext()
	aID, aObj := testVar("a")
	bID, bObj := testVar("b")
	c.info.Defs[aID] = aObj
	c.info.Defs[bID] = bObj
	c.collectValueSpec(&ast.ValueSpec{Names: []*ast.Ident{aID, bID}, Values: []ast.Expr{strLit("a"), strLit("b")}})
	if len(c.values[aObj]) != 1 || len(c.values[bObj]) != 1 {
		t.Fatalf("equal ValueSpec values = %v", c.values)
	}
	c.collectValueSpec(&ast.ValueSpec{Names: []*ast.Ident{aID}, Values: []ast.Expr{strLit("a"), strLit("b")}})
	if len(c.values[aObj]) != 1 {
		t.Fatal("mismatched ValueSpec recorded a value")
	}
	split := pkgCall(c, "path/filepath", "Split", strLit("/a/b"))
	c.collectValueSpec(&ast.ValueSpec{Names: []*ast.Ident{aID, bID}, Values: []ast.Expr{split}})
	if !c.splitBases[bObj] {
		t.Fatal("split base was not marked for ValueSpec")
	}

	c2 := newTestContext()
	xID, xObj := testVar("x")
	yID, yObj := testVar("y")
	c2.info.Uses[xID] = xObj
	c2.info.Uses[yID] = yObj
	c2.collectAssign(&ast.AssignStmt{Lhs: []ast.Expr{xID, yID}, Rhs: []ast.Expr{strLit("x"), strLit("y")}})
	if len(c2.values[xObj]) != 1 || len(c2.values[yObj]) != 1 {
		t.Fatalf("equal Assign values = %v", c2.values)
	}
	c2.collectAssign(&ast.AssignStmt{Lhs: []ast.Expr{}, Rhs: []ast.Expr{strLit("x")}})
	c2.collectAssign(&ast.AssignStmt{Lhs: []ast.Expr{xID, yID}, Rhs: []ast.Expr{strLit("x"), strLit("y"), strLit("z")}})
	if len(c2.values[xObj]) != 1 || len(c2.values[yObj]) != 1 {
		t.Fatalf("mismatched Assign recorded values = %v", c2.values)
	}
	c2.collectAssign(&ast.AssignStmt{Lhs: []ast.Expr{xID, yID}, Rhs: []ast.Expr{pkgCall(c2, "path/filepath", "Split", strLit("/a/b"))}})
	if !c2.splitBases[yObj] {
		t.Fatal("split base was not marked for AssignStmt")
	}
	c2.markTupleExtras([]types.Object{xObj}, split)
	c2.markTupleExtras([]types.Object{xObj, yObj}, strLit("not-split"))
	if len(c2.splitBases) != 1 {
		t.Fatalf("markTupleExtras marked non-split: %v", c2.splitBases)
	}
	before := len(c2.values[xObj])
	c2.recordBinding(nil, strLit("x"))
	c2.recordBinding(xObj, nil)
	if len(c2.values[xObj]) != before {
		t.Fatal("recordBinding recorded nil binding")
	}
	idx := &ast.IndexExpr{X: xID, Index: &ast.BasicLit{Kind: token.INT, Value: "0"}}
	if obj := c2.lhsObject(idx, token.ASSIGN); obj != nil {
		t.Fatal("non-ident LHS resolved")
	}
	defID := ast.NewIdent("d")
	defObj := types.NewVar(token.NoPos, nil, "d", types.Typ[types.Int])
	c2.info.Defs[defID] = defObj
	if c2.lhsObject(defID, token.DEFINE) != defObj {
		t.Fatal("DEFINE LHS did not resolve Defs")
	}
	if c2.lhsObject(ast.NewIdent("u"), token.ASSIGN) != nil {
		t.Fatal("unknown LHS resolved")
	}
	if c2.lhsObject(defID, token.DEFINE) != defObj {
		t.Fatal("DEFINE fallback failed")
	}
}

func TestDecodeHelpers(t *testing.T) {
	c := newTestContext()
	obj := types.NewVar(token.NoPos, types.NewPackage("example.com/x", "x"), "p", types.Typ[types.Int])
	id := ast.NewIdent("p")
	c.info.Uses[id] = obj
	and := &ast.UnaryExpr{Op: token.AND, X: id}
	if decodedArgObject(c.info, and) != obj {
		t.Fatal("decoded &ident not resolved")
	}
	if decodedArgObject(c.info, nil) != nil {
		t.Fatal("nil decode arg resolved")
	}
	if decodedArgObject(c.info, strLit("x")) != nil {
		t.Fatal("literal decode arg resolved")
	}
	if !decodePackage("encoding/json") || !decodePackage("encoding/xml") || !decodePackage("go.yaml.in/yaml/v3") {
		t.Fatal("decode package not recognized")
	}
	if decodePackage("net/http") {
		t.Fatal("http package recognized as decoder")
	}
	if _, ok := c.decodeArgIndex(nil); ok {
		t.Fatal("nil call decoded")
	}
	ciCtx := newTestContext()
	ciCtx.info.Uses[id] = obj
	args := pkgCall(ciCtx, "encoding/json", "Unmarshal", strLit("{}"), and)
	ciCtx.collectDecode(args)
	if !ciCtx.decoded[obj] {
		t.Fatal("Unmarshal object not marked decoded")
	}
	other := pkgCall(ciCtx, "encoding/json", "Marshal", and)
	ciCtx.collectDecode(other)
	c2 := newTestContext()
	short := &ast.CallExpr{Fun: ast.NewIdent("f"), Args: []ast.Expr{and}}
	if idx, ok := c2.decodeArgIndex(short); ok || idx != 0 {
		t.Fatalf("non-decoder call = %d, %v", idx, ok)
	}
	_, dec := symFunc("encoding/json", "Decode")
	sel := &ast.SelectorExpr{X: ast.NewIdent("d"), Sel: ast.NewIdent("Decode")}
	c2.info.Uses[sel.Sel] = dec
	if idx, ok := c2.decodeArgIndex(&ast.CallExpr{Fun: sel, Args: []ast.Expr{and}}); ok || idx != 0 {
		t.Fatal("unselected Decode treated as method")
	}
}

func TestCalleeAndFieldHelpers(t *testing.T) {
	empty := &context{}
	if _, ok := empty.callee(nil); ok {
		t.Fatal("nil call resolved")
	}
	if _, ok := empty.callee(&ast.CallExpr{}); ok {
		t.Fatal("nil info resolved")
	}
	c := newTestContext()
	if _, ok := c.callee(&ast.CallExpr{Fun: &ast.CompositeLit{}}); ok {
		t.Fatal("non-ident fun resolved")
	}
	badID := ast.NewIdent("bad")
	c.info.Uses[badID] = types.Universe.Lookup("make")
	if _, ok := c.callee(&ast.CallExpr{Fun: badID}); ok {
		t.Fatal("builtin call resolved")
	}
	_, pkgFn := symFunc("example.com/x", "F")
	sig, ok := pkgFn.Type().(*types.Signature)
	if !ok {
		t.Fatal("synthetic func has no signature")
	}
	nilPkg := types.NewFunc(token.NoPos, nil, "N", sig)
	nilID := ast.NewIdent("nilpkg")
	c.info.Uses[nilID] = nilPkg
	if _, ok := c.callee(&ast.CallExpr{Fun: nilID}); ok {
		t.Fatal("nil-pkg call resolved")
	}
	okID := ast.NewIdent("F")
	c.info.Uses[okID] = pkgFn
	if ci, ok := c.callee(&ast.CallExpr{Fun: okID}); !ok || ci.pkgPath != "example.com/x" || ci.name != "F" {
		t.Fatalf("package func = %+v, %v", ci, ok)
	}
	sel := &ast.SelectorExpr{X: ast.NewIdent("x"), Sel: ast.NewIdent("F")}
	if _, ok := c.selectorCallee(sel); ok {
		t.Fatal("unknown selector resolved")
	}
	c.info.Uses[sel.Sel] = nilPkg
	if _, ok := c.selectorCallee(sel); ok {
		t.Fatal("nil-pkg selector resolved")
	}
	c.info.Uses[sel.Sel] = pkgFn
	if ci, ok := c.selectorCallee(sel); !ok || ci.pkgPath != "example.com/x" || ci.isMethod {
		t.Fatalf("package selector = %+v, %v", ci, ok)
	}

	varObj := types.NewVar(token.NoPos, nil, "v", types.Typ[types.Int])
	vID := ast.NewIdent("v")
	c.info.Uses[vID] = varObj
	fieldSel := &ast.SelectorExpr{X: ast.NewIdent("s"), Sel: ast.NewIdent("v")}
	c.info.Uses[fieldSel.Sel] = varObj
	if obj := c.fieldObject(fieldSel); obj != varObj {
		t.Fatal("fieldObject missed Uses var")
	}
	otherSel := &ast.SelectorExpr{X: ast.NewIdent("s"), Sel: ast.NewIdent("f")}
	c.info.Uses[otherSel.Sel] = pkgFn
	if obj := c.fieldObject(otherSel); obj != nil {
		t.Fatal("fieldObject accepted non-var")
	}
	if obj := c.objectOfExpr(vID); obj != varObj {
		t.Fatal("objectOfExpr missed ident")
	}
	if obj := c.objectOfExpr(fieldSel); obj != varObj {
		t.Fatal("objectOfExpr missed selector")
	}
	if obj := c.objectOfExpr(strLit("x")); obj != nil {
		t.Fatal("objectOfExpr accepted literal")
	}
}

func TestStringConstAndArgHelpers(t *testing.T) {
	c := newTestContext()
	if _, ok := c.stringConstValue(nil); ok {
		t.Fatal("nil expr was constant")
	}
	if _, ok := (&context{}).stringConstValue(strLit("x")); ok {
		t.Fatal("nil info was constant")
	}
	if _, ok := c.stringConstValue(&ast.BasicLit{Kind: token.STRING, Value: `"bad`}); ok {
		t.Fatal("invalid literal was constant")
	}
	if _, ok := c.stringConstValue(&ast.BasicLit{Kind: token.INT, Value: "1"}); ok {
		t.Fatal("non-string literal was constant")
	}
	if s, ok := c.stringConstValue(strLit("ok")); !ok || s != "ok" {
		t.Fatalf("literal = %q, %v", s, ok)
	}
	const src = `package p
const text = "hello"
const number = 1
const number2 = number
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
	c2 := newTestContext()
	c2.info = info
	var textExpr, numExpr, numRef ast.Expr
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 || len(vs.Values) != 1 {
				continue
			}
			switch vs.Names[0].Name {
			case "text":
				textExpr = vs.Values[0]
			case "number":
				numExpr = vs.Values[0]
			case "number2":
				numRef = vs.Values[0]
			}
		}
	}
	if s, ok := c2.stringConstValue(textExpr); !ok || s != "hello" {
		t.Fatalf("const text = %q, %v", s, ok)
	}
	if _, ok := c2.stringConstValue(numExpr); ok {
		t.Fatal("numeric const was string")
	}
	if _, ok := c2.stringConstValue(numRef); ok {
		t.Fatal("numeric const reference was string")
	}
	if _, ok := c2.stringConstValue(ast.NewIdent("missing")); ok {
		t.Fatal("missing expr was string")
	}

	call := &ast.CallExpr{Args: []ast.Expr{strLit("a"), strLit("b")}}
	if argAt(nil, 0) != nil || argAt(call, -1) != nil || argAt(call, 2) != nil {
		t.Fatal("argAt returned out-of-range arg")
	}
	if argAt(call, 1) == nil {
		t.Fatal("argAt missed arg")
	}
	id, ok := unparen(&ast.ParenExpr{X: &ast.ParenExpr{X: ast.NewIdent("x")}}).(*ast.Ident)
	if !ok || id.Name != "x" {
		t.Fatal("unparen failed")
	}
}

func TestDirEntryAndNamedTypes(t *testing.T) {
	if isDirEntryType(nil) {
		t.Fatal("nil is DirEntry")
	}
	if isDirEntryType(types.Typ[types.Int]) {
		t.Fatal("int is DirEntry")
	}
	iface := types.NewInterfaceType(nil, nil).Complete()
	fsPkg := types.NewPackage("io/fs", "fs")
	osPkg := types.NewPackage("os", "os")
	otherPkg := types.NewPackage("example.com/x", "x")
	fsDir := types.NewNamed(types.NewTypeName(token.NoPos, fsPkg, "DirEntry", nil), iface, nil)
	osDir := types.NewNamed(types.NewTypeName(token.NoPos, osPkg, "DirEntry", nil), iface, nil)
	other := types.NewNamed(types.NewTypeName(token.NoPos, otherPkg, "DirEntry", nil), iface, nil)
	if !isDirEntryType(fsDir) || !isDirEntryType(types.NewPointer(fsDir)) || !isDirEntryType(osDir) {
		t.Fatal("DirEntry not recognized")
	}
	if isDirEntryType(other) {
		t.Fatal("other DirEntry recognized")
	}
	if !namedTypeIs(types.NewPointer(fsDir), "io/fs", "DirEntry") {
		t.Fatal("namedTypeIs missed pointer named type")
	}
	if namedTypeIs(nil, "io/fs", "DirEntry") || namedTypeIs(types.Typ[types.Int], "io/fs", "DirEntry") {
		t.Fatal("namedTypeIs accepted non-named")
	}
	if namedTypeIs(types.NewNamed(types.NewTypeName(token.NoPos, nil, "U", nil), iface, nil), "io/fs", "U") {
		t.Fatal("namedTypeIs accepted nil pkg")
	}
	if namedTypeIs(fsDir, "io/fs", "Other") || namedTypeIs(fsDir, "other/pkg", "DirEntry") {
		t.Fatal("namedTypeIs accepted wrong name or pkg")
	}
}

func TestSanitizedBaseAndTrusted(t *testing.T) {
	c := newTestContext()
	baseSel := pkgCall(c, "path/filepath", "Base", strLit("x"))
	if !c.isSanitizedBaseCall(baseSel) {
		t.Fatal("filepath.Base not sanitized base")
	}
	if !c.isSanitizedBaseCall(pkgCall(c, "path", "Base", strLit("x"))) {
		t.Fatal("path.Base not sanitized base")
	}
	if c.isSanitizedBaseCall(pkgCall(c, "path/filepath", "Join", strLit("x"))) {
		t.Fatal("Join reported sanitized base")
	}
	if c.isSanitizedBaseCall(&ast.CallExpr{Fun: ast.NewIdent("f")}) {
		t.Fatal("unresolved call reported sanitized base")
	}
	if c.isPkgCall(pkgCall(c, "path/filepath", "Other"), "path/filepath", "Split") {
		t.Fatal("isPkgCall matched wrong name")
	}
	if c.isPkgCall(pkgCall(c, "other/pkg", "Split"), "path/filepath", "Split") {
		t.Fatal("isPkgCall matched wrong package")
	}
	iface := types.NewInterfaceType(nil, nil).Complete()
	fsPkg := types.NewPackage("io/fs", "fs")
	fsDir := types.NewNamed(types.NewTypeName(token.NoPos, fsPkg, "DirEntry", nil), iface, nil)
	recvID := ast.NewIdent("e")
	c.info.Types[recvID] = types.TypeAndValue{Type: fsDir}
	if !c.isDirEntryNameMethod(calleeInfo{name: "Name", recvExpr: recvID}) {
		t.Fatal("DirEntry.Name method not sanitized base")
	}
	if c.isDirEntryNameMethod(calleeInfo{name: "Other", recvExpr: recvID}) {
		t.Fatal("unrelated method reported sanitized base")
	}

	obj := types.NewVar(token.NoPos, nil, "base", types.Typ[types.String])
	id := ast.NewIdent("base")
	c.info.Uses[id] = obj
	if c.isSanitizedBaseObject(id, map[types.Object]bool{}) {
		t.Fatal("empty base object reported sanitized")
	}
	c.splitBases[obj] = true
	if !c.isSanitizedBaseObject(id, map[types.Object]bool{}) {
		t.Fatal("split base object not sanitized")
	}
	if c.isSanitizedBaseObject(ast.NewIdent("missing"), map[types.Object]bool{}) {
		t.Fatal("missing base object sanitized")
	}
	o2 := types.NewVar(token.NoPos, nil, "o2", types.Typ[types.String])
	id2 := ast.NewIdent("o2")
	c.info.Uses[id2] = o2
	c.values[o2] = []ast.Expr{pkgCall(c, "path/filepath", "Base", strLit("x"))}
	if !c.isSanitizedBaseObject(id2, map[types.Object]bool{}) {
		t.Fatal("assigned base not sanitized")
	}
	if c.isSanitizedBaseObject(id2, map[types.Object]bool{o2: true}) {
		t.Fatal("visited base object sanitized")
	}
	o3 := types.NewVar(token.NoPos, nil, "o3", types.Typ[types.String])
	id3 := ast.NewIdent("o3")
	c.info.Uses[id3] = o3
	c.values[o3] = []ast.Expr{strLit("x")}
	if c.isSanitizedBaseObject(id3, map[types.Object]bool{}) {
		t.Fatal("assigned literal base sanitized")
	}

	if c.isTrustedInternal(nil, map[types.Object]bool{}) {
		t.Fatal("nil expr trusted")
	}
	if !c.isTrustedInternal(strLit("x"), map[types.Object]bool{}) {
		t.Fatal("constant trusted false")
	}
	rootID := ast.NewIdent("root")
	rootObj := types.NewVar(token.NoPos, nil, "root", types.Typ[types.String])
	c.info.Uses[rootID] = rootObj
	untrustedID := ast.NewIdent("userInput")
	untrustedObj := types.NewVar(token.NoPos, nil, "userInput", types.Typ[types.String])
	c.info.Uses[untrustedID] = untrustedObj
	if !c.isTrustedIdent(rootID, map[types.Object]bool{}) {
		t.Fatal("trusted name rejected")
	}
	if c.isTrustedIdent(untrustedID, map[types.Object]bool{}) {
		t.Fatal("untrusted name accepted")
	}
	if c.isTrustedIdent(ast.NewIdent("missing"), map[types.Object]bool{}) {
		t.Fatal("missing ident accepted")
	}
	c.values[rootObj] = []ast.Expr{rootID}
	if c.isTrustedIdent(rootID, map[types.Object]bool{rootObj: true}) {
		t.Fatal("cycle accepted")
	}
	if c.isTrustedIdent(rootID, map[types.Object]bool{}) {
		t.Fatal("self-cycle accepted")
	}
	c.values[rootObj] = []ast.Expr{strLit("ok")}
	if !c.isTrustedIdent(rootID, map[types.Object]bool{}) {
		t.Fatal("trusted assigned ident rejected")
	}
	c.values[rootObj] = []ast.Expr{untrustedID}
	if c.isTrustedIdent(rootID, map[types.Object]bool{}) {
		t.Fatal("untrusted assigned ident accepted")
	}

	if !c.isTrustedConcat(&ast.BinaryExpr{Op: token.ADD, X: strLit("a"), Y: strLit("b")}, map[types.Object]bool{}) {
		t.Fatal("trusted concat rejected")
	}
	if c.isTrustedConcat(&ast.BinaryExpr{Op: token.SUB, X: strLit("a"), Y: strLit("b")}, map[types.Object]bool{}) {
		t.Fatal("non-ADD binary accepted")
	}
	if c.isTrustedConcat(&ast.BinaryExpr{Op: token.ADD, X: strLit("a"), Y: untrustedID}, map[types.Object]bool{}) {
		t.Fatal("untrusted concat accepted")
	}
	if !c.isTrustedInternal(&ast.IndexExpr{X: strLit("a"), Index: strLit("b")}, map[types.Object]bool{}) {
		t.Fatal("trusted index rejected")
	}
	if c.isTrustedInternal(&ast.IndexExpr{X: strLit("a"), Index: untrustedID}, map[types.Object]bool{}) {
		t.Fatal("untrusted index accepted")
	}
	if c.isTrustedInternal(&ast.SelectorExpr{X: rootID, Sel: ast.NewIdent("Other")}, map[types.Object]bool{}) {
		t.Fatal("untrusted selector accepted")
	}
	if !c.isTrustedInternal(&ast.SelectorExpr{X: rootID, Sel: ast.NewIdent("Name")}, map[types.Object]bool{}) {
		t.Fatal("trusted selector rejected")
	}
}

func TestTrustedCallHelpers(t *testing.T) {
	c := newTestContext()
	trustedArg := strLit("ok")
	untrusted := ast.NewIdent("userInput")

	if !c.callTrusted(&ast.CallExpr{Fun: ast.NewIdent("unknown")}, map[types.Object]bool{}) {
		t.Fatal("unknown callee without args not trusted")
	}
	badArg := &ast.CallExpr{Fun: ast.NewIdent("f"), Args: []ast.Expr{untrusted}}
	if c.argsTrusted(badArg, map[types.Object]bool{}) {
		t.Fatal("untrusted args accepted")
	}
	if !c.argsTrusted(&ast.CallExpr{Args: []ast.Expr{trustedArg}}, map[types.Object]bool{}) {
		t.Fatal("trusted args rejected")
	}

	for _, name := range []string{"FromSlash", "Base"} {
		if !c.callTrusted(pkgCall(c, "path/filepath", name, untrusted), map[types.Object]bool{}) {
			t.Fatalf("filepath.%s rejected", name)
		}
	}
	for _, name := range []string{"Join", "Clean", "Dir", "ToSlash", "Other"} {
		if !c.callTrusted(pkgCall(c, "path/filepath", name, trustedArg), map[types.Object]bool{}) {
			t.Fatalf("filepath.%s with trusted arg rejected", name)
		}
		if c.callTrusted(pkgCall(c, "path/filepath", name, untrusted), map[types.Object]bool{}) {
			t.Fatalf("filepath.%s with untrusted arg accepted", name)
		}
	}
	if !c.callTrusted(pkgCall(c, "path", "Base", untrusted), map[types.Object]bool{}) {
		t.Fatal("path.Base rejected")
	}
	for _, name := range []string{"Join", "Clean", "Dir", "ToSlash", "Other"} {
		if !c.callTrusted(pkgCall(c, "path", name, trustedArg), map[types.Object]bool{}) {
			t.Fatalf("path.%s rejected", name)
		}
	}
	for _, name := range []string{"TempDir", "MkdirTemp", "UserHomeDir", "UserConfigDir", "Getwd"} {
		if !c.callTrusted(pkgCall(c, "os", name), map[types.Object]bool{}) {
			t.Fatalf("os.%s rejected", name)
		}
	}
	if c.callTrusted(pkgCall(c, "os", "Other", untrusted), map[types.Object]bool{}) {
		t.Fatal("os.Other with untrusted arg accepted")
	}
	if !c.callTrusted(pkgCall(c, "fmt", "Sprintf", untrusted), map[types.Object]bool{}) {
		t.Fatal("fmt.Sprintf rejected")
	}
	if c.callTrusted(pkgCall(c, "fmt", "Sprint", untrusted), map[types.Object]bool{}) {
		t.Fatal("fmt.Sprint accepted")
	}
	if !c.callTrusted(pkgCall(c, "example.com/x", "F", trustedArg), map[types.Object]bool{}) {
		t.Fatal("generic trusted call rejected")
	}
	if !c.methodTrusted(calleeInfo{name: "TempDir"}) {
		t.Fatal("TempDir method rejected")
	}
	if c.methodTrusted(calleeInfo{name: "Other"}) {
		t.Fatal("other method accepted")
	}
	iface := types.NewInterfaceType(nil, nil).Complete()
	fsPkg := types.NewPackage("io/fs", "fs")
	fsDir := types.NewNamed(types.NewTypeName(token.NoPos, fsPkg, "DirEntry", nil), iface, nil)
	recvID := ast.NewIdent("e")
	c.info.Types[recvID] = types.TypeAndValue{Type: fsDir}
	if !c.methodTrusted(calleeInfo{name: "Name", recvExpr: recvID}) {
		t.Fatal("DirEntry Name method rejected")
	}
	otherRecv := ast.NewIdent("x")
	c.info.Types[otherRecv] = types.TypeAndValue{Type: types.Typ[types.Int]}
	if c.methodTrusted(calleeInfo{name: "Name", recvExpr: otherRecv}) {
		t.Fatal("non-DirEntry Name method accepted")
	}
	if osTrusted("Other") || !osTrusted("TempDir") {
		t.Fatal("osTrusted wrong")
	}
}

func TestPathConfinedAndUnconfined(t *testing.T) {
	c := newTestContext()
	rootID := ast.NewIdent("root")
	rootObj := types.NewVar(token.NoPos, nil, "root", types.Typ[types.String])
	c.info.Uses[rootID] = rootObj
	relID := ast.NewIdent("rel")
	relObj := types.NewVar(token.NoPos, nil, "rel", types.Typ[types.String])
	c.info.Uses[relID] = relObj
	userID := ast.NewIdent("userInput")
	userObj := types.NewVar(token.NoPos, nil, "userInput", types.Typ[types.String])
	c.info.Uses[userID] = userObj
	guards := map[types.Object]bool{userObj: true}

	badJoin := pkgCall(c, "path/filepath", "Join", rootID, userID)
	goodJoin := pkgCall(c, "path/filepath", "Join", rootID, relID)
	if c.exprConfined(badJoin, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("untrusted join confined")
	}
	if !c.exprConfined(goodJoin, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("trusted join not confined")
	}
	if !c.exprConfined(goodJoin, guards, map[types.Object]bool{}) {
		t.Fatal("guarded join not confined")
	}
	if !c.exprUnconfinedDynamic(badJoin, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("untrusted join not unconfined dynamic")
	}
	if c.exprUnconfinedDynamic(goodJoin, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("trusted join reported unconfined")
	}
	if c.exprUnconfinedDynamic(nil, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("nil reported unconfined")
	}
	if c.exprConfined(nil, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("nil confined")
	}

	goodConcat := &ast.BinaryExpr{Op: token.ADD, X: &ast.BinaryExpr{Op: token.ADD, X: rootID, Y: strLit("/")}, Y: relID}
	badConcat := &ast.BinaryExpr{Op: token.ADD, X: &ast.BinaryExpr{Op: token.ADD, X: rootID, Y: strLit("/")}, Y: userID}
	if !c.exprConfined(goodConcat, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("trusted concat not confined")
	}
	if c.exprConfined(badConcat, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("untrusted concat confined")
	}
	if !c.exprUnconfinedDynamic(badConcat, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("untrusted concat not unconfined")
	}
	if c.exprUnconfinedDynamic(goodConcat, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("trusted concat unconfined")
	}
	if c.concatUnconfined(&ast.BinaryExpr{Op: token.SUB, X: rootID, Y: userID}, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("non-ADD concat unconfined")
	}
	if c.segmentSafe(nil, nil, map[types.Object]bool{}) {
		t.Fatal("nil segment safe")
	}
	if !c.segmentSafe(strLit("x"), nil, map[types.Object]bool{}) || !c.segmentSafe(rootID, nil, map[types.Object]bool{}) {
		t.Fatal("safe segment rejected")
	}
	if c.segmentSafe(userID, nil, map[types.Object]bool{}) {
		t.Fatal("untrusted segment safe")
	}
	if !c.segmentSafe(userID, guards, map[types.Object]bool{}) {
		t.Fatal("guarded segment rejected")
	}

	c.values[relObj] = []ast.Expr{strLit("ok")}
	if c.exprUnconfinedDynamic(relID, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("trusted variable unconfined")
	}
	if c.identUnconfined(ast.NewIdent("missing"), nil, map[types.Object]bool{}) {
		t.Fatal("missing ident unconfined")
	}
	if c.identUnconfined(relID, map[types.Object]bool{relObj: true}, map[types.Object]bool{}) {
		t.Fatal("guarded ident unconfined")
	}
	if c.identUnconfined(relID, map[types.Object]bool{}, map[types.Object]bool{relObj: true}) {
		t.Fatal("visited ident unconfined")
	}
	c.values[relObj] = []ast.Expr{badJoin}
	if !c.identUnconfined(relID, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("bad variable not unconfined")
	}
	if c.identUnconfined(relID, map[types.Object]bool{relObj: true}, map[types.Object]bool{}) {
		t.Fatal("guarded bad variable unconfined")
	}
	if !isConcat(&ast.BinaryExpr{Op: token.ADD, X: rootID, Y: relID}) ||
		isConcat(&ast.BinaryExpr{Op: token.SUB, X: rootID, Y: relID}) ||
		isConcat(rootID) {
		t.Fatal("isConcat wrong")
	}
	if !isPathPackage("path/filepath") || !isPathPackage("path") || isPathPackage("net/http") {
		t.Fatal("isPathPackage wrong")
	}

	cleanJoin := pkgCall(c, "path/filepath", "Clean", badJoin)
	if c.exprConfined(cleanJoin, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("unconfined Clean confined")
	}
	if !c.isPathWrapperCall(cleanJoin) || c.isPathWrapperCall(pkgCall(c, "path/filepath", "Base", badJoin)) {
		t.Fatal("isPathWrapperCall wrong")
	}
	if c.isPathWrapperCall(&ast.CallExpr{Fun: ast.NewIdent("missing")}) {
		t.Fatal("unknown call is path wrapper")
	}
	if !c.callUnconfined(cleanJoin, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("Clean wrapper not unconfined")
	}
	if c.callUnconfined(pkgCall(c, "net/http", "Get", userID), map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("non-path call unconfined")
	}
	if c.callUnconfined(pkgCall(c, "path/filepath", "Dir", rootID), map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("safe Dir wrapper unconfined")
	}
	if !c.joinUnconfined(badJoin, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("bad join not unconfined")
	}
	delete(c.values, relObj)
	if c.joinUnconfined(goodJoin, map[types.Object]bool{}, map[types.Object]bool{}) {
		t.Fatal("good join unconfined")
	}
	if !c.isJoinCall(goodJoin) || c.isJoinCall(&ast.CallExpr{Fun: ast.NewIdent("f")}) {
		t.Fatal("isJoinCall wrong")
	}
	if c.isJoinCall(pkgCall(c, "net/http", "Get", rootID)) {
		t.Fatal("non-join call is join")
	}
}

func TestTaintHelpers(t *testing.T) {
	c := newTestContext()
	if c.exprTainted(nil, map[types.Object]bool{}) {
		t.Fatal("nil tainted")
	}
	if c.exprTainted(strLit("x"), map[types.Object]bool{}) {
		t.Fatal("const tainted")
	}
	if c.exprTainted(pkgCall(c, "path/filepath", "Base", strLit("x")), map[types.Object]bool{}) {
		t.Fatal("sanitized Base tainted")
	}

	// Request-rooted selector and call.
	httpPkg := types.NewPackage("net/http", "http")
	reqType := types.NewNamed(types.NewTypeName(token.NoPos, httpPkg, "Request", nil), types.NewStruct(nil, nil), nil)
	reqObj := types.NewVar(token.NoPos, nil, "r", types.NewPointer(reqType))
	rID := ast.NewIdent("r")
	c.info.Uses[rID] = reqObj
	sel := &ast.SelectorExpr{X: rID, Sel: ast.NewIdent("URL")}
	if !c.exprTainted(sel, map[types.Object]bool{}) {
		t.Fatal("request selector not tainted")
	}
	methodSel := &ast.SelectorExpr{X: rID, Sel: ast.NewIdent("PathValue")}
	call := &ast.CallExpr{Fun: methodSel, Args: []ast.Expr{strLit("f")}}
	if !c.exprTainted(call, map[types.Object]bool{}) {
		t.Fatal("request method call not tainted")
	}

	// Archive header name.
	tarPkg := types.NewPackage("archive/tar", "tar")
	header := types.NewNamed(types.NewTypeName(token.NoPos, tarPkg, "Header", nil), types.NewStruct(nil, nil), nil)
	hObj := types.NewVar(token.NoPos, nil, "h", types.NewPointer(header))
	hID := ast.NewIdent("h")
	c.info.Uses[hID] = hObj
	if !c.isArchiveName(&ast.SelectorExpr{X: hID, Sel: ast.NewIdent("Name")}) {
		t.Fatal("tar.Header.Name not archive name")
	}
	if c.isArchiveName(&ast.SelectorExpr{X: hID, Sel: ast.NewIdent("Other")}) {
		t.Fatal("tar Header.Other reported archive name")
	}
	zipPkg := types.NewPackage("archive/zip", "zip")
	zf := types.NewNamed(types.NewTypeName(token.NoPos, zipPkg, "File", nil), types.NewStruct(nil, nil), nil)
	zfObj := types.NewVar(token.NoPos, nil, "f", types.NewPointer(zf))
	zfID := ast.NewIdent("f")
	c.info.Uses[zfID] = zfObj
	if !c.isArchiveName(&ast.SelectorExpr{X: zfID, Sel: ast.NewIdent("Name")}) {
		t.Fatal("zip.File.Name not archive name")
	}
	zfh := types.NewNamed(types.NewTypeName(token.NoPos, zipPkg, "FileHeader", nil), types.NewStruct(nil, nil), nil)
	zObj := types.NewVar(token.NoPos, nil, "fh", types.NewPointer(zfh))
	zID := ast.NewIdent("fh")
	c.info.Uses[zID] = zObj
	if !c.isArchiveName(&ast.SelectorExpr{X: zID, Sel: ast.NewIdent("Name")}) {
		t.Fatal("zip.FileHeader.Name not archive name")
	}
	if c.isArchiveName(&ast.SelectorExpr{X: rID, Sel: ast.NewIdent("Name")}) {
		t.Fatal("unrelated selector archive name")
	}

	// Decoded payload and variable propagation.
	pObj := types.NewVar(token.NoPos, nil, "p", types.Typ[types.String])
	pID := ast.NewIdent("p")
	c.info.Uses[pID] = pObj
	c.decoded[pObj] = true
	if !c.exprTainted(pID, map[types.Object]bool{}) {
		t.Fatal("decoded ident not tainted")
	}
	if !c.rootDecoded(&ast.SelectorExpr{X: pID, Sel: ast.NewIdent("Field")}) {
		t.Fatal("decoded selector root not tainted")
	}
	if c.rootDecoded(nil) || c.rootDecoded(&ast.BasicLit{}) {
		t.Fatal("nil/literal root decoded")
	}

	// Assignment propagation and binary/index/unary branches.
	vObj := types.NewVar(token.NoPos, nil, "v", types.Typ[types.String])
	vID := ast.NewIdent("v")
	c.info.Uses[vID] = vObj
	c.values[vObj] = []ast.Expr{pID}
	bin := &ast.BinaryExpr{Op: token.ADD, X: vID, Y: strLit("/x")}
	if !c.exprTainted(bin, map[types.Object]bool{}) {
		t.Fatal("tainted binary not tainted")
	}
	if !c.exprTainted(&ast.IndexExpr{X: vID, Index: strLit("0")}, map[types.Object]bool{}) {
		t.Fatal("tainted index not tainted")
	}
	if !c.exprTainted(&ast.UnaryExpr{Op: token.AND, X: vID}, map[types.Object]bool{}) {
		t.Fatal("tainted unary not tainted")
	}
	if c.exprTainted(&ast.BinaryExpr{Op: token.ADD, X: strLit("a"), Y: strLit("b")}, map[types.Object]bool{}) {
		t.Fatal("const binary tainted")
	}
	if c.identTainted(ast.NewIdent("missing"), map[types.Object]bool{}) {
		t.Fatal("missing ident tainted")
	}
	if c.identTainted(vID, map[types.Object]bool{vObj: true}) {
		t.Fatal("visited ident tainted")
	}
	join := pkgCall(c, "path/filepath", "Join", strLit("/srv"), vID)
	if !c.exprTainted(join, map[types.Object]bool{}) {
		t.Fatal("tainted join not tainted")
	}
	if c.callTainted(pkgCall(c, "path/filepath", "Join", strLit("/srv"), strLit("x")), map[types.Object]bool{}) {
		t.Fatal("safe join tainted")
	}
	if !c.taintEither(strLit("x"), vID, map[types.Object]bool{}) {
		t.Fatal("taintEither missed taint")
	}
	if c.taintEither(strLit("x"), strLit("y"), map[types.Object]bool{}) {
		t.Fatal("taintEither tainted consts")
	}
	if c.isRequestRooted(nil) || c.isRequestRooted(&ast.BasicLit{}) {
		t.Fatal("nil/literal request rooted")
	}

	// chainRoot branches.
	if chainRoot(c.info, rID) != reqObj {
		t.Fatal("chainRoot ident failed")
	}
	if chainRoot(c.info, &ast.SelectorExpr{X: &ast.SelectorExpr{X: rID, Sel: ast.NewIdent("URL")}, Sel: ast.NewIdent("Path")}) != reqObj {
		t.Fatal("chainRoot selector failed")
	}
	if chainRoot(c.info, call) != reqObj {
		t.Fatal("chainRoot call failed")
	}
	if chainRoot(c.info, &ast.IndexExpr{X: rID, Index: strLit("0")}) != reqObj {
		t.Fatal("chainRoot index failed")
	}
	if chainRoot(c.info, &ast.UnaryExpr{Op: token.AND, X: rID}) != reqObj {
		t.Fatal("chainRoot unary failed")
	}
	if chainRoot(c.info, &ast.BasicLit{}) != nil {
		t.Fatal("chainRoot literal non-nil")
	}
}

func TestGuardsAndAck(t *testing.T) {
	c := newTestContext()
	rootID, rootObj := testVar("root")
	pathID, pathObj := testVar("path")
	relID, relObj := testVar("rel")
	fullID, fullObj := testVar("full")
	c.info.Uses[rootID] = rootObj
	c.info.Uses[pathID] = pathObj
	c.info.Uses[relID] = relObj
	c.info.Uses[fullID] = fullObj
	c.relResults[relObj] = true

	body := &ast.BlockStmt{List: []ast.Stmt{
		&ast.ExprStmt{X: pkgCall(c, "path/filepath", "IsLocal", pathID)},
		&ast.ExprStmt{X: pkgCall(c, "path/filepath", "Rel", rootID, pathID)},
		&ast.ExprStmt{X: pkgCall(c, "strings", "Contains", relID, strLit(".."))},
		&ast.ExprStmt{X: pkgCall(c, "path/filepath", "Clean", fullID)},
		&ast.ExprStmt{X: pkgCall(c, "strings", "HasPrefix", fullID, rootID)},
		&ast.ExprStmt{X: pkgCall(c, "strings", "Other", pathID, strLit("x"))},
		&ast.ExprStmt{X: pkgCall(c, "net/http", "Get", pathID)},
	}}
	guards := c.collectGuards(body)
	if !guards[pathObj] || !guards[relObj] || !guards[fullObj] {
		t.Fatalf("guards = %v", guards)
	}

	g := &guardScan{c: c, guards: map[types.Object]bool{}}
	g.scanLit(&ast.BasicLit{Kind: token.STRING, Value: `".."`})
	if !g.hasDotDot {
		t.Fatal("dotdot literal not recorded")
	}
	g2 := &guardScan{c: c, guards: map[types.Object]bool{}}
	g2.scanLit(&ast.BasicLit{Kind: token.STRING, Value: `"x"`})
	if g2.hasDotDot {
		t.Fatal("plain literal recorded dotdot")
	}
	g3 := &guardScan{c: c, guards: map[types.Object]bool{}}
	g3.scanCall(pkgCall(c, "path/filepath", "Abs", fullID))
	if !g3.hasClean {
		t.Fatal("Abs not recorded as clean guard")
	}
	g4 := &guardScan{c: c, guards: map[types.Object]bool{}}
	g4.scanCall(pkgCall(c, "strings", "HasPrefix", fullID, rootID))
	if len(g4.prefixObjs) != 1 {
		t.Fatal("HasPrefix object not recorded")
	}
	g5 := &guardScan{c: c, guards: map[types.Object]bool{}}
	g5.scanStringsCall("Contains", pkgCall(c, "strings", "Contains", fullID, strLit("..")))
	if !g5.hasDotDot || len(g5.prefixObjs) != 1 {
		t.Fatal("Contains not scanned")
	}
	g6 := &guardScan{c: c, guards: map[types.Object]bool{}}
	g6.scanStringsCall("Other", pkgCall(c, "strings", "Other", fullID, strLit("..")))
	if g6.hasDotDot || len(g6.prefixObjs) != 0 {
		t.Fatal("unrelated strings call scanned")
	}
	g7 := &guardScan{c: c, guards: map[types.Object]bool{}}
	g7.scanFilepathCall("Rel", &ast.CallExpr{Args: []ast.Expr{rootID}})
	if len(g7.relPaths) != 0 {
		t.Fatal("Rel without path object recorded")
	}
	if containsDotDot(c, nil) {
		t.Fatal("nil contains dotdot")
	}
	if containsDotDot(c, strLit("x")) {
		t.Fatal("plain literal contained dotdot")
	}
	if !containsDotDot(c, strLit("..")) {
		t.Fatal("dotdot literal not detected")
	}

	// Ack lines and coverage.
	fset := token.NewFileSet()
	file := fset.AddFile("x.go", 1, 100)
	file.SetLines([]int{0, 10, 20, 30, 40})
	pass := &analysis.Pass{Fset: fset, TypesInfo: c.info, Analyzer: Analyzer}
	c.pass = pass
	if hasAckAt(pass, map[int]bool{}, file.Pos(5)) {
		t.Fatal("empty acks matched")
	}
	ackLines := map[int]bool{1: true, 3: true}
	if !hasAckAt(pass, ackLines, file.Pos(5)) {
		t.Fatal("ack on line not matched")
	}
	if !hasAckAt(pass, ackLines, file.Pos(15)) {
		t.Fatal("ack on previous line not matched")
	}
	sinkPos := file.Pos(5)
	if !c.ackCovered(map[int]bool{1: true}, strLit("x"), sinkPos, map[types.Object]bool{}) {
		t.Fatal("sink ack not covered")
	}
	expr := &ast.BasicLit{Kind: token.STRING, Value: `"x"`, ValuePos: file.Pos(25)}
	if !c.ackCovered(map[int]bool{3: true}, expr, file.Pos(5), map[types.Object]bool{}) {
		t.Fatal("expr ack not covered")
	}
	if c.ackCovered(map[int]bool{}, strLit("x"), token.NoPos, map[types.Object]bool{}) {
		t.Fatal("no ack reported covered")
	}
	litPos := file.Pos(35)
	ackObj := types.NewVar(token.NoPos, nil, "a", types.Typ[types.String])
	ackID := ast.NewIdent("a")
	c.info.Uses[ackID] = ackObj
	c.values[ackObj] = []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: `"x"`, ValuePos: litPos}}
	if !c.ackCovered(map[int]bool{4: true}, ackID, file.Pos(5), map[types.Object]bool{}) {
		t.Fatal("ident value ack not covered")
	}
	c.values[ackObj] = []ast.Expr{ackID}
	if c.ackCovered(map[int]bool{4: true}, ackID, file.Pos(5), map[types.Object]bool{}) {
		t.Fatal("cycle ack covered")
	}
	if c.identAckCovered(ackLines, ast.NewIdent("missing"), sinkPos, map[types.Object]bool{}) {
		t.Fatal("missing ident ack covered")
	}

	commentPos := file.Pos(45)
	f := &ast.File{Comments: []*ast.CommentGroup{{List: []*ast.Comment{{Slash: commentPos, Text: "//tops:ack G-46 validated upstream name"}}}}}
	lines := c.ackLines(f)
	if !lines[5] {
		t.Fatalf("ackLines = %v", lines)
	}
}
