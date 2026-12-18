package g31

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"testing"
)

func TestClassifyHost(t *testing.T) {
	tests := []struct {
		host string
		want targetClass
	}{
		{"", targetLocal},
		{"localhost", targetLocal},
		{"LOCALHOST", targetLocal},
		{"127.0.0.1", targetLocal},
		{"[::1]", targetLocal},
		{"0.0.0.0", targetLocal},
		{"example.com", targetExternal},
		{"203.0.113.10", targetExternal},
		{"::1", targetLocal},
	}
	for _, tt := range tests {
		if got := classifyHost(tt.host); got != tt.want {
			t.Errorf("classifyHost(%q) = %v, want %v", tt.host, got, tt.want)
		}
	}
}

func TestClassifyURLString(t *testing.T) {
	tests := []struct {
		s    string
		want targetClass
	}{
		{"", targetUnknown},
		{"   ", targetUnknown},
		{"https://example.com/api", targetExternal},
		{" http://127.0.0.1:8080/x ", targetLocal},
		{"http://localhost:8080", targetLocal},
		{"http://[::1]:8080/x", targetLocal},
		{"http://", targetUnknown},
		{"://example.com", targetExternal},
		{"http://[::1]:namedport", targetLocal},
		{"//example.com/x", targetExternal},
		{"//", targetUnknown},
		{"/relative/path", targetUnknown},
		{"./relative/path", targetUnknown},
		{"example.com/path", targetExternal},
		{"localhost:8080/path", targetLocal},
		{"?query", targetUnknown},
		{"#frag", targetUnknown},
	}
	for _, tt := range tests {
		if got := classifyURLString(tt.s); got != tt.want {
			t.Errorf("classifyURLString(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestClassifyAddrString(t *testing.T) {
	tests := []struct {
		s    string
		want targetClass
	}{
		{"", targetUnknown},
		{"   ", targetUnknown},
		{"http://example.com", targetExternal},
		{"/tmp/socket", targetLocal},
		{"./socket", targetLocal},
		{"127.0.0.1:80", targetLocal},
		{"localhost:80", targetLocal},
		{":0", targetLocal},
		{"[::1]:80", targetLocal},
		{"example.com:80", targetExternal},
		{"example.com:", targetExternal},
		{"8.8.8.8:53", targetExternal},
		{"::1", targetLocal},
		{"203.0.113.10", targetExternal},
		{"unbracketed:ipv6:form", targetExternal},
		{"localhost:80:extra", targetLocal},
		{"localhost", targetLocal},
	}
	for _, tt := range tests {
		if got := classifyAddrString(tt.s); got != tt.want {
			t.Errorf("classifyAddrString(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestClassifyTargetString(t *testing.T) {
	if got := classifyTargetString("", modeURL); got != targetUnknown {
		t.Errorf("empty = %v, want unknown", got)
	}
	if got := classifyTargetString("localhost:80", modeAddr); got != targetLocal {
		t.Errorf("addr localhost = %v, want local", got)
	}
	if got := classifyTargetString("example.com", modeHost); got != targetExternal {
		t.Errorf("host example.com = %v, want external", got)
	}
	if got := classifyTargetString("https://example.com", modeRequest); got != targetUnknown {
		t.Errorf("request mode = %v, want unknown", got)
	}
}

func TestStringConstValue(t *testing.T) {
	if _, ok := stringConstValue(nil, ast.NewIdent("x")); ok {
		t.Fatal("nil info reported a constant")
	}
	if _, ok := stringConstValue(&types.Info{}, nil); ok {
		t.Fatal("nil expr reported a constant")
	}
	lit := &ast.BasicLit{Kind: token.STRING, Value: `"hello"`}
	if s, ok := stringConstValue(&types.Info{}, lit); !ok || s != "hello" {
		t.Fatalf("literal = %q, %v", s, ok)
	}
	bad := &ast.BasicLit{Kind: token.STRING, Value: `"unterminated`}
	if _, ok := stringConstValue(&types.Info{}, bad); ok {
		t.Fatal("bad literal reported a constant")
	}

	const src = `package p

const text = "https://example.com"
const number = 42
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
	var textExpr, numberExpr ast.Expr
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
				numberExpr = vs.Values[0]
			}
		}
	}
	if s, ok := stringConstValue(info, textExpr); !ok || s != "https://example.com" {
		t.Fatalf("const text = %q, %v", s, ok)
	}
	if _, ok := stringConstValue(info, numberExpr); ok {
		t.Fatal("numeric constant reported as string")
	}
	missing := ast.NewIdent("missing")
	if _, ok := stringConstValue(info, missing); ok {
		t.Fatal("missing expr reported as string")
	}
}

func TestTargetClassOfNil(t *testing.T) {
	c := &context{info: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}}
	if got := c.targetClassOf(nil, modeURL); got != targetUnknown {
		t.Fatalf("nil target = %v, want unknown", got)
	}
	if got := c.targetClassOf(&ast.BasicLit{Kind: token.STRING, Value: `"http://localhost:80"`}, modeURL); got != targetLocal {
		t.Fatalf("literal target = %v, want local", got)
	}
}

func TestBubbleAndRangeHelpers(t *testing.T) {
	r := bubbleRange{start: 10, end: 20}
	if !insideBubble([]bubbleRange{r}, 10) {
		t.Fatal("bubble start not inside")
	}
	if !insideBubble([]bubbleRange{r}, 19) {
		t.Fatal("bubble interior not inside")
	}
	if insideBubble([]bubbleRange{r}, 20) {
		t.Fatal("bubble end inside")
	}
	if insideBubble([]bubbleRange{r}, 9) {
		t.Fatal("position before bubble inside")
	}
	if insideBubble(nil, 10) {
		t.Fatal("nil bubbles contained position")
	}
	lit := &ast.FuncLit{Body: &ast.BlockStmt{}}
	if _, ok := bubbleArgRange(lit); !ok {
		t.Fatal("func literal produced no bubble range")
	}
	if _, ok := bubbleArgRange(ast.NewIdent("helper")); ok {
		t.Fatal("ident produced a bubble range")
	}
	if _, ok := bubbleArgRange(&ast.FuncLit{}); ok {
		t.Fatal("func literal without body produced a bubble range")
	}
}

func TestArgHelpersAndUnixNetwork(t *testing.T) {
	call := &ast.CallExpr{Args: []ast.Expr{ast.NewIdent("a"), ast.NewIdent("b")}}
	if argAt(call, 0) == nil || argAt(call, 1) == nil {
		t.Fatal("argAt missed present args")
	}
	if argAt(call, 2) != nil || argAt(call, -1) != nil || argAt(nil, 0) != nil {
		t.Fatal("argAt returned out-of-range arg")
	}
	if lastArg(call) == nil {
		t.Fatal("lastArg missed present arg")
	}
	if lastArg(&ast.CallExpr{}) != nil || lastArg(nil) != nil {
		t.Fatal("lastArg returned missing arg")
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if isUnixNetwork(info, nil) {
		t.Fatal("nil network reported unix")
	}
	if !isUnixNetwork(info, &ast.BasicLit{Kind: token.STRING, Value: `"unix"`}) {
		t.Fatal("unix literal not recognized")
	}
	if !isUnixNetwork(info, &ast.BasicLit{Kind: token.STRING, Value: `"unixpacket"`}) {
		t.Fatal("unixpacket literal not recognized")
	}
	if isUnixNetwork(info, &ast.BasicLit{Kind: token.STRING, Value: `"tcp"`}) {
		t.Fatal("tcp reported unix")
	}
}

func stringLit(s string) ast.Expr {
	return &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(s)}
}

func newTestContext() *context {
	return &context{
		info: &types.Info{
			Types:      map[ast.Expr]types.TypeAndValue{},
			Uses:       map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		},
		values:  map[types.Object][]ast.Expr{},
		reqURLs: map[types.Object][]ast.Expr{},
	}
}

func syntheticFunc(pkgPath, name string) (*types.Package, *types.Func) {
	pkg := types.NewPackage(pkgPath, pathBase(pkgPath))
	sig := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	return pkg, types.NewFunc(token.NoPos, pkg, name, sig)
}

func pathBase(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func TestCalleeAndMethodEdges(t *testing.T) {
	empty := &context{}
	if _, ok := empty.callee(nil); ok {
		t.Fatal("nil call resolved")
	}
	if _, ok := empty.callee(&ast.CallExpr{}); ok {
		t.Fatal("nil info resolved")
	}
	c := newTestContext()
	builtin := ast.NewIdent("make")
	c.info.Uses[builtin] = types.Universe.Lookup("make")
	if _, ok := c.callee(&ast.CallExpr{Fun: builtin}); ok {
		t.Fatal("builtin call resolved as func")
	}
	nonIdent := &ast.CompositeLit{}
	if _, ok := c.callee(&ast.CallExpr{Fun: nonIdent}); ok {
		t.Fatal("non-ident fun resolved")
	}
	_, nilPkgFn := syntheticFunc("example.com/x", "F")
	nilPkgSig, ok := nilPkgFn.Type().(*types.Signature)
	if !ok {
		t.Fatal("synthetic func has no signature")
	}
	nilPkgFn = types.NewFunc(token.NoPos, nil, "F", nilPkgSig)
	nilID := ast.NewIdent("nilpkg")
	c.info.Uses[nilID] = nilPkgFn
	if _, ok := c.callee(&ast.CallExpr{Fun: nilID}); ok {
		t.Fatal("nil-pkg func resolved")
	}
	_, pkgFn := syntheticFunc("example.com/x", "G")
	okID := ast.NewIdent("G")
	c.info.Uses[okID] = pkgFn
	if ci, ok := c.callee(&ast.CallExpr{Fun: okID}); !ok || ci.pkgPath != "example.com/x" || ci.name != "G" {
		t.Fatalf("package func = %+v, %v", ci, ok)
	}

	sel := &ast.SelectorExpr{X: ast.NewIdent("x"), Sel: ast.NewIdent("F")}
	sel.Sel = ast.NewIdent("F")
	if _, ok := c.selectorCallee(sel); ok {
		t.Fatal("unknown selector resolved")
	}
	c.info.Uses[sel.Sel] = nilPkgFn
	if _, ok := c.selectorCallee(sel); ok {
		t.Fatal("nil-pkg selector resolved")
	}
	c.info.Uses[sel.Sel] = pkgFn
	if ci, ok := c.selectorCallee(sel); !ok || ci.pkgPath != "example.com/x" || ci.isMethod {
		t.Fatalf("package selector = %+v, %v", ci, ok)
	}

	noRecv := types.NewFunc(token.NoPos, pkgFn.Pkg(), "NoRecv", types.NewSignatureType(nil, nil, nil, nil, nil, false))
	if got := methodReceiverName(noRecv); got != "" {
		t.Fatalf("methodReceiverName(no receiver) = %q, want empty", got)
	}
	if namedTypeName(nil) != "" || namedTypeName(types.Typ[types.Int]) != "" {
		t.Fatal("non-named type produced a name")
	}
	_, named := syntheticFunc("example.com/x", "Fn")
	if got := namedTypeName(named.Type()); got != "" {
		t.Fatalf("signature produced name %q", got)
	}
}

func TestLocalAddressHelpers(t *testing.T) {
	c := newTestContext()
	for _, name := range []string{"NewServer", "NewTLSServer", "NewUnstartedServer"} {
		_, fn := syntheticFunc("net/http/httptest", name)
		sel := &ast.SelectorExpr{X: ast.NewIdent("httptest"), Sel: ast.NewIdent(name)}
		c.info.Uses[sel.Sel] = fn
		if !c.isLocalProducerCall(&ast.CallExpr{Fun: sel}) {
			t.Fatalf("httptest.%s not local producer", name)
		}
	}
	_, listen := syntheticFunc("net", "Listen")
	sel := &ast.SelectorExpr{X: ast.NewIdent("net"), Sel: ast.NewIdent("Listen")}
	c.info.Uses[sel.Sel] = listen
	if !c.isLocalProducerCall(&ast.CallExpr{Fun: sel}) {
		t.Fatal("net.Listen not local producer")
	}
	_, dial := syntheticFunc("net", "Dial")
	dialSel := &ast.SelectorExpr{X: ast.NewIdent("net"), Sel: ast.NewIdent("Dial")}
	c.info.Uses[dialSel.Sel] = dial
	if c.isLocalProducerCall(&ast.CallExpr{Fun: dialSel}) {
		t.Fatal("net.Dial treated as local producer")
	}
	_, other := syntheticFunc("net/http/httptest", "NewClient")
	otherSel := &ast.SelectorExpr{X: ast.NewIdent("httptest"), Sel: ast.NewIdent("NewClient")}
	c.info.Uses[otherSel.Sel] = other
	if c.isLocalProducerCall(&ast.CallExpr{Fun: otherSel}) {
		t.Fatal("unrelated httptest call treated as local producer")
	}
	if c.isLocalProducerCall(&ast.CallExpr{Fun: ast.NewIdent("helper")}) {
		t.Fatal("unresolved call treated as local producer")
	}

	_, newServer := syntheticFunc("net/http/httptest", "NewServer")
	producerSel := &ast.SelectorExpr{X: ast.NewIdent("httptest"), Sel: ast.NewIdent("NewServer")}
	c.info.Uses[producerSel.Sel] = newServer
	serverObj := types.NewVar(token.NoPos, types.NewPackage("example.com/x", "x"), "srv", types.Typ[types.Int])
	srvID := ast.NewIdent("srv")
	c.info.Uses[srvID] = serverObj
	c.values[serverObj] = []ast.Expr{&ast.CallExpr{Fun: producerSel}}
	srvURL := &ast.SelectorExpr{X: srvID, Sel: ast.NewIdent("URL")}
	if !c.isLocalAddrExpr(srvURL, map[types.Object]bool{}) {
		t.Fatal("srv.URL not local address")
	}
	if c.isLocalAddrExpr(nil, map[types.Object]bool{}) {
		t.Fatal("nil expr reported local address")
	}
	if c.isLocalAddrExpr(ast.NewIdent("unknown"), map[types.Object]bool{}) {
		t.Fatal("unknown ident reported local address")
	}
	if c.isLocalAddrExpr(&ast.CallExpr{Fun: ast.NewIdent("helper")}, map[types.Object]bool{}) {
		t.Fatal("helper call reported local address")
	}
	cycleObj := types.NewVar(token.NoPos, types.NewPackage("example.com/x", "x"), "cycle", types.Typ[types.Int])
	cycleID := ast.NewIdent("cycle")
	c.info.Uses[cycleID] = cycleObj
	c.values[cycleObj] = []ast.Expr{cycleID}
	if c.isLocalAddrExpr(cycleID, map[types.Object]bool{}) {
		t.Fatal("cycle reported local address")
	}
}

func TestTargetClassHelpers(t *testing.T) {
	c := newTestContext()
	sub := &ast.BinaryExpr{Op: token.SUB, X: stringLit("https://example.com"), Y: stringLit("x")}
	if got := c.targetClassOf(sub, modeURL); got != targetUnknown {
		t.Fatalf("non-ADD binary = %v, want unknown", got)
	}
	concat := &ast.BinaryExpr{Op: token.ADD, X: ast.NewIdent("unknown"), Y: stringLit("https://example.com")}
	if got := c.targetClassOf(concat, modeURL); got != targetExternal {
		t.Fatalf("concat right external = %v, want external", got)
	}
	mixed := c.combineClasses([]ast.Expr{stringLit("http://localhost:80"), stringLit("https://example.com")}, modeURL, map[types.Object]bool{})
	if mixed != targetUnknown {
		t.Fatalf("mixed classes = %v, want unknown", mixed)
	}
	same := c.combineClasses([]ast.Expr{stringLit("http://localhost:80"), stringLit("http://127.0.0.1:81")}, modeURL, map[types.Object]bool{})
	if same != targetLocal {
		t.Fatalf("same classes = %v, want local", same)
	}
	if got := c.combineClasses(nil, modeURL, map[types.Object]bool{}); got != targetUnknown {
		t.Fatalf("empty classes = %v, want unknown", got)
	}
	unknown := c.combineClasses([]ast.Expr{ast.NewIdent("missing")}, modeURL, map[types.Object]bool{})
	if unknown != targetUnknown {
		t.Fatalf("unknown expr = %v, want unknown", unknown)
	}
	obj := types.NewVar(token.NoPos, types.NewPackage("example.com/x", "x"), "u", types.Typ[types.String])
	id := ast.NewIdent("u")
	c.info.Uses[id] = obj
	if got := c.classifyTarget(id, modeURL, map[types.Object]bool{obj: true}); got != targetUnknown {
		t.Fatalf("visited object = %v, want unknown", got)
	}
	c.values[obj] = []ast.Expr{stringLit("https://example.com")}
	if got := c.classifyTarget(id, modeURL, map[types.Object]bool{}); got != targetExternal {
		t.Fatalf("object value = %v, want external", got)
	}
}

func TestRequestClassifyEdges(t *testing.T) {
	if got := (&context{}).classifyRequest(ast.NewIdent("r"), map[types.Object]bool{}); got != targetUnknown {
		t.Fatalf("nil info request = %v", got)
	}
	c := newTestContext()
	if got := c.classifyRequest(stringLit("x"), map[types.Object]bool{}); got != targetUnknown {
		t.Fatalf("non-ident request = %v", got)
	}
	id := ast.NewIdent("req")
	if got := c.classifyRequest(id, map[types.Object]bool{}); got != targetUnknown {
		t.Fatalf("unknown request object = %v", got)
	}
	obj := types.NewVar(token.NoPos, types.NewPackage("example.com/x", "x"), "req", types.Typ[types.Int])
	c.info.Uses[id] = obj
	if got := c.classifyRequest(id, map[types.Object]bool{obj: true}); got != targetUnknown {
		t.Fatalf("visited request = %v", got)
	}
	c.reqURLs[obj] = []ast.Expr{stringLit("https://example.com")}
	if got := c.classifyRequest(id, map[types.Object]bool{}); got != targetExternal {
		t.Fatalf("request URL = %v, want external", got)
	}
}

func TestNewRequestURLArgEdges(t *testing.T) {
	c := newTestContext()
	if _, ok := c.newRequestURLArg(ast.NewIdent("x")); ok {
		t.Fatal("non-call gave a request URL")
	}
	if _, ok := c.newRequestURLArg(&ast.CallExpr{Fun: ast.NewIdent("unknown")}); ok {
		t.Fatal("unresolved call gave a request URL")
	}
	_, newReq := syntheticFunc("net/http", "NewRequest")
	newReqSel := &ast.SelectorExpr{X: ast.NewIdent("http"), Sel: ast.NewIdent("NewRequest")}
	c.info.Uses[newReqSel.Sel] = newReq
	call := &ast.CallExpr{Fun: newReqSel, Args: []ast.Expr{ast.NewIdent("GET"), ast.NewIdent("https://example.com"), nil}}
	if arg, ok := c.newRequestURLArg(call); !ok || arg == nil {
		t.Fatal("NewRequest URL not found")
	}
	short := &ast.CallExpr{Fun: newReqSel}
	if _, ok := c.newRequestURLArg(short); ok {
		t.Fatal("short NewRequest gave a URL")
	}
	_, newCtx := syntheticFunc("net/http", "NewRequestWithContext")
	newCtxSel := &ast.SelectorExpr{X: ast.NewIdent("http"), Sel: ast.NewIdent("NewRequestWithContext")}
	c.info.Uses[newCtxSel.Sel] = newCtx
	ctxCall := &ast.CallExpr{Fun: newCtxSel, Args: []ast.Expr{ast.NewIdent("ctx"), ast.NewIdent("GET"), ast.NewIdent("https://example.com"), nil}}
	if arg, ok := c.newRequestURLArg(ctxCall); !ok || arg == nil {
		t.Fatal("NewRequestWithContext URL not found")
	}
	if _, ok := c.newRequestURLArg(&ast.CallExpr{Fun: newCtxSel}); ok {
		t.Fatal("short NewRequestWithContext gave a URL")
	}
	_, other := syntheticFunc("net/http", "Other")
	otherSel := &ast.SelectorExpr{X: ast.NewIdent("http"), Sel: ast.NewIdent("Other")}
	c.info.Uses[otherSel.Sel] = other
	if _, ok := c.newRequestURLArg(&ast.CallExpr{Fun: otherSel}); ok {
		t.Fatal("unrelated http call gave a URL")
	}
}

func TestRecordBindingAndAllSynctestZero(t *testing.T) {
	c := newTestContext()
	obj := types.NewVar(token.NoPos, types.NewPackage("example.com/x", "x"), "v", types.Typ[types.String])
	c.recordBinding(nil, stringLit("x"))
	c.recordBinding(obj, nil)
	if len(c.values) != 0 {
		t.Fatalf("nil binding recorded values: %v", c.values)
	}
	c.recordBinding(obj, stringLit("https://example.com"))
	if len(c.values[obj]) != 1 {
		t.Fatalf("binding values = %v", c.values)
	}
	if c.allSynctestFile(&ast.File{Name: ast.NewIdent("p")}) {
		t.Fatal("file with no tests reported all-synctest")
	}
}
