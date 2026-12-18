// Package g06 implements G-06: no sync.Mutex or sync.RWMutex is held across
// direct blocking I/O or channel operations.
//
// The analyzer tracks Lock/Unlock and RLock/RUnlock intervals on the same
// receiver within one function, extending a deferred Unlock/RUnlock to the end
// of the function and without descending into nested function literals. Each
// lock region with a direct blocking operation is reported once, at the first
// blocking operation. A //tops:ack G-06 comment with a rationale of at least
// three words suppresses the finding.
package g06

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/acks"
)

const diagBlocking = "lock held across blocking operation %s; move it outside the critical section or add //tops:ack G-06 <reason> (G-06)"

// Analyzer reports blocking operations inside a held sync mutex region.
var Analyzer = &analysis.Analyzer{
	Name: "g06",
	Doc:  "flags sync.Mutex and sync.RWMutex held across direct blocking I/O or channel operations (G-06)",
	Run:  run,
}

type opKind int

const (
	opLock     opKind = 1
	opUnlock   opKind = 2
	opBlocking opKind = 3
)

type opEvent struct {
	pos      token.Pos
	kind     opKind
	recv     string
	name     string
	deferred bool
}

type lockRegion struct {
	start token.Pos
	end   token.Pos
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range pass.Files {
		if isTestFile(pass, f) || ast.IsGenerated(f) {
			continue
		}
		inspectFile(pass, f)
	}
	return nil, nil
}

func inspectFile(pass *analysis.Pass, f *ast.File) {
	ast.Inspect(f, func(n ast.Node) bool {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if fn.Body != nil {
				processFunction(pass, f, fn.Body)
			}
		case *ast.FuncLit:
			processFunction(pass, f, fn.Body)
		}
		return true
	})
}

func processFunction(pass *analysis.Pass, f *ast.File, body *ast.BlockStmt) {
	events := collectEvents(pass, body)
	for _, region := range lockRegions(events, body.End()) {
		first, ok := firstBlocking(events, region)
		if !ok || hasAck(pass, f, first.pos) {
			continue
		}
		pass.Reportf(first.pos, diagBlocking, first.name)
	}
}

func collectEvents(pass *analysis.Pass, body *ast.BlockStmt) []opEvent {
	var out []opEvent
	walkFunction(body, func(n, parent ast.Node) {
		if ev, ok := eventFor(pass, n, parent); ok {
			out = append(out, ev)
		}
	})
	slices.SortStableFunc(out, func(a, b opEvent) int { return cmp.Compare(a.pos, b.pos) })
	return out
}

// walkFunction visits nodes in source order without descending into nested
// function literals, passing each node's parent.
func walkFunction(root ast.Node, visit func(n, parent ast.Node)) {
	var stack []ast.Node
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		var parent ast.Node
		if len(stack) > 0 {
			parent = stack[len(stack)-1]
		}
		visit(n, parent)
		stack = append(stack, n)
		return true
	})
}

func eventFor(pass *analysis.Pass, n, parent ast.Node) (opEvent, bool) {
	switch x := n.(type) {
	case *ast.CallExpr:
		return callEvent(pass, x, parent)
	case *ast.SendStmt:
		return opEvent{pos: x.Pos(), kind: opBlocking, name: "channel send"}, true
	case *ast.UnaryExpr:
		if x.Op == token.ARROW {
			return opEvent{pos: x.Pos(), kind: opBlocking, name: "channel receive"}, true
		}
	case *ast.RangeStmt:
		if isChanExpr(pass, x.X) {
			return opEvent{pos: x.Pos(), kind: opBlocking, name: "channel range"}, true
		}
	}
	return opEvent{}, false
}

func callEvent(pass *analysis.Pass, call *ast.CallExpr, parent ast.Node) (opEvent, bool) {
	sel, ok := unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return opEvent{}, false
	}
	if kind, ok := syncLockKind(pass.TypesInfo, sel); ok {
		return opEvent{
			pos:      call.Pos(),
			kind:     kind,
			recv:     exprKey(sel.X),
			deferred: isDeferredCall(call, parent),
		}, true
	}
	if name, ok := blockingCall(pass, sel, call); ok {
		return opEvent{pos: call.Pos(), kind: opBlocking, name: name}, true
	}
	return opEvent{}, false
}

func isDeferredCall(call *ast.CallExpr, parent ast.Node) bool {
	d, ok := parent.(*ast.DeferStmt)
	return ok && d.Call == call
}

func syncLockKind(info *types.Info, sel *ast.SelectorExpr) (opKind, bool) {
	fn, recv := methodOrFunc(info, sel)
	if fn == nil {
		return 0, false
	}
	if fn.Pkg() == nil {
		return 0, false
	}
	if fn.Pkg().Path() != "sync" {
		return 0, false
	}
	if recv != "Mutex" && recv != "RWMutex" {
		return 0, false
	}
	return lockKindFor(fn.Name())
}

func lockKindFor(name string) (opKind, bool) {
	switch name {
	case "Lock", "RLock":
		return opLock, true
	case "Unlock", "RUnlock":
		return opUnlock, true
	}
	return 0, false
}

func lockRegions(events []opEvent, fnEnd token.Pos) []lockRegion {
	pending := map[string]opEvent{}
	var out []lockRegion
	for _, ev := range events {
		switch ev.kind {
		case opLock:
			if ev.recv == "" {
				continue
			}
			if _, open := pending[ev.recv]; !open {
				pending[ev.recv] = ev
			}
		case opUnlock:
			lock, ok := pending[ev.recv]
			if !ok {
				continue
			}
			delete(pending, ev.recv)
			end := ev.pos
			if ev.deferred {
				end = fnEnd
			}
			out = append(out, lockRegion{start: lock.pos, end: end})
		}
	}
	return out
}

func firstBlocking(events []opEvent, r lockRegion) (opEvent, bool) {
	for _, ev := range events {
		if ev.kind == opBlocking && ev.pos > r.start && ev.pos < r.end {
			return ev, true
		}
	}
	return opEvent{}, false
}

func blockingCall(pass *analysis.Pass, sel *ast.SelectorExpr, call *ast.CallExpr) (string, bool) {
	if pass.TypesInfo == nil {
		return "", false
	}
	fn, recv := methodOrFunc(pass.TypesInfo, sel)
	if fn == nil {
		return "", false
	}
	if fn.Pkg() == nil {
		return "", false
	}
	if isExcludedReceiver(pass.TypesInfo, sel.X) {
		return "", false
	}
	return classifyCall(fn.Pkg().Path(), fn.Name(), recv, call, pass.TypesInfo)
}

func methodOrFunc(info *types.Info, sel *ast.SelectorExpr) (*types.Func, string) {
	if info == nil {
		return nil, ""
	}
	if selection, ok := info.Selections[sel]; ok {
		fn, ok := selection.Obj().(*types.Func)
		if !ok {
			return nil, ""
		}
		recv := methodReceiverName(fn)
		if recv == "" {
			recv = namedTypeName(selection.Recv())
		}
		return fn, recv
	}
	if fn, ok := info.Uses[sel.Sel].(*types.Func); ok {
		return fn, ""
	}
	return nil, ""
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

func exprKey(expr ast.Expr) string {
	switch x := unparen(expr).(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		base := exprKey(x.X)
		if base == "" {
			return ""
		}
		return base + "." + x.Sel.Name
	case *ast.IndexExpr:
		base := exprKey(x.X)
		if base == "" {
			return ""
		}
		return base + "[" + exprKey(x.Index) + "]"
	case *ast.StarExpr:
		base := exprKey(x.X)
		if base == "" {
			return ""
		}
		return "*" + base
	}
	return ""
}

func isChanExpr(pass *analysis.Pass, expr ast.Expr) bool {
	if pass.TypesInfo == nil {
		return false
	}
	t := pass.TypesInfo.TypeOf(expr)
	if t == nil {
		return false
	}
	_, ok := types.Unalias(t).Underlying().(*types.Chan)
	return ok
}

var excludedTypes = map[string]bool{
	"bytes.Buffer":     true,
	"bytes.Reader":     true,
	"strings.Builder":  true,
	"strings.Reader":   true,
	"net/url.URL":      true,
	"net/url.Values":   true,
	"net/url.Userinfo": true,
	"net/http.Header":  true,
	"net/http.Request": true,
}

func isExcludedReceiver(info *types.Info, expr ast.Expr) bool {
	return isInMemoryType(info.TypeOf(expr))
}

func isInMemoryType(t types.Type) bool {
	if t == nil {
		return false
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	if named.Obj().Pkg() == nil {
		return false
	}
	return excludedTypes[named.Obj().Pkg().Path()+"."+named.Obj().Name()]
}

var osFuncs = map[string]bool{
	"Open": true, "OpenFile": true, "ReadFile": true, "WriteFile": true,
	"Create": true, "CreateTemp": true, "Mkdir": true, "MkdirAll": true,
	"MkdirTemp": true, "Remove": true, "RemoveAll": true, "Rename": true,
	"Stat": true, "Lstat": true, "ReadDir": true, "Readlink": true,
	"Chmod": true, "Chown": true, "Truncate": true, "Symlink": true,
	"Link": true, "Getwd": true, "Chdir": true,
}

var osFileMethods = map[string]bool{
	"Read": true, "Write": true, "WriteString": true, "Sync": true,
	"Close": true, "Chmod": true, "Chown": true, "Stat": true,
	"ReadAt": true, "WriteAt": true, "Truncate": true, "ReadDir": true,
	"Readdir": true, "Readdirnames": true,
}

var osRootMethods = map[string]bool{
	"Open": true, "OpenFile": true, "Create": true, "Mkdir": true,
	"MkdirAll": true, "Remove": true, "RemoveAll": true, "Rename": true,
	"Stat": true, "Lstat": true, "Readlink": true, "Chmod": true,
	"Chown": true, "Chtimes": true, "Link": true, "Symlink": true,
	"Close": true,
}

var execMethods = map[string]bool{
	"Run": true, "Output": true, "CombinedOutput": true, "Start": true, "Wait": true,
}

var ioFuncs = map[string]bool{
	"ReadAll": true, "ReadFull": true, "ReadAtLeast": true,
	"Copy": true, "CopyN": true, "CopyBuffer": true, "WriteString": true,
}

var ioIfaceTypes = map[string]bool{
	"Reader": true, "Writer": true, "Closer": true, "ReadCloser": true,
	"WriteCloser": true, "ReadWriteCloser": true, "ReadWriter": true,
	"ReaderAt": true, "WriterAt": true, "ReaderFrom": true, "WriterTo": true,
}

var ioMethods = map[string]bool{
	"Read": true, "Write": true, "Close": true, "ReadAt": true, "WriteAt": true,
	"ReadFrom": true, "WriteTo": true,
}

var netConnTypes = map[string]bool{
	"Conn": true, "TCPConn": true, "UDPConn": true, "UnixConn": true,
	"IPConn": true, "Listener": true, "TCPListener": true, "UDPListener": true,
	"UnixListener": true, "PacketConn": true,
}

var netIOMethods = map[string]bool{
	"Read": true, "Write": true, "Close": true, "Accept": true,
	"AcceptTCP": true, "AcceptUDP": true, "AcceptUnix": true,
	"ReadFrom": true, "WriteTo": true, "ReadFromUDP": true, "WriteToUDP": true,
	"ReadFromIP": true, "WriteToIP": true, "ReadMsgUDP": true, "WriteMsgUDP": true,
	"ReadMsgIP": true, "WriteMsgIP": true, "ReadMsgUnix": true, "WriteMsgUnix": true,
}

var httpFuncs = map[string]bool{
	"Get": true, "Post": true, "PostForm": true, "Head": true,
	"ListenAndServe": true, "ListenAndServeTLS": true,
}

var httpClientMethods = map[string]bool{
	"Do": true, "Get": true, "Post": true, "PostForm": true, "Head": true,
}

var sqlTypes = map[string]bool{
	"DB": true, "Conn": true, "Tx": true, "Stmt": true, "Rows": true, "Row": true,
}

var sqlExact = map[string]bool{
	"Commit": true, "Rollback": true, "Scan": true, "Next": true,
	"NextResultSet": true, "Close": true, "Ping": true, "PingContext": true,
	"Conn": true, "Begin": true, "BeginTx": true,
}

func classifyCall(pkgPath, name, recv string, call *ast.CallExpr, info *types.Info) (string, bool) {
	switch pkgPath {
	case "os":
		return classifyOS(name, recv)
	case "io":
		return classifyIO(name, recv, call, info)
	case "net":
		return classifyNet(name, recv)
	case "net/http":
		return classifyHTTP(name, recv)
	}
	return classifyOther(pkgPath, name, recv)
}

func classifyOther(pkgPath, name, recv string) (string, bool) {
	switch pkgPath {
	case "os/exec":
		return classified(recv == "Cmd" && execMethods[name], "exec.Cmd."+name)
	case "time":
		return classified(recv == "" && name == "Sleep", "time.Sleep")
	case "database/sql":
		return classified(sqlTypes[recv] && blockingSQLName(name), "sql."+recv+"."+name)
	}
	return "", false
}

func classified(ok bool, desc string) (string, bool) {
	if !ok {
		return "", false
	}
	return desc, true
}

func classifyOS(name, recv string) (string, bool) {
	switch recv {
	case "":
		if osFuncs[name] {
			return "os." + name, true
		}
	case "File":
		if osFileMethods[name] {
			return "os.File." + name, true
		}
	case "Root":
		if osRootMethods[name] {
			return "os.Root." + name, true
		}
	}
	return "", false
}

func classifyIO(name, recv string, call *ast.CallExpr, info *types.Info) (string, bool) {
	if recv == "" {
		if ioFuncs[name] && !ioArgsInMemory(name, call.Args, info) {
			return "io." + name, true
		}
		return "", false
	}
	if ioIfaceTypes[recv] && ioMethods[name] {
		return "io." + recv + "." + name, true
	}
	return "", false
}

func ioArgsInMemory(name string, args []ast.Expr, info *types.Info) bool {
	switch name {
	case "ReadAll", "ReadFull", "ReadAtLeast", "WriteString":
		return len(args) > 0 && isInMemoryType(info.TypeOf(args[0]))
	case "Copy", "CopyN", "CopyBuffer":
		return len(args) > 1 && isInMemoryType(info.TypeOf(args[0])) && isInMemoryType(info.TypeOf(args[1]))
	}
	return false
}

func classifyNet(name, recv string) (string, bool) {
	if recv == "" {
		if strings.HasPrefix(name, "Dial") || strings.HasPrefix(name, "Listen") || strings.HasPrefix(name, "Lookup") {
			return "net." + name, true
		}
		return "", false
	}
	if netMethodBlocks(recv, name) {
		return "net." + recv + "." + name, true
	}
	return "", false
}

func netMethodBlocks(recv, name string) bool {
	if recv == "Dialer" {
		return name == "Dial" || name == "DialContext"
	}
	if recv == "Resolver" {
		return strings.HasPrefix(name, "Lookup")
	}
	return netConnTypes[recv] && netIOMethods[name]
}

func classifyHTTP(name, recv string) (string, bool) {
	if recv == "" {
		if httpFuncs[name] {
			return "http." + name, true
		}
		return "", false
	}
	if recv == "Client" && httpClientMethods[name] {
		return "http.Client." + name, true
	}
	if recv == "Transport" && name == "RoundTrip" {
		return "http.Transport.RoundTrip", true
	}
	return "", false
}

func blockingSQLName(name string) bool {
	if sqlExact[name] {
		return true
	}
	return strings.HasPrefix(name, "Query") || strings.HasPrefix(name, "Exec") || strings.HasPrefix(name, "Prepare")
}

func hasAck(pass *analysis.Pass, f *ast.File, pos token.Pos) bool {
	line := pass.Fset.Position(pos).Line
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			cline := pass.Fset.Position(c.Slash).Line
			if cline != line && cline != line-1 {
				continue
			}
			if law, _, ok := acks.Comment(c.Text); ok && law == "G-06" {
				return true
			}
		}
	}
	return false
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
