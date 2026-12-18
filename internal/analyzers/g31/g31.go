// Package g31 implements G-31: tests do not depend on wall clock, live
// network, or unseeded randomness.
//
// It inspects non-generated *_test.go files only and enforces the three
// clauses of V030-R4: live non-loopback network calls, top-level math/rand and
// math/rand/v2 generators plus time-seeded sources, and real-clock wait loops
// outside a testing/synctest bubble. G-31 is severity R, so //tops:ack does not
// suppress a finding.
package g31

import (
	"go/ast"
	"go/token"
	"go/types"
	"net"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	diagNetwork  = "test uses live non-loopback network %s; use httptest, loopback, unix, or a local listener (G-31)"
	diagRand     = "test uses unseeded global randomness %s; use an explicitly seeded rand.Rand or crypto/rand (G-31)"
	diagRandSeed = "test seeds a random source from the wall clock %s; use an explicit deterministic seed (G-31)"
	diagClock    = "test waits with the wall clock outside testing/synctest; use a synctest bubble or a bounded timeout guard (G-31)"
)

// Analyzer reports non-deterministic tests under G-31.
var Analyzer = &analysis.Analyzer{
	Name: "g31",
	Doc:  "flags live non-loopback network, unseeded global randomness, and real-clock wait loops in tests (G-31)",
	Run:  run,
}

type targetClass int

const (
	targetUnknown targetClass = iota
	targetLocal
	targetExternal
)

type targetMode int

const (
	modeURL targetMode = iota
	modeAddr
	modeHost
	modeRequest
)

type bubbleRange struct {
	start token.Pos
	end   token.Pos
}

type context struct {
	pass    *analysis.Pass
	info    *types.Info
	files   []*ast.File
	values  map[types.Object][]ast.Expr
	reqURLs map[types.Object][]ast.Expr
}

var (
	httpPackageFuncs = map[string]bool{
		"Get": true, "Post": true, "PostForm": true, "Head": true,
	}
	httpClientMethods = map[string]bool{
		"Do": true, "Get": true, "Post": true, "PostForm": true, "Head": true,
	}
	randGenerators = map[string]bool{
		"Int": true, "Int31": true, "Int63": true, "Int64": true, "Intn": true,
		"Int31n": true, "Int63n": true, "Int64n": true, "Uint32": true, "Uint64": true,
		"Uint32n": true, "Uint64n": true, "IntN": true, "Int32": true, "Int32N": true,
		"Int64N": true, "Uint32N": true, "Uint64N": true, "N": true,
		"Float32": true, "Float64": true, "ExpFloat64": true, "NormFloat64": true,
		"Perm": true, "Shuffle": true, "Read": true, "Seed": true,
	}
	randSources = map[string]bool{
		"NewSource": true, "NewPCG": true,
	}
	syncBubbleNames = map[string]bool{
		"Test": true, "Run": true,
	}
	failNames = map[string]bool{
		"Fatal": true, "Fatalf": true, "Fail": true, "FailNow": true,
		"Error": true, "Errorf": true,
	}
)

func run(pass *analysis.Pass) (any, error) {
	files := testFiles(pass)
	if len(files) == 0 {
		return nil, nil
	}
	c := newContext(pass, files)
	for _, f := range files {
		c.inspectFile(f)
	}
	return nil, nil
}

func testFiles(pass *analysis.Pass) []*ast.File {
	var files []*ast.File
	for _, f := range pass.Files {
		if !isTestFile(pass, f) || ast.IsGenerated(f) {
			continue
		}
		files = append(files, f)
	}
	return files
}

func newContext(pass *analysis.Pass, files []*ast.File) *context {
	c := &context{
		pass:    pass,
		info:    pass.TypesInfo,
		files:   files,
		values:  map[types.Object][]ast.Expr{},
		reqURLs: map[types.Object][]ast.Expr{},
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ValueSpec:
				c.collectValueSpec(x)
			case *ast.AssignStmt:
				c.collectAssign(x)
			}
			return true
		})
	}
	return c
}

func (c *context) collectValueSpec(spec *ast.ValueSpec) {
	if len(spec.Values) == 0 {
		return
	}
	if len(spec.Values) == len(spec.Names) {
		for i, name := range spec.Names {
			c.recordBinding(c.info.Defs[name], spec.Values[i])
		}
		return
	}
	if len(spec.Values) == 1 {
		c.recordBinding(c.info.Defs[spec.Names[0]], spec.Values[0])
	}
}

func (c *context) collectAssign(stmt *ast.AssignStmt) {
	if len(stmt.Lhs) == len(stmt.Rhs) {
		for i, lhs := range stmt.Lhs {
			c.recordBinding(c.lhsObject(lhs, stmt.Tok), stmt.Rhs[i])
		}
		return
	}
	if len(stmt.Rhs) == 1 {
		c.recordBinding(c.lhsObject(stmt.Lhs[0], stmt.Tok), stmt.Rhs[0])
	}
}

func (c *context) lhsObject(expr ast.Expr, tok token.Token) types.Object {
	id, ok := unparen(expr).(*ast.Ident)
	if !ok {
		return nil
	}
	if tok == token.DEFINE {
		if obj := c.info.Defs[id]; obj != nil {
			return obj
		}
	}
	return c.info.Uses[id]
}

func (c *context) recordBinding(obj types.Object, expr ast.Expr) {
	if obj == nil {
		return
	}
	if expr == nil {
		return
	}
	c.values[obj] = append(c.values[obj], expr)
	if urlArg, ok := c.newRequestURLArg(expr); ok {
		c.reqURLs[obj] = append(c.reqURLs[obj], urlArg)
	}
}

func (c *context) newRequestURLArg(expr ast.Expr) (ast.Expr, bool) {
	call, ok := unparen(expr).(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	ci, ok := c.callee(call)
	if !ok {
		return nil, false
	}
	if ci.isMethod {
		return nil, false
	}
	if ci.pkgPath != "net/http" {
		return nil, false
	}
	switch ci.name {
	case "NewRequest":
		target := argAt(call, 1)
		return target, target != nil
	case "NewRequestWithContext":
		target := argAt(call, 2)
		return target, target != nil
	}
	return nil, false
}

func argAt(call *ast.CallExpr, i int) ast.Expr {
	if call == nil || i < 0 || i >= len(call.Args) {
		return nil
	}
	return call.Args[i]
}

func lastArg(call *ast.CallExpr) ast.Expr {
	if call == nil || len(call.Args) == 0 {
		return nil
	}
	return call.Args[len(call.Args)-1]
}

type calleeInfo struct {
	pkgPath  string
	name     string
	recvName string
	isMethod bool
}

func (c *context) callee(call *ast.CallExpr) (calleeInfo, bool) {
	if call == nil {
		return calleeInfo{}, false
	}
	if c.info == nil {
		return calleeInfo{}, false
	}
	fun := unparen(call.Fun)
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		return c.selectorCallee(sel)
	}
	id, ok := fun.(*ast.Ident)
	if !ok {
		return calleeInfo{}, false
	}
	fn, ok := c.info.Uses[id].(*types.Func)
	if !ok {
		return calleeInfo{}, false
	}
	if fn.Pkg() == nil {
		return calleeInfo{}, false
	}
	return calleeInfo{pkgPath: fn.Pkg().Path(), name: fn.Name()}, true
}

func (c *context) selectorCallee(sel *ast.SelectorExpr) (calleeInfo, bool) {
	if selection, ok := c.info.Selections[sel]; ok {
		fn, ok := selection.Obj().(*types.Func)
		if !ok {
			return calleeInfo{}, false
		}
		if fn.Pkg() == nil {
			return calleeInfo{}, false
		}
		return calleeInfo{
			pkgPath: fn.Pkg().Path(), name: fn.Name(),
			recvName: methodReceiverName(fn), isMethod: true,
		}, true
	}
	fn, ok := c.info.Uses[sel.Sel].(*types.Func)
	if !ok {
		return calleeInfo{}, false
	}
	if fn.Pkg() == nil {
		return calleeInfo{}, false
	}
	return calleeInfo{pkgPath: fn.Pkg().Path(), name: fn.Name()}, true
}

func methodReceiverName(fn *types.Func) string {
	sig, ok := fn.Type().(*types.Signature)
	if !ok {
		return ""
	}
	recv := sig.Recv()
	if recv == nil {
		return ""
	}
	return namedTypeName(recv.Type())
}

func namedTypeName(t types.Type) string {
	if t == nil {
		return ""
	}
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok {
		return ""
	}
	return named.Obj().Name()
}

func (c *context) inspectFile(f *ast.File) {
	bubbles := c.bubbleRanges(f)
	allSync := c.allSynctestFile(f)
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			c.checkNetwork(call)
			c.checkRandom(call)
		}
		return true
	})
	c.checkClockLoops(f, bubbles, allSync)
}

func (c *context) checkNetwork(call *ast.CallExpr) {
	ci, ok := c.callee(call)
	if !ok {
		return
	}
	target, mode, label, ok := c.networkTarget(call, ci)
	if !ok {
		return
	}
	if c.targetClassOf(target, mode) == targetExternal {
		c.pass.Reportf(call.Pos(), diagNetwork, label)
	}
}

func (c *context) networkTarget(call *ast.CallExpr, ci calleeInfo) (ast.Expr, targetMode, string, bool) {
	if ci.isMethod {
		return c.networkMethodTarget(call, ci)
	}
	switch ci.pkgPath {
	case "net":
		return c.netPackageTarget(call, ci.name)
	case "net/http":
		if !httpPackageFuncs[ci.name] {
			return nil, modeURL, "", false
		}
		target := argAt(call, 0)
		return target, modeURL, "http." + ci.name, target != nil
	}
	return nil, modeURL, "", false
}

func (c *context) netPackageTarget(call *ast.CallExpr, name string) (ast.Expr, targetMode, string, bool) {
	if strings.HasPrefix(name, "Lookup") {
		if name == "LookupPort" {
			return nil, modeHost, "", false
		}
		target := argAt(call, 0)
		return target, modeHost, "net." + name, target != nil
	}
	if !strings.HasPrefix(name, "Dial") && !strings.HasPrefix(name, "Listen") {
		return nil, modeAddr, "", false
	}
	if isUnixNetwork(c.info, argAt(call, 0)) {
		return nil, modeAddr, "", false
	}
	target := argAt(call, 1)
	return target, modeAddr, "net." + name, target != nil
}

func (c *context) networkMethodTarget(call *ast.CallExpr, ci calleeInfo) (ast.Expr, targetMode, string, bool) {
	switch ci.pkgPath {
	case "net":
		return c.netMethodTarget(call, ci)
	case "net/http":
		return httpClientTarget(call, ci)
	}
	return nil, modeURL, "", false
}

func (c *context) netMethodTarget(call *ast.CallExpr, ci calleeInfo) (ast.Expr, targetMode, string, bool) {
	if ci.recvName == "Dialer" {
		return c.dialerTarget(call, ci.name)
	}
	if ci.recvName != "Resolver" {
		return nil, modeAddr, "", false
	}
	if !strings.HasPrefix(ci.name, "Lookup") {
		return nil, modeAddr, "", false
	}
	target := lastArg(call)
	return target, modeHost, "net.Resolver." + ci.name, target != nil
}

func (c *context) dialerTarget(call *ast.CallExpr, name string) (ast.Expr, targetMode, string, bool) {
	networkIdx, addrIdx := 0, 1
	switch name {
	case "Dial":
	case "DialContext":
		networkIdx, addrIdx = 1, 2
	default:
		return nil, modeAddr, "", false
	}
	if isUnixNetwork(c.info, argAt(call, networkIdx)) {
		return nil, modeAddr, "", false
	}
	target := argAt(call, addrIdx)
	return target, modeAddr, "net.Dialer." + name, target != nil
}

func httpClientTarget(call *ast.CallExpr, ci calleeInfo) (ast.Expr, targetMode, string, bool) {
	if ci.recvName != "Client" {
		return nil, modeURL, "", false
	}
	if !httpClientMethods[ci.name] {
		return nil, modeURL, "", false
	}
	target := argAt(call, 0)
	if target == nil {
		return nil, modeURL, "", false
	}
	if ci.name == "Do" {
		return target, modeRequest, "http.Client.Do", true
	}
	return target, modeURL, "http.Client." + ci.name, true
}

func isUnixNetwork(info *types.Info, expr ast.Expr) bool {
	s, ok := stringConstValue(info, expr)
	if !ok {
		return false
	}
	return s == "unix" || s == "unixpacket"
}

func (c *context) checkRandom(call *ast.CallExpr) {
	ci, ok := c.callee(call)
	if !ok || ci.isMethod {
		return
	}
	if ci.pkgPath != "math/rand" && ci.pkgPath != "math/rand/v2" {
		return
	}
	if randSources[ci.name] {
		if c.callUsesClock(call) {
			c.pass.Reportf(call.Pos(), diagRandSeed, ci.pkgPath+"."+ci.name)
		}
		return
	}
	if randGenerators[ci.name] {
		c.pass.Reportf(call.Pos(), diagRand, ci.pkgPath+"."+ci.name)
	}
}

func (c *context) callUsesClock(call *ast.CallExpr) bool {
	visited := map[types.Object]bool{}
	for _, arg := range call.Args {
		if c.exprUsesClock(arg, visited) {
			return true
		}
	}
	return false
}

func (c *context) exprUsesClock(expr ast.Expr, visited map[types.Object]bool) bool {
	if expr == nil {
		return false
	}
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if found {
			return false
		}
		switch x := n.(type) {
		case *ast.CallExpr:
			if c.isClockCall(x) {
				found = true
				return false
			}
		case *ast.Ident:
			if c.identUsesClock(x, visited) {
				found = true
				return false
			}
		}
		return !found
	})
	return found
}

func (c *context) identUsesClock(id *ast.Ident, visited map[types.Object]bool) bool {
	obj := c.info.Uses[id]
	if obj == nil {
		return false
	}
	if visited[obj] {
		return false
	}
	visited[obj] = true
	defer delete(visited, obj)
	for _, v := range c.values[obj] {
		if c.exprUsesClock(v, visited) {
			return true
		}
	}
	return false
}

func (c *context) isClockCall(call *ast.CallExpr) bool {
	ci, ok := c.callee(call)
	if !ok {
		return false
	}
	if ci.isMethod {
		return false
	}
	if ci.pkgPath != "time" {
		return false
	}
	switch ci.name {
	case "Now", "Since", "Until":
		return true
	}
	return false
}

func (c *context) targetClassOf(expr ast.Expr, mode targetMode) targetClass {
	if expr == nil {
		return targetUnknown
	}
	return c.classifyTarget(expr, mode, map[types.Object]bool{})
}

func (c *context) classifyTarget(expr ast.Expr, mode targetMode, visited map[types.Object]bool) targetClass {
	expr = unparen(expr)
	if expr == nil {
		return targetUnknown
	}
	if mode == modeRequest {
		return c.classifyRequest(expr, visited)
	}
	if c.isLocalAddrExpr(expr, map[types.Object]bool{}) {
		return targetLocal
	}
	if s, ok := stringConstValue(c.info, expr); ok {
		return classifyTargetString(s, mode)
	}
	switch x := expr.(type) {
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			return c.classifyConcat(x, mode, visited)
		}
	case *ast.Ident:
		obj := c.info.Uses[x]
		if obj == nil {
			return targetUnknown
		}
		return c.classifyObject(obj, mode, visited)
	}
	return targetUnknown
}

func (c *context) classifyConcat(bin *ast.BinaryExpr, mode targetMode, visited map[types.Object]bool) targetClass {
	if cls := c.classifyTarget(bin.X, mode, visited); cls != targetUnknown {
		return cls
	}
	return c.classifyTarget(bin.Y, mode, visited)
}

func (c *context) classifyObject(obj types.Object, mode targetMode, visited map[types.Object]bool) targetClass {
	if visited[obj] {
		return targetUnknown
	}
	visited[obj] = true
	defer delete(visited, obj)
	return c.combineClasses(c.values[obj], mode, visited)
}

func (c *context) classifyRequest(expr ast.Expr, visited map[types.Object]bool) targetClass {
	id, ok := unparen(expr).(*ast.Ident)
	if !ok {
		return targetUnknown
	}
	if c.info == nil {
		return targetUnknown
	}
	obj := c.info.Uses[id]
	if obj == nil {
		return targetUnknown
	}
	if visited[obj] {
		return targetUnknown
	}
	visited[obj] = true
	defer delete(visited, obj)
	return c.combineClasses(c.reqURLs[obj], modeURL, visited)
}

func (c *context) combineClasses(exprs []ast.Expr, mode targetMode, visited map[types.Object]bool) targetClass {
	if len(exprs) == 0 {
		return targetUnknown
	}
	first := targetUnknown
	for _, expr := range exprs {
		cls := c.classifyTarget(expr, mode, visited)
		if cls == targetUnknown {
			return targetUnknown
		}
		if first == targetUnknown {
			first = cls
		} else if cls != first {
			return targetUnknown
		}
	}
	return first
}

func (c *context) isLocalAddrExpr(expr ast.Expr, visited map[types.Object]bool) bool {
	expr = unparen(expr)
	switch x := expr.(type) {
	case nil:
		return false
	case *ast.Ident:
		return c.isLocalAddrObject(x, visited)
	case *ast.SelectorExpr:
		return c.isLocalAddrExpr(x.X, visited)
	case *ast.CallExpr:
		if c.isLocalProducerCall(x) {
			return true
		}
		sel, ok := unparen(x.Fun).(*ast.SelectorExpr)
		if !ok {
			return false
		}
		return c.isLocalAddrExpr(sel.X, visited)
	}
	return false
}

func (c *context) isLocalAddrObject(id *ast.Ident, visited map[types.Object]bool) bool {
	obj := c.info.Uses[id]
	if obj == nil {
		return false
	}
	if visited[obj] {
		return false
	}
	visited[obj] = true
	defer delete(visited, obj)
	for _, v := range c.values[obj] {
		if c.isLocalAddrExpr(v, visited) {
			return true
		}
	}
	return false
}

func (c *context) isLocalProducerCall(call *ast.CallExpr) bool {
	ci, ok := c.callee(call)
	if !ok {
		return false
	}
	if ci.isMethod {
		return false
	}
	switch ci.pkgPath {
	case "net/http/httptest":
		switch ci.name {
		case "NewServer", "NewTLSServer", "NewUnstartedServer":
			return true
		}
	case "net":
		return strings.HasPrefix(ci.name, "Listen")
	}
	return false
}

func stringConstValue(info *types.Info, expr ast.Expr) (string, bool) {
	if expr == nil || info == nil {
		return "", false
	}
	if lit, ok := unparen(expr).(*ast.BasicLit); ok && lit.Kind == token.STRING {
		s, err := strconv.Unquote(lit.Value)
		return s, err == nil
	}
	if tv, ok := info.Types[expr]; ok && tv.Value != nil {
		s, err := strconv.Unquote(tv.Value.String())
		if err == nil {
			return s, true
		}
	}
	return "", false
}

func classifyTargetString(s string, mode targetMode) targetClass {
	s = strings.TrimSpace(s)
	if s == "" {
		return targetUnknown
	}
	switch mode {
	case modeURL:
		return classifyURLString(s)
	case modeAddr:
		return classifyAddrString(s)
	case modeHost:
		return classifyHost(s)
	}
	return targetUnknown
}

func classifyURLString(s string) targetClass {
	s = strings.TrimSpace(s)
	if s == "" {
		return targetUnknown
	}
	if i := strings.Index(s, "://"); i >= 0 {
		return classifyURLAbsolute(s)
	}
	return classifyURLRelative(s)
}

func classifyURLAbsolute(s string) targetClass {
	if u, err := url.Parse(s); err == nil && u.Host != "" {
		return classifyHost(u.Hostname())
	}
	rest := s[strings.Index(s, "://")+3:]
	if rest == "" {
		return targetUnknown
	}
	return classifyAddrString(rest)
}

func classifyURLRelative(s string) targetClass {
	s = strings.TrimPrefix(s, "//")
	if s == "" {
		return targetUnknown
	}
	if strings.HasPrefix(s, "/") || strings.HasPrefix(s, ".") {
		return targetUnknown
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if s == "" {
		return targetUnknown
	}
	return classifyAddrString(s)
}

func classifyAddrString(s string) targetClass {
	s = strings.TrimSpace(s)
	if s == "" {
		return targetUnknown
	}
	if strings.Contains(s, "://") {
		return classifyURLString(s)
	}
	if strings.HasPrefix(s, "/") || strings.HasPrefix(s, ".") {
		return targetLocal
	}
	if ip := net.ParseIP(s); ip != nil {
		return classifyIP(ip)
	}
	return classifyHostPort(s)
}

func classifyHostPort(s string) targetClass {
	if host, _, err := net.SplitHostPort(s); err == nil {
		return classifyHost(host)
	}
	if host, _, found := strings.Cut(s, ":"); found {
		return classifyHost(host)
	}
	return classifyHost(s)
}

func classifyHost(host string) targetClass {
	host = strings.TrimSpace(host)
	host = strings.Trim(host, "[]")
	if host == "" {
		return targetLocal
	}
	if strings.EqualFold(host, "localhost") {
		return targetLocal
	}
	if ip := net.ParseIP(host); ip != nil {
		return classifyIP(ip)
	}
	return targetExternal
}

func classifyIP(ip net.IP) targetClass {
	if ip.IsLoopback() || ip.IsUnspecified() {
		return targetLocal
	}
	return targetExternal
}

func (c *context) checkClockLoops(f *ast.File, bubbles []bubbleRange, allSync bool) {
	if allSync {
		return
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch loop := n.(type) {
		case *ast.ForStmt:
			c.checkLoop(loop.Cond, loop.Body, bubbles)
		case *ast.RangeStmt:
			c.checkLoop(nil, loop.Body, bubbles)
		}
		return true
	})
}

func (c *context) checkLoop(cond ast.Expr, body *ast.BlockStmt, bubbles []bubbleRange) {
	pos, ok := c.firstClockPosInNode(cond)
	if !ok {
		pos, ok = c.firstDeadlineCheck(body)
	}
	if !ok || insideBubble(bubbles, pos) {
		return
	}
	c.pass.Reportf(pos, "%s", diagClock)
}

func (c *context) firstClockPosInNode(node ast.Node) (token.Pos, bool) {
	if node == nil {
		return token.NoPos, false
	}
	var pos token.Pos
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if c.isClockCall(call) {
			pos = call.Pos()
			found = true
			return false
		}
		return true
	})
	return pos, found
}

func (c *context) firstDeadlineCheck(root ast.Node) (token.Pos, bool) {
	var pos token.Pos
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if found {
			return false
		}
		switch x := n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit:
			return false
		case *ast.IfStmt:
			p, ok := c.ifDeadlineCheck(x)
			if ok {
				pos = p
				found = true
				return false
			}
		}
		return !found
	})
	return pos, found
}

func (c *context) ifDeadlineCheck(stmt *ast.IfStmt) (token.Pos, bool) {
	pos, ok := c.firstClockPosInNode(stmt.Init)
	if !ok {
		pos, ok = c.firstClockPosInNode(stmt.Cond)
	}
	if !ok {
		return token.NoPos, false
	}
	if !c.stmtExitsOrFails(stmt.Body) && !c.stmtExitsOrFails(stmt.Else) {
		return token.NoPos, false
	}
	return pos, true
}

func (c *context) stmtExitsOrFails(node ast.Node) bool {
	if node == nil {
		return false
	}
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if found {
			return false
		}
		switch x := n.(type) {
		case *ast.ReturnStmt:
			found = true
			return false
		case *ast.BranchStmt:
			if x.Tok == token.BREAK {
				found = true
				return false
			}
		case *ast.CallExpr:
			if c.isTestingFailCall(x) {
				found = true
				return false
			}
		}
		return !found
	})
	return found
}

func (c *context) isTestingFailCall(call *ast.CallExpr) bool {
	ci, ok := c.callee(call)
	if !ok {
		return false
	}
	if !ci.isMethod {
		return false
	}
	if ci.pkgPath != "testing" {
		return false
	}
	return failNames[ci.name]
}

func (c *context) bubbleRanges(f *ast.File) []bubbleRange {
	var ranges []bubbleRange
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		ci, ok := c.callee(call)
		if !ok {
			return true
		}
		if ci.isMethod {
			return true
		}
		if ci.pkgPath != "testing/synctest" {
			return true
		}
		if !syncBubbleNames[ci.name] {
			return true
		}
		for _, arg := range call.Args {
			if r, ok := bubbleArgRange(arg); ok {
				ranges = append(ranges, r)
			}
		}
		return true
	})
	return ranges
}

func bubbleArgRange(arg ast.Expr) (bubbleRange, bool) {
	lit, ok := unparen(arg).(*ast.FuncLit)
	if !ok || lit.Body == nil {
		return bubbleRange{}, false
	}
	return bubbleRange{start: lit.Body.Pos(), end: lit.Body.End()}, true
}

func insideBubble(ranges []bubbleRange, pos token.Pos) bool {
	for _, r := range ranges {
		if pos >= r.start && pos < r.end {
			return true
		}
	}
	return false
}

func (c *context) allSynctestFile(f *ast.File) bool {
	tests := 0
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if fd.Recv != nil {
			continue
		}
		if fd.Body == nil {
			continue
		}
		if !strings.HasPrefix(fd.Name.Name, "Test") || fd.Name.Name == "TestMain" {
			continue
		}
		if !c.bodyHasBubble(fd.Body) {
			return false
		}
		tests++
	}
	return tests > 0
}

func (c *context) bodyHasBubble(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		ci, ok := c.callee(call)
		if !ok {
			return true
		}
		if ci.isMethod {
			return true
		}
		if ci.pkgPath != "testing/synctest" {
			return true
		}
		if !syncBubbleNames[ci.name] {
			return true
		}
		found = true
		return false
	})
	return found
}

func isTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(f.Pos()).Filename, "_test.go")
}

func unparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}
