// Package g42 implements G-42: a package with a go statement in non-test code
// has a leak check in TestMain (GO_TOPS.md §7, §8.2).
//
// The check is a property of a directory, not of one package of a load: the
// TestMain that serves a package may sit in its test files or in its external
// test package, which a pass over the package cannot see. So the analyzer reads
// the directory's test files itself, the ones the build selects. The predicate
// is syntactic, over the body of TestMain only.
package g42

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"go/version"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"

	"golang.org/x/tools/go/analysis"
)

const (
	goleakPath = "go.uber.org/goleak"
	// profileSince is the language version that brings the goroutineleak profile.
	profileSince = "go1.27"

	diagGoleak  = "go statement without a leak check: call goleak.VerifyTestMain(m) from TestMain in this directory (G-42)"
	diagProfile = "go statement without a leak check: in TestMain call goleak.VerifyTestMain(m), or after m.Run write the goroutineleak profile with WriteTo before reading its Count (G-42)"
)

// buildContext is the run's build, when the driver knows it; nil means the
// host's own build.Default (analysistest and tests).
var buildContext atomic.Pointer[build.Context]

// SetBuildContext makes the directory's test files be selected by the run's
// build settings rather than the host's (§6.2, §7).
func SetBuildContext(c build.Context) { buildContext.Store(&c) }

// ResetBuildContext restores the host's own build.Default after a run.
func ResetBuildContext() { buildContext.Store(nil) }

func matchContext() build.Context {
	if c := buildContext.Load(); c != nil {
		return *c
	}
	return build.Default
}

// Analyzer reports every goroutine start of non-test code in a directory whose
// tests have no leak check, one finding per start.
var Analyzer = &analysis.Analyzer{
	Name: "g42",
	Doc:  "flags go statements in a package with no leak check in TestMain (G-42)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	stmts := goStatements(pass)
	if len(stmts) == 0 {
		return nil, nil
	}
	profile := profileAllowed(pass.Pkg.GoVersion())
	dir := filepath.Dir(pass.Fset.Position(stmts[0]).Filename)
	checked, err := dirChecksLeaks(dir, profile)
	if err != nil {
		return nil, err
	}
	if checked {
		return nil, nil
	}
	diag := diagGoleak
	if profile {
		diag = diagProfile
	}
	for _, pos := range stmts {
		pass.Reportf(pos, "%s", diag)
	}
	return nil, nil
}

// goStatements is every go statement of the pass's non-test files, generated
// files and init functions included.
func goStatements(pass *analysis.Pass) []token.Pos {
	var out []token.Pos
	for _, f := range pass.Files {
		if strings.HasSuffix(pass.Fset.File(f.Pos()).Name(), "_test.go") {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.GoStmt:
				out = append(out, x.Pos())
			case *ast.CallExpr:
				if isGoroutineGoCall(pass, x) {
					out = append(out, x.Pos())
				}
			}
			return true
		})
	}
	return out
}

// isGoroutineGoCall reports a call to sync.WaitGroup.Go or
// golang.org/x/sync/errgroup.Group.Go, which start a goroutine (§7).
func isGoroutineGoCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	if pass.TypesInfo == nil {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Go" {
		return false
	}
	path, name, ok := namedPathName(pass.TypesInfo.TypeOf(sel.X))
	if !ok {
		return false
	}
	switch path {
	case "sync":
		return name == "WaitGroup"
	case "golang.org/x/sync/errgroup":
		return name == "Group"
	}
	return false
}

func namedPathName(t types.Type) (string, string, bool) {
	if t == nil {
		return "", "", false
	}
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return "", "", false
	}
	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return "", "", false
	}
	return obj.Pkg().Path(), obj.Name(), true
}

func profileAllowed(goVersion string) bool {
	lang := version.Lang(goVersion)
	return lang != "" && version.Compare(lang, profileSince) >= 0
}

// dirChecksLeaks reports whether a test file of dir that the build selects has
// a TestMain with a leak check. A test file that does not parse has none.
func dirChecksLeaks(dir string, profile bool) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	for _, e := range entries {
		if !selected(dir, e) {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		if fileChecksLeaks(f, profile) {
			return true, nil
		}
	}
	return false, nil
}

func selected(dir string, e os.DirEntry) bool {
	if e.IsDir() || !strings.HasSuffix(e.Name(), "_test.go") {
		return false
	}
	ctx := matchContext()
	ok, err := ctx.MatchFile(dir, e.Name())
	return err == nil && ok
}

func fileChecksLeaks(f *ast.File, profile bool) bool {
	fn, m := testMain(f)
	if fn == nil {
		return false
	}
	names := importNames(f)
	if callsGoleak(fn.Body, names) {
		return true
	}
	return profile && readsProfile(fn.Body, names, m)
}

// testMain is the file's TestMain and the name of its *testing.M parameter.
func testMain(f *ast.File) (*ast.FuncDecl, string) {
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name.Name != "TestMain" || fn.Body == nil {
			continue
		}
		if m, ok := mParam(fn.Type); ok {
			return fn, m
		}
	}
	return nil, ""
}

func mParam(t *ast.FuncType) (string, bool) {
	if len(t.Params.List) != 1 || len(t.Params.List[0].Names) != 1 {
		return "", false
	}
	star, ok := t.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return "", false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "M" {
		return "", false
	}
	return t.Params.List[0].Names[0].Name, true
}

// importNames maps an import path to the name the file calls it by.
func importNames(f *ast.File) map[string]string {
	names := map[string]string{}
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		name := path[strings.LastIndex(path, "/")+1:]
		if spec.Name != nil {
			name = spec.Name.Name
		}
		names[path] = name
	}
	return names
}

// isCall reports whether c calls fn of the package imported as path.
func isCall(c *ast.CallExpr, names map[string]string, path, fn string) bool {
	name, imported := names[path]
	if !imported {
		return false
	}
	if name == "." {
		id, ok := c.Fun.(*ast.Ident)
		return ok && id.Name == fn
	}
	x, sel := selector(c.Fun)
	return x == name && sel == fn
}

// selector splits a call target "x.sel"; x is empty when it is not a name.
func selector(e ast.Expr) (x, sel string) {
	s, ok := e.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	if id, ok := s.X.(*ast.Ident); ok {
		x = id.Name
	}
	return x, s.Sel.Name
}

// callsGoleak is the first form: goleak.VerifyTestMain, on any Go release.
// goleak.VerifyNone takes a testing.TB and is not it.
func callsGoleak(body *ast.BlockStmt, names map[string]string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && isCall(c, names, goleakPath, "VerifyTestMain") {
			found = true
		}
		return !found
	})
	return found
}
