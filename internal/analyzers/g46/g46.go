// Package g46 implements G-46 (GO-10): os.Root and filesystem path-traversal
// containment.
//
// The analyzer inspects non-test, non-generated files only. It tracks
// untrusted taint sources (HTTP request values, decoded payload fields, archive
// entry names) and unconfined dynamic path joins/concatenations reaching os
// filesystem sinks. Paths confined by os.Root, filepath.IsLocal, filepath.Rel
// with a ".." guard, Clean/Abs with a prefix guard, sanitized base names, or a
// //tops:ack G-46 comment with at least a three-word rationale are clean.
package g46

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/acks"
)

const (
	diagTaint      = "untrusted taint reaches filesystem sink os.%s; confine it with os.Root or validate it (G-46)"
	diagUnconfined = "unconfined dynamic path reaches filesystem sink os.%s; confine it with os.Root or a containment check (G-46)"
)

// Analyzer reports unconfined or tainted filesystem paths reaching os sinks.
var Analyzer = &analysis.Analyzer{
	Name: "g46",
	Doc:  "flags untrusted taint and unconfined dynamic paths reaching os filesystem sinks (G-46)",
	Run:  run,
}

var osSinks = map[string][]int{
	"Open": {0}, "OpenFile": {0}, "ReadFile": {0}, "WriteFile": {0},
	"Create": {0}, "CreateTemp": {0}, "Mkdir": {0}, "MkdirAll": {0},
	"Remove": {0}, "RemoveAll": {0}, "Rename": {0, 1},
	"Stat": {0}, "Lstat": {0}, "ReadDir": {0}, "Readlink": {0},
	"Chmod": {0}, "Chown": {0}, "Truncate": {0},
	"Symlink": {0, 1}, "Link": {0, 1},
}

var trustedNames = map[string]bool{
	"dir": true, "Dir": true, "root": true, "Root": true, "rel": true, "Rel": true,
	"name": true, "Name": true, "file": true, "File": true, "path": true, "Path": true,
	"base": true, "Base": true, "pkg": true, "Pkg": true, "cfg": true, "config": true,
	"Config": true, "env": true, "Env": true, "tmp": true, "tmpDir": true, "temp": true,
	"home": true, "Home": true, "repo": true, "Repo": true, "moduleRoot": true,
	"rootDir": true, "workDir": true, "outDir": true, "fullPath": true, "binPath": true,
	"local": true, "target": true, "dest": true, "src": true, "destPath": true,
	"prof": true, "sig": true, "bin": true, "d": true, "s": true, "n": true, "i": true,
	"lintConfig": true, "Baseline": true, "Fixture": true, "Report": true,
	"ReleaseDir": true, "Index": true, "Count": true, "FileName": true,
	"agentsFile": true, "gitignoreFile": true, "lintConfigFile": true,
	"workflowFile": true, "lawsDir": true, "ShardDir": true, "ShardFile": true,
	"toolsModfile": true, "ProfilePath": true, "LintJSON": true, "LawsConfigRel": true,
	"Output": true, "SavedDir": true, "p": true, "phys": true, "goroot": true,
	"release": true, "saved": true, "cfgDir": true, "pkgDir": true,
	"overlayPath": true, "rest": true,
}

type calleeInfo struct {
	pkgPath  string
	name     string
	isMethod bool
	recvExpr ast.Expr
}

type context struct {
	pass       *analysis.Pass
	info       *types.Info
	values     map[types.Object][]ast.Expr
	splitBases map[types.Object]bool
	relResults map[types.Object]bool
	decoded    map[types.Object]bool
}

func run(pass *analysis.Pass) (any, error) {
	files := eligibleFiles(pass)
	if len(files) == 0 {
		return nil, nil
	}
	c := newContext(pass, files)
	for _, f := range files {
		ackLines := c.ackLines(f)
		c.inspectFile(f, ackLines)
	}
	return nil, nil
}

func eligibleFiles(pass *analysis.Pass) []*ast.File {
	var files []*ast.File
	for _, f := range pass.Files {
		if isTestFile(pass, f) || ast.IsGenerated(f) {
			continue
		}
		files = append(files, f)
	}
	return files
}

func newContext(pass *analysis.Pass, files []*ast.File) *context {
	c := &context{
		pass:       pass,
		info:       pass.TypesInfo,
		values:     map[types.Object][]ast.Expr{},
		splitBases: map[types.Object]bool{},
		relResults: map[types.Object]bool{},
		decoded:    map[types.Object]bool{},
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ValueSpec:
				c.collectValueSpec(x)
			case *ast.AssignStmt:
				c.collectAssign(x)
			case *ast.CallExpr:
				c.collectDecode(x)
			}
			return true
		})
	}
	return c
}

func (c *context) collectValueSpec(spec *ast.ValueSpec) {
	if len(spec.Values) == len(spec.Names) {
		for i, name := range spec.Names {
			c.recordBinding(c.info.Defs[name], spec.Values[i])
		}
		return
	}
	if len(spec.Values) != 1 {
		return
	}
	rhs := spec.Values[0]
	objs := make([]types.Object, len(spec.Names))
	for i, name := range spec.Names {
		objs[i] = c.info.Defs[name]
		c.recordBinding(objs[i], rhs)
	}
	c.markTupleExtras(objs, rhs)
}

func (c *context) collectAssign(stmt *ast.AssignStmt) {
	if len(stmt.Lhs) == len(stmt.Rhs) {
		for i, lhs := range stmt.Lhs {
			c.recordBinding(c.lhsObject(lhs, stmt.Tok), stmt.Rhs[i])
		}
		return
	}
	if len(stmt.Rhs) != 1 {
		return
	}
	if len(stmt.Lhs) == 0 {
		return
	}
	rhs := stmt.Rhs[0]
	objs := make([]types.Object, len(stmt.Lhs))
	for i, lhs := range stmt.Lhs {
		objs[i] = c.lhsObject(lhs, stmt.Tok)
		c.recordBinding(objs[i], rhs)
	}
	c.markTupleExtras(objs, rhs)
}

func (c *context) markTupleExtras(objs []types.Object, rhs ast.Expr) {
	if len(objs) < 2 {
		return
	}
	if !c.isPkgCall(rhs, "path/filepath", "Split") {
		return
	}
	if objs[1] != nil {
		c.splitBases[objs[1]] = true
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
	if c.isPkgCall(expr, "path/filepath", "Rel") {
		c.relResults[obj] = true
	}
}

func (c *context) collectDecode(call *ast.CallExpr) {
	idx, ok := c.decodeArgIndex(call)
	if !ok {
		return
	}
	obj := decodedArgObject(c.info, argAt(call, idx))
	if obj != nil {
		c.decoded[obj] = true
	}
}

func (c *context) decodeArgIndex(call *ast.CallExpr) (int, bool) {
	ci, ok := c.callee(call)
	if !ok {
		return 0, false
	}
	if ci.isMethod {
		if ci.name != "Decode" {
			return 0, false
		}
		if !decodePackage(ci.pkgPath) {
			return 0, false
		}
		return 0, true
	}
	if ci.name != "Unmarshal" {
		return 0, false
	}
	if !decodePackage(ci.pkgPath) {
		return 0, false
	}
	return 1, true
}

func decodedArgObject(info *types.Info, arg ast.Expr) types.Object {
	if arg == nil {
		return nil
	}
	arg = unparen(arg)
	if unary, ok := arg.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		arg = unparen(unary.X)
	}
	id, ok := arg.(*ast.Ident)
	if !ok {
		return nil
	}
	return info.Uses[id]
}

func decodePackage(pkgPath string) bool {
	if pkgPath == "encoding/json" || pkgPath == "encoding/xml" {
		return true
	}
	return strings.Contains(pkgPath, "yaml")
}

func (c *context) callee(call *ast.CallExpr) (calleeInfo, bool) {
	if call == nil || c.info == nil {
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
	if !ok || fn.Pkg() == nil {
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
		return calleeInfo{pkgPath: fn.Pkg().Path(), name: fn.Name(), isMethod: true, recvExpr: sel.X}, true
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

func (c *context) isPkgCall(expr ast.Expr, pkgPath, name string) bool {
	call, ok := unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	ci, ok := c.callee(call)
	if !ok {
		return false
	}
	if ci.isMethod {
		return false
	}
	return ci.pkgPath == pkgPath && ci.name == name
}

func (c *context) objectOfExpr(expr ast.Expr) types.Object {
	expr = unparen(expr)
	switch x := expr.(type) {
	case *ast.Ident:
		return c.info.Uses[x]
	case *ast.SelectorExpr:
		return c.fieldObject(x)
	}
	return nil
}

func (c *context) fieldObject(sel *ast.SelectorExpr) types.Object {
	if selection, ok := c.info.Selections[sel]; ok {
		if obj, ok := selection.Obj().(*types.Var); ok {
			return obj
		}
	}
	if obj, ok := c.info.Uses[sel.Sel].(*types.Var); ok {
		return obj
	}
	return nil
}

func (c *context) inspectFile(f *ast.File, ackLines map[int]bool) {
	ast.Inspect(f, func(n ast.Node) bool {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if fn.Body != nil {
				c.inspectFunc(ackLines, fn.Body)
			}
		case *ast.FuncLit:
			c.inspectFunc(ackLines, fn.Body)
		}
		return true
	})
}

func walkNoFuncLit(root ast.Node, visit func(ast.Node)) {
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			return true
		}
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		visit(n)
		return true
	})
}

func (c *context) inspectFunc(ackLines map[int]bool, body *ast.BlockStmt) {
	guards := c.collectGuards(body)
	walkNoFuncLit(body, func(n ast.Node) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return
		}
		c.checkSinkCall(ackLines, call, guards)
	})
}

func (c *context) checkSinkCall(ackLines map[int]bool, call *ast.CallExpr, guards map[types.Object]bool) {
	ci, ok := c.callee(call)
	if !ok || ci.isMethod || ci.pkgPath != "os" {
		return
	}
	idxs, ok := osSinks[ci.name]
	if !ok {
		return
	}
	if hasAckAt(c.pass, ackLines, call.Pos()) {
		return
	}
	for _, idx := range idxs {
		arg := argAt(call, idx)
		if arg == nil {
			continue
		}
		c.checkSinkArg(ackLines, arg, ci.name, call.Pos(), guards)
	}
}

func (c *context) checkSinkArg(ackLines map[int]bool, arg ast.Expr, sinkName string, sinkPos token.Pos, guards map[types.Object]bool) {
	if c.ackCovered(ackLines, arg, sinkPos, map[types.Object]bool{}) {
		return
	}
	if c.exprConfined(arg, guards, map[types.Object]bool{}) {
		return
	}
	if c.exprTainted(arg, map[types.Object]bool{}) {
		c.pass.Reportf(sinkPos, diagTaint, sinkName)
		return
	}
	if c.exprUnconfinedDynamic(arg, guards, map[types.Object]bool{}) {
		c.pass.Reportf(sinkPos, diagUnconfined, sinkName)
	}
}

func (c *context) ackLines(f *ast.File) map[int]bool {
	lines := map[int]bool{}
	for _, cg := range f.Comments {
		for _, comment := range cg.List {
			if law, _, ok := acks.Comment(comment.Text); ok && law == "G-46" {
				lines[c.pass.Fset.Position(comment.Slash).Line] = true
			}
		}
	}
	return lines
}

func hasAckAt(pass *analysis.Pass, ackLines map[int]bool, pos token.Pos) bool {
	if len(ackLines) == 0 {
		return false
	}
	line := pass.Fset.Position(pos).Line
	return ackLines[line] || ackLines[line-1]
}

func (c *context) ackCovered(ackLines map[int]bool, expr ast.Expr, sinkPos token.Pos, visited map[types.Object]bool) bool {
	if hasAckAt(c.pass, ackLines, sinkPos) {
		return true
	}
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if n == nil || found {
			return false
		}
		if c.nodeAcked(ackLines, n, sinkPos, visited) {
			found = true
			return false
		}
		return true
	})
	return found
}

func (c *context) nodeAcked(ackLines map[int]bool, n ast.Node, sinkPos token.Pos, visited map[types.Object]bool) bool {
	if hasAckAt(c.pass, ackLines, n.Pos()) {
		return true
	}
	id, ok := n.(*ast.Ident)
	if !ok {
		return false
	}
	return c.identAckCovered(ackLines, id, sinkPos, visited)
}

func (c *context) identAckCovered(ackLines map[int]bool, id *ast.Ident, sinkPos token.Pos, visited map[types.Object]bool) bool {
	obj := c.info.Uses[id]
	if obj == nil || visited[obj] {
		return false
	}
	visited[obj] = true
	for _, v := range c.values[obj] {
		if c.ackCovered(ackLines, v, sinkPos, visited) {
			return true
		}
	}
	return false
}

type guardScan struct {
	c          *context
	guards     map[types.Object]bool
	relPaths   []types.Object
	prefixObjs []types.Object
	hasDotDot  bool
	hasClean   bool
}

func (c *context) collectGuards(body *ast.BlockStmt) map[types.Object]bool {
	g := &guardScan{c: c, guards: map[types.Object]bool{}}
	walkNoFuncLit(body, func(n ast.Node) {
		switch x := n.(type) {
		case *ast.CallExpr:
			g.scanCall(x)
		case *ast.BasicLit:
			g.scanLit(x)
		}
	})
	g.finish()
	return g.guards
}

func (g *guardScan) scanCall(call *ast.CallExpr) {
	ci, ok := g.c.callee(call)
	if !ok {
		return
	}
	if ci.isMethod {
		return
	}
	if ci.pkgPath == "path/filepath" {
		g.scanFilepathCall(ci.name, call)
		return
	}
	if ci.pkgPath == "strings" {
		g.scanStringsCall(ci.name, call)
	}
}

func (g *guardScan) scanFilepathCall(name string, call *ast.CallExpr) {
	switch name {
	case "IsLocal":
		g.markGuard(argAt(call, 0))
	case "Rel":
		if obj := g.c.objectOfExpr(argAt(call, 1)); obj != nil {
			g.relPaths = append(g.relPaths, obj)
		}
	case "Clean", "Abs":
		g.hasClean = true
	}
}

func (g *guardScan) scanStringsCall(name string, call *ast.CallExpr) {
	if name != "HasPrefix" && name != "Contains" {
		return
	}
	g.scanPrefix(call)
}

func (g *guardScan) markGuard(expr ast.Expr) {
	if obj := g.c.objectOfExpr(expr); obj != nil {
		g.guards[obj] = true
	}
}

func (g *guardScan) scanPrefix(call *ast.CallExpr) {
	if containsDotDot(g.c, argAt(call, 1)) {
		g.hasDotDot = true
	}
	if obj := g.c.objectOfExpr(argAt(call, 0)); obj != nil {
		g.prefixObjs = append(g.prefixObjs, obj)
	}
}

func (g *guardScan) scanLit(lit *ast.BasicLit) {
	if s, ok := g.c.stringConstValue(lit); ok && s == ".." {
		g.hasDotDot = true
	}
}

func (g *guardScan) finish() {
	if g.hasDotDot {
		for _, obj := range g.relPaths {
			g.guards[obj] = true
		}
		for obj := range g.c.relResults {
			g.guards[obj] = true
		}
	}
	if g.hasClean {
		for _, obj := range g.prefixObjs {
			g.guards[obj] = true
		}
	}
}

func containsDotDot(c *context, expr ast.Expr) bool {
	s, ok := c.stringConstValue(expr)
	if !ok {
		return false
	}
	return strings.Contains(s, "..")
}

func (c *context) stringConstValue(expr ast.Expr) (string, bool) {
	if expr == nil {
		return "", false
	}
	if c.info == nil {
		return "", false
	}
	if lit, ok := unparen(expr).(*ast.BasicLit); ok {
		if lit.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(lit.Value)
		return s, err == nil
	}
	tv, ok := c.info.Types[expr]
	if !ok {
		return "", false
	}
	if tv.Value == nil {
		return "", false
	}
	s, err := strconv.Unquote(tv.Value.String())
	if err != nil {
		return "", false
	}
	return s, true
}

func (c *context) exprConfined(expr ast.Expr, guards map[types.Object]bool, visited map[types.Object]bool) bool {
	expr = unparen(expr)
	if expr == nil {
		return false
	}
	if c.isSimpleSafe(expr) {
		return true
	}
	if obj := c.objectOfExpr(expr); obj != nil && guards[obj] {
		return true
	}
	if c.isJoinCall(expr) {
		return c.joinConfined(expr, guards, visited)
	}
	if isConcat(expr) {
		return c.concatConfined(expr, guards, visited)
	}
	return c.isTrustedInternal(expr, visited)
}

func (c *context) isSimpleSafe(expr ast.Expr) bool {
	if _, ok := c.stringConstValue(expr); ok {
		return true
	}
	return c.isSanitizedBase(expr, map[types.Object]bool{})
}

func (c *context) joinConfined(expr ast.Expr, guards map[types.Object]bool, visited map[types.Object]bool) bool {
	call, ok := unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	for _, arg := range call.Args {
		if !c.segmentSafe(arg, guards, visited) {
			return false
		}
	}
	return true
}

func (c *context) concatConfined(expr ast.Expr, guards map[types.Object]bool, visited map[types.Object]bool) bool {
	for _, part := range flattenConcat(expr) {
		if !c.segmentSafe(part, guards, visited) {
			return false
		}
	}
	return true
}

func flattenConcat(expr ast.Expr) []ast.Expr {
	var out []ast.Expr
	var walk func(ast.Expr)
	walk = func(e ast.Expr) {
		e = unparen(e)
		if bin, ok := e.(*ast.BinaryExpr); ok && bin.Op == token.ADD {
			walk(bin.X)
			walk(bin.Y)
			return
		}
		out = append(out, e)
	}
	walk(expr)
	return out
}

func (c *context) segmentSafe(expr ast.Expr, guards map[types.Object]bool, visited map[types.Object]bool) bool {
	expr = unparen(expr)
	if expr == nil {
		return false
	}
	if c.isSimpleSafe(expr) {
		return true
	}
	if obj := c.objectOfExpr(expr); obj != nil && guards[obj] {
		return true
	}
	if c.isJoinCall(expr) {
		return c.exprConfined(expr, guards, visited)
	}
	if isConcat(expr) {
		return c.exprConfined(expr, guards, visited)
	}
	return c.isTrustedInternal(expr, visited)
}

func isConcat(expr ast.Expr) bool {
	bin, ok := unparen(expr).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	return bin.Op == token.ADD
}

func (c *context) exprUnconfinedDynamic(expr ast.Expr, guards map[types.Object]bool, visited map[types.Object]bool) bool {
	expr = unparen(expr)
	if expr == nil {
		return false
	}
	if c.isSimpleSafe(expr) {
		return false
	}
	if c.isTrustedInternal(expr, map[types.Object]bool{}) {
		return false
	}
	switch x := expr.(type) {
	case *ast.Ident:
		return c.identUnconfined(x, guards, visited)
	case *ast.SelectorExpr:
		return true
	case *ast.BinaryExpr:
		return c.concatUnconfined(x, guards, visited)
	case *ast.CallExpr:
		return c.callUnconfined(x, guards, visited)
	}
	return false
}

func (c *context) identUnconfined(id *ast.Ident, guards map[types.Object]bool, visited map[types.Object]bool) bool {
	obj := c.info.Uses[id]
	if obj == nil {
		return false
	}
	if guards[obj] {
		return false
	}
	if visited[obj] {
		return false
	}
	visited[obj] = true
	defer delete(visited, obj)
	for _, v := range c.values[obj] {
		if c.exprUnconfinedDynamic(v, guards, visited) {
			return true
		}
	}
	return false
}

func (c *context) concatUnconfined(bin *ast.BinaryExpr, guards map[types.Object]bool, visited map[types.Object]bool) bool {
	if bin.Op != token.ADD {
		return false
	}
	for _, part := range flattenConcat(bin) {
		if !c.segmentSafe(part, guards, visited) {
			return true
		}
	}
	return false
}

func (c *context) callUnconfined(call *ast.CallExpr, guards map[types.Object]bool, visited map[types.Object]bool) bool {
	if c.isJoinCall(call) {
		return c.joinUnconfined(call, guards, visited)
	}
	if !c.isPathWrapperCall(call) {
		return false
	}
	for _, arg := range call.Args {
		if c.exprUnconfinedDynamic(arg, guards, visited) {
			return true
		}
	}
	return false
}

func (c *context) joinUnconfined(call *ast.CallExpr, guards map[types.Object]bool, visited map[types.Object]bool) bool {
	for _, arg := range call.Args {
		if !c.segmentSafe(arg, guards, visited) {
			return true
		}
	}
	return false
}

func (c *context) isPathWrapperCall(call *ast.CallExpr) bool {
	ci, ok := c.callee(call)
	if !ok {
		return false
	}
	if ci.isMethod {
		return false
	}
	if !isPathPackage(ci.pkgPath) {
		return false
	}
	switch ci.name {
	case "Clean", "Dir", "ToSlash":
		return true
	}
	return false
}

func isPathPackage(pkgPath string) bool {
	switch pkgPath {
	case "path/filepath", "path":
		return true
	}
	return false
}

func (c *context) isJoinCall(expr ast.Expr) bool {
	call, ok := unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	ci, ok := c.callee(call)
	if !ok {
		return false
	}
	if ci.isMethod {
		return false
	}
	if !isPathPackage(ci.pkgPath) {
		return false
	}
	return ci.name == "Join"
}

func (c *context) isSanitizedBase(expr ast.Expr, visited map[types.Object]bool) bool {
	expr = unparen(expr)
	switch x := expr.(type) {
	case *ast.CallExpr:
		return c.isSanitizedBaseCall(x)
	case *ast.Ident:
		return c.isSanitizedBaseObject(x, visited)
	}
	return false
}

func (c *context) isSanitizedBaseCall(call *ast.CallExpr) bool {
	ci, ok := c.callee(call)
	if !ok {
		return false
	}
	if ci.isMethod {
		return c.isDirEntryNameMethod(ci)
	}
	if !isPathPackage(ci.pkgPath) {
		return false
	}
	return ci.name == "Base"
}

func (c *context) isDirEntryNameMethod(ci calleeInfo) bool {
	if ci.name != "Name" {
		return false
	}
	return isDirEntryType(c.info.TypeOf(ci.recvExpr))
}

func (c *context) isSanitizedBaseObject(id *ast.Ident, visited map[types.Object]bool) bool {
	obj := c.info.Uses[id]
	if obj == nil {
		return false
	}
	if c.splitBases[obj] {
		return true
	}
	vals := c.values[obj]
	if len(vals) == 0 || visited[obj] {
		return false
	}
	visited[obj] = true
	defer delete(visited, obj)
	for _, v := range vals {
		if !c.isSanitizedBase(v, visited) {
			return false
		}
	}
	return true
}

func isDirEntryType(t types.Type) bool {
	if t == nil {
		return false
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	if named.Obj().Name() != "DirEntry" {
		return false
	}
	path := named.Obj().Pkg().Path()
	return path == "io/fs" || path == "os"
}

func (c *context) isTrustedInternal(expr ast.Expr, visited map[types.Object]bool) bool {
	expr = unparen(expr)
	if expr == nil {
		return false
	}
	if c.isSimpleSafe(expr) {
		return true
	}
	if c.exprTainted(expr, map[types.Object]bool{}) {
		return false
	}
	return c.trustedDispatch(expr, visited)
}

func (c *context) trustedDispatch(expr ast.Expr, visited map[types.Object]bool) bool {
	switch x := expr.(type) {
	case *ast.Ident:
		return c.isTrustedIdent(x, visited)
	case *ast.SelectorExpr:
		return trustedNames[x.Sel.Name]
	case *ast.BinaryExpr:
		return c.isTrustedConcat(x, visited)
	case *ast.CallExpr:
		return c.callTrusted(x, visited)
	case *ast.IndexExpr:
		if !c.isTrustedInternal(x.X, visited) {
			return false
		}
		return c.isTrustedInternal(x.Index, visited)
	}
	return false
}

func (c *context) isTrustedIdent(id *ast.Ident, visited map[types.Object]bool) bool {
	obj := c.info.Uses[id]
	if obj == nil {
		return false
	}
	if c.splitBases[obj] {
		return true
	}
	vals := c.values[obj]
	if len(vals) == 0 {
		return trustedNames[id.Name]
	}
	if visited[obj] {
		return false
	}
	visited[obj] = true
	defer delete(visited, obj)
	for _, v := range vals {
		if !c.isTrustedInternal(v, visited) {
			return false
		}
	}
	return true
}

func (c *context) isTrustedConcat(bin *ast.BinaryExpr, visited map[types.Object]bool) bool {
	if bin.Op != token.ADD {
		return false
	}
	for _, part := range flattenConcat(bin) {
		if !c.isTrustedInternal(part, visited) {
			return false
		}
	}
	return true
}

func (c *context) callTrusted(call *ast.CallExpr, visited map[types.Object]bool) bool {
	ci, ok := c.callee(call)
	if !ok {
		return c.argsTrusted(call, visited)
	}
	if ci.isMethod {
		return c.methodTrusted(ci)
	}
	switch ci.pkgPath {
	case "path/filepath":
		return c.filepathTrusted(call, ci.name, visited)
	case "path":
		return c.pathTrusted(call, ci.name, visited)
	case "os":
		return osTrusted(ci.name)
	case "fmt":
		return ci.name == "Sprintf"
	}
	return c.argsTrusted(call, visited)
}

func (c *context) methodTrusted(ci calleeInfo) bool {
	if ci.name == "TempDir" {
		return true
	}
	if ci.name != "Name" {
		return false
	}
	return isDirEntryType(c.info.TypeOf(ci.recvExpr))
}

func (c *context) filepathTrusted(call *ast.CallExpr, name string, visited map[types.Object]bool) bool {
	switch name {
	case "FromSlash", "Base":
		return true
	case "Join", "Clean", "Dir", "ToSlash":
		return c.argsTrusted(call, visited)
	}
	return c.argsTrusted(call, visited)
}

func (c *context) pathTrusted(call *ast.CallExpr, name string, visited map[types.Object]bool) bool {
	switch name {
	case "Base":
		return true
	case "Join", "Clean", "Dir", "ToSlash":
		return c.argsTrusted(call, visited)
	}
	return c.argsTrusted(call, visited)
}

func osTrusted(name string) bool {
	switch name {
	case "TempDir", "MkdirTemp", "UserHomeDir", "UserConfigDir", "Getwd":
		return true
	}
	return false
}

func (c *context) argsTrusted(call *ast.CallExpr, visited map[types.Object]bool) bool {
	for _, arg := range call.Args {
		if !c.isTrustedInternal(arg, visited) {
			return false
		}
	}
	return true
}

func (c *context) exprTainted(expr ast.Expr, visited map[types.Object]bool) bool {
	expr = unparen(expr)
	if expr == nil {
		return false
	}
	if c.isSimpleSafe(expr) {
		return false
	}
	switch x := expr.(type) {
	case *ast.SelectorExpr:
		return c.selectorTainted(x, visited)
	case *ast.Ident:
		return c.identTainted(x, visited)
	case *ast.CallExpr:
		return c.callTainted(x, visited)
	case *ast.BinaryExpr:
		return c.taintEither(x.X, x.Y, visited)
	case *ast.IndexExpr:
		return c.taintEither(x.X, x.Index, visited)
	case *ast.UnaryExpr:
		return c.exprTainted(x.X, visited)
	}
	return false
}

func (c *context) selectorTainted(sel *ast.SelectorExpr, visited map[types.Object]bool) bool {
	if c.isArchiveName(sel) {
		return true
	}
	if c.isRequestRooted(sel) {
		return true
	}
	if c.rootDecoded(sel) {
		return true
	}
	return c.exprTainted(sel.X, visited)
}

func (c *context) callTainted(call *ast.CallExpr, visited map[types.Object]bool) bool {
	if c.isRequestRooted(call) {
		return true
	}
	if c.isJoinCall(call) {
		return c.anyArgTainted(call, visited)
	}
	ci, ok := c.callee(call)
	if !ok {
		return c.anyArgTainted(call, visited)
	}
	if !ci.isMethod {
		return c.anyArgTainted(call, visited)
	}
	if ci.recvExpr == nil {
		return c.anyArgTainted(call, visited)
	}
	if c.exprTainted(ci.recvExpr, visited) {
		return true
	}
	return c.anyArgTainted(call, visited)
}

func (c *context) anyArgTainted(call *ast.CallExpr, visited map[types.Object]bool) bool {
	for _, arg := range call.Args {
		if c.exprTainted(arg, visited) {
			return true
		}
	}
	return false
}

func (c *context) taintEither(a, b ast.Expr, visited map[types.Object]bool) bool {
	if c.exprTainted(a, visited) {
		return true
	}
	return c.exprTainted(b, visited)
}

func (c *context) identTainted(id *ast.Ident, visited map[types.Object]bool) bool {
	obj := c.info.Uses[id]
	if obj == nil {
		return false
	}
	if c.decoded[obj] {
		return true
	}
	if visited[obj] {
		return false
	}
	visited[obj] = true
	defer delete(visited, obj)
	for _, v := range c.values[obj] {
		if c.exprTainted(v, visited) {
			return true
		}
	}
	return false
}

func (c *context) isArchiveName(sel *ast.SelectorExpr) bool {
	if sel.Sel.Name != "Name" {
		return false
	}
	t := c.info.TypeOf(sel.X)
	if namedTypeIs(t, "archive/tar", "Header") || namedTypeIs(t, "archive/zip", "File") {
		return true
	}
	return namedTypeIs(t, "archive/zip", "FileHeader")
}

func (c *context) isRequestRooted(expr ast.Expr) bool {
	root := chainRoot(c.info, expr)
	if root == nil {
		return false
	}
	return namedTypeIs(root.Type(), "net/http", "Request")
}

func (c *context) rootDecoded(expr ast.Expr) bool {
	root := chainRoot(c.info, expr)
	if root == nil {
		return false
	}
	return c.decoded[root]
}

func chainRoot(info *types.Info, expr ast.Expr) types.Object {
	expr = unparen(expr)
	switch x := expr.(type) {
	case *ast.Ident:
		return info.Uses[x]
	case *ast.SelectorExpr:
		return chainRoot(info, x.X)
	case *ast.CallExpr:
		if sel, ok := unparen(x.Fun).(*ast.SelectorExpr); ok {
			return chainRoot(info, sel.X)
		}
	case *ast.IndexExpr:
		return chainRoot(info, x.X)
	case *ast.UnaryExpr:
		return chainRoot(info, x.X)
	}
	return nil
}

func namedTypeIs(t types.Type, pkgPath, name string) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	if named.Obj().Pkg() == nil {
		return false
	}
	if named.Obj().Pkg().Path() != pkgPath {
		return false
	}
	return named.Obj().Name() == name
}

func argAt(call *ast.CallExpr, idx int) ast.Expr {
	if call == nil || idx < 0 || idx >= len(call.Args) {
		return nil
	}
	return call.Args[idx]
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
