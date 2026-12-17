package g43

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/analyzers/config"
)

func parseSource(t *testing.T, name, src string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	return fset, f
}

func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSplitSpec(t *testing.T) {
	cases := []struct {
		spec    string
		pattern string
		glob    string
		ok      bool
	}{
		{"./internal/spec:Parse*", "./internal/spec", "Parse*", true},
		{"a:Parse*", "a", "Parse*", true},
		{"example.com/m:pkg:Parse*", "example.com/m:pkg", "Parse*", true},
		{"noseparator", "", "", false},
		{":Parse*", "", "", false},
		{"-./x:Parse*", "", "", false},
		{"./x:", "", "", false},
		{"./x:[", "", "", false},
	}
	for _, c := range cases {
		pattern, glob, ok := splitSpec(c.spec)
		if ok != c.ok || pattern != c.pattern || glob != c.glob {
			t.Errorf("splitSpec(%q) = %q, %q, %v; want %q, %q, %v", c.spec, pattern, glob, ok, c.pattern, c.glob, c.ok)
		}
	}
}

func TestPatternMatches(t *testing.T) {
	pkg := pkgInfo{dir: "/mod/internal/pkg", importPath: "example.com/mod/internal/pkg"}
	cases := []struct {
		name      string
		pattern   string
		moduleDir string
		pkg       pkgInfo
		want      bool
	}{
		{"relative exact", "./internal/pkg", "/mod", pkg, true},
		{"relative mismatch", "./internal/other", "/mod", pkg, false},
		{"module root", ".", "/mod", pkgInfo{dir: "/mod"}, true},
		{"all relative", "./...", "/mod", pkg, true},
		{"relative wildcard", "./internal/...", "/mod", pkg, true},
		{"relative wildcard exact prefix", "./example.com/mod/internal/...", "/mod", pkgInfo{dir: "/mod/example.com/mod/internal"}, true},
		{"relative wildcard boundary", "./internal/...", "/mod", pkgInfo{dir: "/mod/internalx"}, false},
		{"relative wildcard other", "./internal/...", "/mod", pkgInfo{dir: "/mod/other"}, false},
		{"no module dir", "./internal/pkg", "", pkg, false},
		{"outside module", "./other", "/mod", pkgInfo{dir: "/other"}, false},
		{"outside parent", "./...", "/mod/sub", pkgInfo{dir: "/mod"}, false},
		{"outside sibling", "./...", "/mod/sub", pkgInfo{dir: "/mod/other"}, false},
		{"import exact", "example.com/mod/internal/pkg", "", pkg, true},
		{"import mismatch", "example.com/other/pkg", "", pkg, false},
		{"import wildcard", "example.com/mod/...", "", pkg, true},
		{"import all", "...", "", pkg, true},
		{"import wildcard boundary", "example.com/mo/...", "", pkg, false},
	}
	for _, c := range cases {
		if got := patternMatches(c.pattern, c.moduleDir, c.pkg); got != c.want {
			t.Errorf("%s: patternMatches(%q, %q) = %v, want %v", c.name, c.pattern, c.moduleDir, got, c.want)
		}
	}
	if !pathPatternMatch("a/...", "a") || !pathPatternMatch("a/...", "a/b") {
		t.Fatal("wildcard should match prefix and child")
	}
}

func TestMatchingGlobs(t *testing.T) {
	pkg := pkgInfo{dir: "/mod/pkg", importPath: "example.com/mod/pkg"}
	cfg := config.Config{
		ModuleDir: "/mod",
		FuzzCalls: []string{"./pkg:Parse*", "bad", "./other:Other*", "./pkg:Decode"},
	}
	got := matchingGlobs(cfg, pkg)
	if len(got) != 2 || got[0] != "Parse*" || got[1] != "Decode" {
		t.Fatalf("matchingGlobs = %v, want [Parse* Decode]", got)
	}
}

func TestMatchingTargetsAndFileTargets(t *testing.T) {
	fset, f := parseSource(t, "/mod/pkg/a.go", `package pkg
func ParseA() {}
func Other() {}
type T struct{}
func (T) ParseMethod() {}
`)
	testFile, err := parser.ParseFile(fset, "/mod/pkg/a_test.go", `package pkg
func ParseTest() {}
`, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	globs := []string{"Parse*", "["}
	pass := &analysis.Pass{Fset: fset, Files: []*ast.File{f, testFile}}
	targets := matchingTargets(pass, globs)
	if len(targets) != 1 || targets[0].name != "ParseA" {
		t.Fatalf("targets = %+v, want ParseA", targets)
	}
	seen := map[string]bool{"ParseA": true}
	if got := fileTargets(f, globs, seen); len(got) != 0 {
		t.Fatalf("seen duplicate targets = %+v, want none", got)
	}
	if !matchesAny(globs, "ParseA") || matchesAny(globs, "Other") || matchesAny([]string{"["}, "ParseA") {
		t.Fatal("matchesAny mismatch")
	}
}

func TestTargetPackage(t *testing.T) {
	if _, ok := targetPackage(&analysis.Pass{}); ok {
		t.Fatal("nil package should fail")
	}
	_, anyFile := parseSource(t, "/mod/p.go", "package p\n")
	if _, ok := targetPackage(&analysis.Pass{Pkg: types.NewPackage("example.com/p", "p")}); ok {
		t.Fatal("no files should fail")
	}
	if _, ok := targetPackage(&analysis.Pass{Fset: token.NewFileSet(), Files: []*ast.File{anyFile}}); ok {
		t.Fatal("nil package with files should fail")
	}
	_, f := parseSource(t, "/mod/p.go", "package p\n")
	pkg := types.NewPackage("example.com/p", "p")
	if got, ok := targetPackage(&analysis.Pass{Fset: token.NewFileSet(), Pkg: pkg, Files: []*ast.File{f}}); ok || got.name != "" {
		t.Fatalf("empty filename = %+v %v, want false", got, ok)
	}
	fset, f := parseSource(t, "/mod/p.go", "package p\n")
	got, ok := targetPackage(&analysis.Pass{Fset: fset, Pkg: pkg, Files: []*ast.File{f}})
	if !ok || got.name != "p" || got.dir != "/mod" || got.importPath != "example.com/p" {
		t.Fatalf("targetPackage = %+v %v", got, ok)
	}
	ext := types.NewPackage("example.com/p_test", "p_test")
	if _, ok := targetPackage(&analysis.Pass{Fset: fset, Pkg: ext, Files: []*ast.File{f}}); ok {
		t.Fatal("external test package should be skipped")
	}
}

func TestLoadCallersAndAliases(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "good_test.go", `package p
import "testing"
func Parse() {}
func FuzzParse(f *testing.F) { Parse(); Helper() }
func Helper() {}
func FuzzWrongSig(f *testing.F, x int) {}
func NotFuzz(f *testing.F) {}
type T struct{}
func (T) FuzzMethod(f *testing.F) {}
`)
	writeFile(t, dir, "ext_test.go", `package p_test
import (
	"testing"
	e "example.com/p"
	_ "example.com/blank"
	. "example.com/dot"
)
func local() {}
func FuzzExt(f *testing.F) { e.Parse(); local() }
`)
	writeFile(t, dir, "other_test.go", `package other
import "testing"
func FuzzOther(f *testing.F) { Parse() }
`)
	writeFile(t, dir, "broken_test.go", `package p
func (
`)
	writeFile(t, dir, "plain.go", `package p
import "testing"
func FuzzPlain(f *testing.F) { Parse() }
`)
	writeFile(t, dir, "notes.txt", "not go\n")
	if err := os.Mkdir(filepath.Join(dir, "sub_test.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	pkg := pkgInfo{name: "p", dir: dir, importPath: "example.com/p"}
	callers := loadCallers(pkg)
	if len(callers) != 2 {
		t.Fatalf("callers = %+v, want FuzzParse and FuzzExt", callers)
	}
	byName := map[string]fuzzCaller{}
	for _, c := range callers {
		byName[c.name] = c
	}
	if !byName["FuzzParse"].calls["Parse"] || !byName["FuzzParse"].calls["Helper"] {
		t.Fatalf("same-package calls = %v", byName["FuzzParse"].calls)
	}
	if !byName["FuzzExt"].calls["Parse"] || byName["FuzzExt"].calls["local"] {
		t.Fatalf("external calls = %v", byName["FuzzExt"].calls)
	}
}

func TestFileCallersExternalOnlyCountsQualifiedCalls(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "ext_test.go", `package p_test
import (
	"testing"
	e "example.com/p"
	other "example.com/other"
)
func FuzzExt(f *testing.F) { Direct(); e.Qualified(); other.Other() }
`)
	pkg := pkgInfo{name: "p", dir: dir, importPath: "example.com/p"}
	callers := fileCallers(filepath.Join(dir, "ext_test.go"), pkg)
	if len(callers) != 1 || !callers[0].calls["Qualified"] || callers[0].calls["Direct"] || callers[0].calls["Other"] {
		t.Fatalf("callers = %+v", callers)
	}
}

func TestImportAliases(t *testing.T) {
	_, f := parseSource(t, "p.go", `package p
import (
	"example.com/default"
	alias "example.com/alias"
	_ "example.com/blank"
	. "example.com/dot"
)
`)
	aliases := importAliases(f)
	if aliases["default"] != "example.com/default" || aliases["alias"] != "example.com/alias" {
		t.Fatalf("aliases = %v", aliases)
	}
	if _, ok := aliases["_"]; ok {
		t.Fatal("blank import alias should be skipped")
	}
	if len(aliases) != 2 {
		t.Fatalf("aliases = %v, want 2 entries", aliases)
	}
}

func TestIsFuzzFunc(t *testing.T) {
	_, f := parseSource(t, "p_test.go", `package p
import "testing"
func FuzzOk(f *testing.F) {}
func FuzzNoParams() {}
func FuzzTwo(f *testing.F, x int) {}
func FuzzB(f *testing.B) {}
func FuzzNotStar(f testing.F) {}
func FuzzParen(f (*testing.F)) {}
`)
	got := map[string]bool{}
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok {
			got[fd.Name.Name] = isFuzzFunc(fd)
		}
	}
	want := map[string]bool{"FuzzOk": true, "FuzzNoParams": false, "FuzzTwo": false, "FuzzB": false, "FuzzNotStar": false, "FuzzParen": true}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s: isFuzzFunc = %v, want %v", name, got[name], w)
		}
	}
	// Direct syntactic shapes that the parser cannot produce in a signature.
	if isTestingF(ast.NewIdent("F")) {
		t.Fatal("ident F is not *testing.F")
	}
	if isTestingF(&ast.StarExpr{X: ast.NewIdent("F")}) {
		t.Fatal("star ident is not *testing.F")
	}
	if isTestingF(&ast.StarExpr{X: &ast.SelectorExpr{X: &ast.SelectorExpr{X: ast.NewIdent("a"), Sel: ast.NewIdent("b")}, Sel: ast.NewIdent("F")}}) {
		t.Fatal("nested selector is not *testing.F")
	}
	if isTestingF(&ast.StarExpr{X: &ast.SelectorExpr{X: ast.NewIdent("other"), Sel: ast.NewIdent("F")}}) {
		t.Fatal("other.F is not *testing.F")
	}
}

func TestCollectCalls(t *testing.T) {
	_, f := parseSource(t, "p_test.go", `package p
func FuzzX(f *testing.F) {
	Direct()
	(paren)()
	e.Qualified()
	other.Other()
	x.y.Nested()
}
`)
	var body *ast.BlockStmt
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Name.Name == "FuzzX" {
			body = fd.Body
		}
	}
	aliases := map[string]string{"e": "example.com/p", "other": "example.com/other"}
	same := collectCalls(body, true, "example.com/p", aliases)
	if !same["Direct"] || !same["paren"] || !same["Qualified"] || same["Other"] || same["Nested"] {
		t.Fatalf("same-package calls = %v", same)
	}
	ext := collectCalls(body, false, "example.com/p", aliases)
	if len(ext) != 1 || !ext["Qualified"] {
		t.Fatalf("external calls = %v, want only Qualified", ext)
	}
}

func TestReportTargetAndSeeds(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "testdata/fuzz/FuzzGood/seed", "go test fuzz v1\n[]byte(\"x\")\n")
	if err := os.MkdirAll(filepath.Join(dir, "testdata", "fuzz", "FuzzEmpty"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "testdata/fuzz/FuzzGood/sub/not-a-file", "nested\n")
	pkg := pkgInfo{name: "p", dir: dir, importPath: "example.com/p"}
	callers := []fuzzCaller{
		{name: "FuzzGood", calls: map[string]bool{"ParseGood": true}},
		{name: "FuzzEmpty", calls: map[string]bool{"ParseEmpty": true}},
		{name: "FuzzMissing", calls: map[string]bool{"ParseMissing": true}},
		{name: "FuzzUnused", calls: map[string]bool{"Other": true}},
	}
	fset, f := parseSource(t, filepath.Join(dir, "p.go"), "package p\nfunc ParseGood() {}\nfunc ParseEmpty() {}\nfunc ParseMissing() {}\nfunc NoCaller() {}\n")
	_ = f
	var reports []string
	pass := &analysis.Pass{
		Fset: fset,
		Report: func(d analysis.Diagnostic) {
			reports = append(reports, d.Message)
		},
	}
	reportTarget(pass, pkg, targetFunc{name: "NoCaller", pos: f.Pos()}, callers)
	reportTarget(pass, pkg, targetFunc{name: "ParseMissing", pos: f.Pos()}, callers)
	reportTarget(pass, pkg, targetFunc{name: "ParseEmpty", pos: f.Pos()}, callers)
	reportTarget(pass, pkg, targetFunc{name: "ParseGood", pos: f.Pos()}, callers)
	if len(reports) != 3 {
		t.Fatalf("reports = %v, want 3", reports)
	}
	if !strings.Contains(reports[0], "no Fuzz* function calls it") {
		t.Errorf("no caller report = %q", reports[0])
	}
	if !strings.Contains(reports[1], "FuzzMissing") || !strings.Contains(reports[1], "no seed") {
		t.Errorf("missing seed report = %q", reports[1])
	}
	if !strings.Contains(reports[2], "FuzzEmpty") || !strings.Contains(reports[2], "no seed") {
		t.Errorf("empty seed dir report = %q", reports[2])
	}
	if name, ok := seededCaller(dir, callers[:2]); !ok || name != "FuzzGood" {
		t.Fatalf("seededCaller first two = %q %v", name, ok)
	}
	if name, ok := seededCaller(dir, []fuzzCaller{callers[2], callers[0]}); !ok || name != "FuzzGood" {
		t.Fatalf("seededCaller second seeded = %q %v", name, ok)
	}
	if name, ok := seededCaller(dir, callers[2:3]); ok || name != "FuzzMissing" {
		t.Fatalf("seededCaller missing = %q %v", name, ok)
	}
	if hasSeedFile(filepath.Join(dir, "missing")) {
		t.Fatal("missing dir should not have a seed")
	}
}

func TestRunEarlyReturns(t *testing.T) {
	t.Cleanup(config.Reset)
	dir := t.TempDir()
	writeFile(t, dir, "p.go", "package p\nfunc Other() {}\n")
	fset, f := parseSource(t, filepath.Join(dir, "p.go"), "package p\nfunc Other() {}\n")
	pkg := types.NewPackage("example.com/p", "p")
	pass := &analysis.Pass{Fset: fset, Pkg: pkg, Files: []*ast.File{f}, Report: func(analysis.Diagnostic) {
		t.Fatal("unexpected diagnostic")
	}}
	config.Reset()
	if _, err := run(pass); err != nil {
		t.Fatal(err)
	}
	config.Set(config.Config{ModuleDir: dir, FuzzCalls: []string{".:Parse*"}})
	if _, err := run(pass); err != nil {
		t.Fatal(err)
	}
	config.Set(config.Config{ModuleDir: dir, FuzzCalls: []string{"./other:Parse*"}})
	if _, err := run(pass); err != nil {
		t.Fatal(err)
	}
	config.Set(config.Config{ModuleDir: dir, FuzzCalls: []string{".:Other"}})
	if _, err := run(&analysis.Pass{}); err != nil {
		t.Fatal(err)
	}
}
