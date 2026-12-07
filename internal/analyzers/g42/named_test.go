package g42

import (
	"go/token"
	"go/types"
	"testing"
)

func TestNamedPathName(t *testing.T) {
	pkg := types.NewPackage("sync", "sync")
	obj := types.NewTypeName(token.NoPos, pkg, "WaitGroup", nil)
	named := types.NewNamed(obj, types.NewStruct(nil, nil), nil)
	if path, name, ok := namedPathName(named); !ok || path != "sync" || name != "WaitGroup" {
		t.Fatalf("named = %q %q %v", path, name, ok)
	}
	if path, name, ok := namedPathName(types.NewPointer(named)); !ok || path != "sync" || name != "WaitGroup" {
		t.Fatalf("pointer = %q %q %v", path, name, ok)
	}
	orphan := types.NewNamed(types.NewTypeName(token.NoPos, nil, "Group", nil), types.NewStruct(nil, nil), nil)
	if path, name, ok := namedPathName(orphan); ok {
		t.Fatalf("orphan = %q %q, want false", path, name)
	}
	if _, _, ok := namedPathName(types.Typ[types.Int]); ok {
		t.Fatal("basic type accepted")
	}
	if _, _, ok := namedPathName(nil); ok {
		t.Fatal("nil type accepted")
	}
}
