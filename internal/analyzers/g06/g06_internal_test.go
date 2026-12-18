package g06

import (
	"go/ast"
	"go/token"
	"go/types"
	"testing"
)

func TestFirstBlockingBoundaries(t *testing.T) {
	events := []opEvent{
		{pos: 5, kind: opBlocking, name: "edge"},
		{pos: 10, kind: opBlocking, name: "inside"},
		{pos: 20, kind: opBlocking, name: "edge"},
	}
	if _, ok := firstBlocking(events, lockRegion{start: 15, end: 20}); ok {
		t.Fatal("blocking op at the region end was included")
	}
	ev, ok := firstBlocking(events, lockRegion{start: 5, end: 21})
	if !ok || ev.pos != 10 {
		t.Fatalf("region (5,21) = %+v, %v; want pos 10", ev, ok)
	}
	ev, ok = firstBlocking(events, lockRegion{start: 4, end: 21})
	if !ok || ev.pos != 5 {
		t.Fatalf("region (4,21) = %+v, %v; want pos 5", ev, ok)
	}
}

func TestMethodReceiverNameWithoutReceiver(t *testing.T) {
	pkg := types.NewPackage("example.com/pkg", "pkg")
	sig := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	fn := types.NewFunc(token.NoPos, pkg, "Func", sig)
	if got := methodReceiverName(fn); got != "" {
		t.Fatalf("methodReceiverName(package func) = %q, want empty", got)
	}
}

func namedTestType(pkgPath, pkgName, typeName string) types.Type {
	pkg := types.NewPackage(pkgPath, pkgName)
	return types.NewNamed(types.NewTypeName(token.NoPos, pkg, typeName, nil), nil, nil)
}

func TestIsInMemoryType(t *testing.T) {
	if isInMemoryType(nil) {
		t.Fatal("nil type reported in memory")
	}
	if isInMemoryType(types.Typ[types.Int]) {
		t.Fatal("basic int reported in memory")
	}
	if isInMemoryType(types.NewPointer(types.Typ[types.Int])) {
		t.Fatal("pointer to int reported in memory")
	}
	buf := namedTestType("bytes", "bytes", "Buffer")
	if !isInMemoryType(buf) {
		t.Fatal("bytes.Buffer not reported in memory")
	}
	if !isInMemoryType(types.NewPointer(buf)) {
		t.Fatal("pointer to bytes.Buffer not reported in memory")
	}
	if isInMemoryType(namedTestType("example.com/pkg", "pkg", "Thing")) {
		t.Fatal("unlisted named type reported in memory")
	}
}

func TestIOArgsInMemory(t *testing.T) {
	buf := ast.NewIdent("buf")
	file := ast.NewIdent("file")
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{
		buf:  {Type: namedTestType("bytes", "bytes", "Buffer")},
		file: {Type: namedTestType("os", "os", "File")},
	}}
	tests := []struct {
		name string
		args []ast.Expr
		want bool
	}{
		{"ReadAll", nil, false},
		{"ReadAll", []ast.Expr{buf}, true},
		{"ReadAll", []ast.Expr{file}, false},
		{"WriteString", []ast.Expr{buf}, true},
		{"Copy", []ast.Expr{buf}, false},
		{"Copy", []ast.Expr{buf, file}, false},
		{"Copy", []ast.Expr{file, buf}, false},
		{"Copy", []ast.Expr{buf, buf}, true},
		{"Unknown", []ast.Expr{buf}, false},
	}
	for _, tt := range tests {
		if got := ioArgsInMemory(tt.name, tt.args, info); got != tt.want {
			t.Errorf("ioArgsInMemory(%q, %d args) = %v, want %v", tt.name, len(tt.args), got, tt.want)
		}
	}
}

func TestClassifyIOMethods(t *testing.T) {
	call := &ast.CallExpr{}
	info := &types.Info{}
	tests := []struct {
		name string
		recv string
		want string
		ok   bool
	}{
		{"Read", "Reader", "io.Reader.Read", true},
		{"Seek", "Reader", "", false},
		{"Read", "Custom", "", false},
		{"Nope", "", "", false},
	}
	for _, tt := range tests {
		got, ok := classifyIO(tt.name, tt.recv, call, info)
		if got != tt.want || ok != tt.ok {
			t.Errorf("classifyIO(%q, %q) = %q, %v; want %q, %v", tt.name, tt.recv, got, ok, tt.want, tt.ok)
		}
	}
}

func TestNetMethodBlocks(t *testing.T) {
	tests := []struct {
		recv string
		name string
		want bool
	}{
		{"Dialer", "Dial", true},
		{"Dialer", "DialContext", true},
		{"Dialer", "Listen", false},
		{"Resolver", "LookupHost", true},
		{"Resolver", "Name", false},
		{"Conn", "Read", true},
		{"Conn", "SetDeadline", false},
		{"Other", "Read", false},
	}
	for _, tt := range tests {
		if got := netMethodBlocks(tt.recv, tt.name); got != tt.want {
			t.Errorf("netMethodBlocks(%q, %q) = %v, want %v", tt.recv, tt.name, got, tt.want)
		}
	}
}

func TestClassifyHTTPMethods(t *testing.T) {
	tests := []struct {
		name string
		recv string
		want string
		ok   bool
	}{
		{"Get", "", "http.Get", true},
		{"Now", "", "", false},
		{"Do", "Client", "http.Client.Do", true},
		{"Do", "Other", "", false},
		{"Other", "Client", "", false},
		{"RoundTrip", "Transport", "http.Transport.RoundTrip", true},
		{"RoundTrip", "Other", "", false},
		{"Other", "Transport", "", false},
	}
	for _, tt := range tests {
		got, ok := classifyHTTP(tt.name, tt.recv)
		if got != tt.want || ok != tt.ok {
			t.Errorf("classifyHTTP(%q, %q) = %q, %v; want %q, %v", tt.name, tt.recv, got, ok, tt.want, tt.ok)
		}
	}
}
