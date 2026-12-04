package load

import (
	"go/types"
	"testing"

	"golang.org/x/tools/go/packages"
)

// An import resolves only to a package the graph holds with complete types.
func TestImporterOf(t *testing.T) {
	complete := types.NewPackage("example.com/ok", "ok")
	complete.MarkComplete()
	p := &packages.Package{Imports: map[string]*packages.Package{
		"example.com/ok":         {Types: complete},
		"example.com/untyped":    {},
		"example.com/incomplete": {Types: types.NewPackage("example.com/incomplete", "incomplete")},
	}}
	imp := importerOf(p)
	for path, want := range map[string]*types.Package{"unsafe": types.Unsafe, "example.com/ok": complete} {
		if got, err := imp.Import(path); err != nil || got != want {
			t.Errorf("%s: %v, %v", path, got, err)
		}
	}
	for _, path := range []string{"example.com/missing", "example.com/untyped", "example.com/incomplete"} {
		if got, err := imp.Import(path); err == nil {
			t.Errorf("%s: %v, want an error", path, got)
		}
	}
}

func TestGoVersion(t *testing.T) {
	for name, c := range map[string]struct {
		module *packages.Module
		want   string
	}{
		"no module":      {nil, ""},
		"no go line":     {&packages.Module{}, ""},
		"with a go line": {&packages.Module{GoVersion: "1.27.0"}, "go1.27.0"},
	} {
		if got := goVersion(&packages.Package{Module: c.module}); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
