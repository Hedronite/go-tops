package load_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/Hedronite/go-tops/internal/analyzers/load"
)

const mode = packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
	packages.NeedImports | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo

func module(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.com/load\n\ngo 1.26\n"
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// sound is a module with every kind of variant a test load makes, a package
// imported by another one, a standard-library import and unsafe.
func sound() map[string]string {
	return map[string]string{
		"a/a.go":      "package a\n\nimport \"unsafe\"\n\n// Size is a size.\nconst Size = unsafe.Sizeof(int(0))\n\n// A is a type.\ntype A struct{ N int }\n\n// New makes one.\nfunc New() A { return A{N: 1} }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\n// Probe is seen by the external test package.\nvar Probe = New\n\nfunc TestA(t *testing.T) {\n\tif New().N != 1 {\n\t\tt.Fatal(\"n\")\n\t}\n}\n",
		"a/x_test.go": "package a_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/load/a\"\n\t\"example.com/load/b\"\n)\n\nfunc TestX(t *testing.T) {\n\tif a.Probe().N != b.Twice(a.Probe()).N/2 {\n\t\tt.Fatal(\"n\")\n\t}\n}\n",
		"b/b.go":      "package b\n\nimport (\n\t\"strings\"\n\n\t\"example.com/load/a\"\n)\n\n// Twice doubles.\nfunc Twice(v a.A) a.A { return a.A{N: v.N * len(strings.Repeat(\"x\", 2))} }\n",
	}
}

// describe is what a caller reads of each requested package.
func describe(pkgs []*packages.Package) []string {
	var out []string
	for _, p := range pkgs {
		var names []string
		if p.Types != nil {
			for _, n := range p.Types.Scope().Names() {
				names = append(names, n+" "+p.Types.Scope().Lookup(n).Type().String())
			}
		}
		uses := 0
		if p.TypesInfo != nil {
			uses = len(p.TypesInfo.Uses)
		}
		var imports []string
		for path, q := range p.Imports {
			imports = append(imports, path+"="+q.ID)
		}
		slices.Sort(imports)
		out = append(out, fmt.Sprintf("%s illtyped=%t files=%d uses=%d imports=%v scope=%v", p.ID, p.IllTyped, len(p.Syntax), uses, imports, names))
	}
	slices.Sort(out)
	return out
}

// The loader returns what go/packages returns, test variants included.
func TestPackagesMatchesGoPackages(t *testing.T) {
	dir := module(t, sound())
	cfg := packages.Config{Mode: mode, Dir: dir, Tests: true}
	want, err := packages.Load(&cfg, "./...")
	if err != nil {
		t.Fatal(err)
	}
	got, err := load.Packages(&cfg, "./...")
	if err != nil {
		t.Fatal(err)
	}
	w, g := describe(want), describe(got)
	if !slices.Equal(w, g) {
		t.Fatalf("go/packages:\n%s\nload:\n%s", strings.Join(w, "\n"), strings.Join(g, "\n"))
	}
	for _, line := range g {
		if strings.Contains(line, "illtyped=true") {
			t.Fatalf("a sound module is ill-typed: %s", line)
		}
	}
	if cfg.Mode != mode || cfg.Fset != nil {
		t.Fatalf("the caller's configuration changed: mode %v fset %v", cfg.Mode, cfg.Fset)
	}
}

func TestPackagesMarksBrokenPackagesAndTheirImporters(t *testing.T) {
	for name, body := range map[string]string{
		"type error":  "package a\n\n// V is wrong.\nvar V int = \"x\"\n",
		"parse error": "package a\n\nfunc {\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := module(t, map[string]string{
				"a/a.go": body,
				"b/b.go": "package b\n\nimport _ \"example.com/load/a\"\n",
				"c/c.go": "package c\n\n// C is fine.\nconst C = 1\n",
			})
			pkgs, err := load.Packages(&packages.Config{Mode: mode, Dir: dir}, "./...")
			if err != nil {
				t.Fatal(err)
			}
			ill := map[string]bool{}
			for _, p := range pkgs {
				ill[p.PkgPath] = p.IllTyped
				if p.PkgPath != "example.com/load/a" {
					continue
				}
				if len(p.Errors) == 0 {
					t.Errorf("no errors on the broken package")
				}
				if name == "type error" && (len(p.TypeErrors) != 1 || kinds(p, packages.TypeError) != 1) {
					t.Errorf("errors %v, type errors %v: want the one type error once", p.Errors, p.TypeErrors)
				}
			}
			want := map[string]bool{"example.com/load/a": true, "example.com/load/b": true, "example.com/load/c": false}
			for path, w := range want {
				if ill[path] != w {
					t.Errorf("%s ill-typed %t, want %t", path, ill[path], w)
				}
			}
		})
	}
}

func kinds(p *packages.Package, kind packages.ErrorKind) int {
	n := 0
	for _, e := range p.Errors {
		if e.Kind == kind {
			n++
		}
	}
	return n
}

func TestPackagesReportsAListFailure(t *testing.T) {
	if _, err := load.Packages(&packages.Config{Mode: mode, Dir: filepath.Join(t.TempDir(), "missing")}, "./..."); err == nil {
		t.Fatal("want an error from a directory that does not exist")
	}
}
