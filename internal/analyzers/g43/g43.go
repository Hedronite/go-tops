// Package g43 implements G-43: functions named by layers.fuzz.calls have a
// Fuzz* caller and a committed seed corpus.
//
// The analyzer reads the run configuration from internal/analyzers/config.
// With no configured calls it reports nothing. For each <package pattern>:<glob>
// entry that matches the package under analysis, every top-level function whose
// name matches the glob must be called by a Fuzz*(f *testing.F) function in the
// same package (or its external _test package in the same directory) and at
// least one of those callers must have a seed file under
// testdata/fuzz/<FuzzName>/ in the package directory.
package g43

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/analyzers/config"
)

const (
	diagNoCaller = "function %s matches layers.fuzz.calls but no Fuzz* function calls it (G-43)"
	diagNoSeed   = "function %s has Fuzz caller %s but no seed under testdata/fuzz/%s/ (G-43)"
)

type pkgInfo struct {
	name       string
	dir        string
	importPath string
}

type targetFunc struct {
	name string
	pos  token.Pos
}

type fuzzCaller struct {
	name  string
	calls map[string]bool
}

// Analyzer reports layers.fuzz.calls targets missing a Fuzz caller or seed.
var Analyzer = &analysis.Analyzer{
	Name: "g43",
	Doc:  "flags layers.fuzz.calls functions without a Fuzz caller and seed (G-43)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	cfg := config.Load()
	if len(cfg.FuzzCalls) == 0 {
		return nil, nil
	}
	pkg, ok := targetPackage(pass)
	if !ok {
		return nil, nil
	}
	globs := matchingGlobs(cfg, pkg)
	if len(globs) == 0 {
		return nil, nil
	}
	targets := matchingTargets(pass, globs)
	if len(targets) == 0 {
		return nil, nil
	}
	callers := loadCallers(pkg)
	for _, t := range targets {
		reportTarget(pass, pkg, t, callers)
	}
	return nil, nil
}

func targetPackage(pass *analysis.Pass) (pkgInfo, bool) {
	if pass.Pkg == nil || len(pass.Files) == 0 {
		return pkgInfo{}, false
	}
	name := pass.Pkg.Name()
	if name == "" || strings.HasSuffix(name, "_test") {
		return pkgInfo{}, false
	}
	pos := pass.Fset.Position(pass.Files[0].Pos())
	if pos.Filename == "" {
		return pkgInfo{}, false
	}
	return pkgInfo{name: name, dir: filepath.Dir(pos.Filename), importPath: pass.Pkg.Path()}, true
}

func matchingGlobs(cfg config.Config, pkg pkgInfo) []string {
	var out []string
	for _, spec := range cfg.FuzzCalls {
		pattern, glob, ok := splitSpec(spec)
		if !ok || !patternMatches(pattern, cfg.ModuleDir, pkg) {
			continue
		}
		out = append(out, glob)
	}
	return out
}

func splitSpec(spec string) (string, string, bool) {
	i := strings.LastIndex(spec, ":")
	if i < 1 || strings.HasPrefix(spec, "-") {
		return "", "", false
	}
	pattern, glob := spec[:i], spec[i+1:]
	if glob == "" {
		return "", "", false
	}
	if _, err := path.Match(glob, ""); err != nil {
		return "", "", false
	}
	return pattern, glob, true
}

func patternMatches(pattern, moduleDir string, pkg pkgInfo) bool {
	if pattern == "." || strings.HasPrefix(pattern, "./") {
		if moduleDir == "" {
			return false
		}
		rel, err := filepath.Rel(moduleDir, pkg.dir)
		if err != nil {
			return false
		}
		rel = filepath.ToSlash(rel)
		if rel == ".." || strings.HasPrefix(rel, "../") {
			return false
		}
		return pathPatternMatch(path.Clean(pattern), rel)
	}
	return pathPatternMatch(path.Clean(pattern), pkg.importPath)
}

func pathPatternMatch(pattern, value string) bool {
	if pattern == "..." {
		return true
	}
	prefix, wildcard := strings.CutSuffix(pattern, "/...")
	if wildcard {
		return value == prefix || strings.HasPrefix(value, prefix+"/")
	}
	return pattern == value
}

func matchingTargets(pass *analysis.Pass, globs []string) []targetFunc {
	seen := map[string]bool{}
	var out []targetFunc
	for _, f := range pass.Files {
		if isTestFile(pass, f) {
			continue
		}
		out = append(out, fileTargets(f, globs, seen)...)
	}
	return out
}

func fileTargets(f *ast.File, globs []string, seen map[string]bool) []targetFunc {
	var out []targetFunc
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv != nil || seen[fd.Name.Name] {
			continue
		}
		if matchesAny(globs, fd.Name.Name) {
			seen[fd.Name.Name] = true
			out = append(out, targetFunc{name: fd.Name.Name, pos: fd.Pos()})
		}
	}
	return out
}

func matchesAny(globs []string, name string) bool {
	for _, glob := range globs {
		if ok, err := path.Match(glob, name); err == nil && ok {
			return true
		}
	}
	return false
}

func isTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(f.Pos()).Filename, "_test.go")
}

func loadCallers(pkg pkgInfo) []fuzzCaller {
	entries, err := os.ReadDir(pkg.dir)
	if err != nil {
		return nil
	}
	var out []fuzzCaller
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, "_test.go") {
			continue
		}
		out = append(out, fileCallers(filepath.Join(pkg.dir, name), pkg)...)
	}
	return out
}

func fileCallers(filename string, pkg pkgInfo) []fuzzCaller {
	f, err := parser.ParseFile(token.NewFileSet(), filename, nil, 0)
	if err != nil {
		return nil
	}
	if f.Name.Name != pkg.name && f.Name.Name != pkg.name+"_test" {
		return nil
	}
	samePkg := f.Name.Name == pkg.name
	aliases := importAliases(f)
	var out []fuzzCaller
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv != nil || fd.Body == nil || !isFuzzFunc(fd) {
			continue
		}
		calls := collectCalls(fd.Body, samePkg, pkg.importPath, aliases)
		out = append(out, fuzzCaller{name: fd.Name.Name, calls: calls})
	}
	return out
}

func importAliases(f *ast.File) map[string]string {
	aliases := map[string]string{}
	for _, imp := range f.Imports {
		imported := strings.Trim(imp.Path.Value, "\"`")
		alias := path.Base(imported)
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		if alias != "_" && alias != "." {
			aliases[alias] = imported
		}
	}
	return aliases
}

func isFuzzFunc(fd *ast.FuncDecl) bool {
	if !strings.HasPrefix(fd.Name.Name, "Fuzz") || fd.Type.Params == nil || len(fd.Type.Params.List) != 1 {
		return false
	}
	return isTestingF(fd.Type.Params.List[0].Type)
}

func isTestingF(expr ast.Expr) bool {
	star, ok := unparen(expr).(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := unparen(star.X).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "testing" && sel.Sel.Name == "F"
}

func collectCalls(body *ast.BlockStmt, samePkg bool, importPath string, aliases map[string]string) map[string]bool {
	calls := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := unparen(call.Fun).(type) {
		case *ast.Ident:
			if samePkg {
				calls[fun.Name] = true
			}
		case *ast.SelectorExpr:
			if id, ok := fun.X.(*ast.Ident); ok && aliases[id.Name] == importPath {
				calls[fun.Sel.Name] = true
			}
		}
		return true
	})
	return calls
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

func reportTarget(pass *analysis.Pass, pkg pkgInfo, t targetFunc, callers []fuzzCaller) {
	calling := make([]fuzzCaller, 0, len(callers))
	for _, c := range callers {
		if c.calls[t.name] {
			calling = append(calling, c)
		}
	}
	if len(calling) == 0 {
		pass.Reportf(t.pos, diagNoCaller, t.name)
		return
	}
	caller, seeded := seededCaller(pkg.dir, calling)
	if seeded {
		return
	}
	pass.Reportf(t.pos, diagNoSeed, t.name, caller, caller)
}

func seededCaller(dir string, callers []fuzzCaller) (string, bool) {
	for _, c := range callers {
		if hasSeedFile(filepath.Join(dir, "testdata", "fuzz", c.name)) {
			return c.name, true
		}
	}
	return callers[0].name, false
}

func hasSeedFile(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			return true
		}
	}
	return false
}
