// Package load type-checks Go packages one at a time.
//
// go/packages checks packages in parallel, and go/types has a data race on a
// generic instance that two checkers share: one expands it while the other asks
// whether it is complete. Packages therefore asks go/packages for metadata and
// export data only, and runs the type checker itself, on one goroutine, each
// package after the ones it imports.
package load

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"slices"

	"golang.org/x/tools/go/gcexportdata"
	"golang.org/x/tools/go/packages"
)

const (
	// typed are the modes that make go/packages run the type checker.
	typed = packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo
	// metadata is what the checker here needs in their place.
	metadata = packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
		packages.NeedImports | packages.NeedDeps | packages.NeedExportFile |
		packages.NeedTypesSizes | packages.NeedModule
)

var errNoExportData = errors.New("no export data")

// Packages is packages.Load for a configuration that asks for syntax and types.
// It returns the same graph: the requested packages, and the ones that import
// one of them, are parsed and checked from source (function bodies only in the
// requested ones), and the others are read from export data. A package with an
// error, or importing one, is IllTyped.
func Packages(cfg *packages.Config, patterns ...string) ([]*packages.Package, error) {
	meta := *cfg
	meta.Mode = cfg.Mode&^typed | metadata
	if meta.Fset == nil {
		meta.Fset = token.NewFileSet()
	}
	initial, err := packages.Load(&meta, patterns...)
	if err != nil {
		return nil, err
	}
	g := newGraph(initial)
	c := checker{fset: meta.Fset, view: g.exportView()}
	for _, p := range g.order {
		c.check(p, g)
		p.IllTyped = illTyped(p)
	}
	return initial, nil
}

// graph is the packages reachable from the requested ones.
type graph struct {
	order   []*packages.Package // each package after the ones it imports
	initial map[*packages.Package]bool
	source  map[*packages.Package]bool // requested, or importing a source package
}

func newGraph(initial []*packages.Package) graph {
	g := graph{initial: map[*packages.Package]bool{}, source: map[*packages.Package]bool{}}
	for _, p := range initial {
		g.initial[p] = true
	}
	seen := map[*packages.Package]bool{}
	for _, p := range initial {
		g.visit(p, seen)
	}
	return g
}

// visit appends p after its imports, in import path order so that a load is
// the same from one run to the next.
func (g *graph) visit(p *packages.Package, seen map[*packages.Package]bool) {
	if seen[p] {
		return
	}
	seen[p] = true
	source := g.initial[p]
	for _, path := range slices.Sorted(maps.Keys(p.Imports)) {
		q := p.Imports[path]
		g.visit(q, seen)
		source = source || g.source[q]
	}
	g.source[p] = source
	g.order = append(g.order, p)
}

// exportView creates every export-data package before any is read, as the
// reader requires: data that mentions a package must find the same object.
func (g graph) exportView() map[string]*types.Package {
	view := map[string]*types.Package{}
	for _, p := range g.order {
		if !g.source[p] && p.PkgPath != "unsafe" {
			view[p.PkgPath] = types.NewPackage(p.PkgPath, p.Name)
		}
	}
	return view
}

type checker struct {
	fset *token.FileSet
	view map[string]*types.Package // export-data packages by path
}

// check gives p its types, and its syntax when it is a source package.
func (c checker) check(p *packages.Package, g graph) {
	p.Fset = c.fset
	switch {
	case p.PkgPath == "unsafe":
		p.Types, p.Syntax = types.Unsafe, []*ast.File{}
		p.TypesInfo = newInfo()
	case g.source[p]:
		c.fromSource(p, g.initial[p])
	default:
		c.fromExportData(p)
	}
}

func (c checker) fromExportData(p *packages.Package) {
	p.Types = c.view[p.PkgPath]
	if p.Types.Complete() {
		return
	}
	if err := c.read(p); err != nil {
		addError(p, packages.UnknownError, err)
	}
}

func (c checker) read(p *packages.Package) (err error) {
	if p.ExportFile == "" {
		return fmt.Errorf("%w for %q", errNoExportData, p.PkgPath)
	}
	f, err := os.Open(p.ExportFile)
	if err != nil {
		return fmt.Errorf("export data of %q: %w", p.PkgPath, err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	r, err := gcexportdata.NewReader(f)
	if err != nil {
		return fmt.Errorf("export data of %q: %w", p.PkgPath, err)
	}
	tpkg, err := gcexportdata.Read(r, c.fset, c.view, p.PkgPath)
	if err != nil {
		return fmt.Errorf("export data of %q: %w", p.PkgPath, err)
	}
	p.Types = tpkg
	return nil
}

func (c checker) fromSource(p *packages.Package, initial bool) {
	p.Types = types.NewPackage(p.PkgPath, p.Name)
	p.Syntax = c.parse(p)
	p.TypesInfo = newInfo()
	conf := types.Config{
		Importer:         importerOf(p),
		IgnoreFuncBodies: !initial,
		Sizes:            p.TypesSizes,
		GoVersion:        goVersion(p),
		Error:            func(err error) { addTypeError(p, err) },
	}
	// The checker reports through conf.Error; its return matters only when it
	// reported nothing, as for a file that needs a newer Go.
	if err := types.NewChecker(&conf, c.fset, p.Types, p.TypesInfo).Files(p.Syntax); err != nil && len(p.Errors) == 0 {
		addError(p, packages.TypeError, err)
	}
}

// parse parses p's compiled files, keeping what parsed of a broken one.
func (c checker) parse(p *packages.Package) []*ast.File {
	var files []*ast.File
	for _, name := range p.CompiledGoFiles {
		f, err := parser.ParseFile(c.fset, name, nil, parser.AllErrors|parser.ParseComments)
		if err != nil {
			addError(p, packages.ParseError, err)
		}
		if f != nil {
			files = append(files, f)
		}
	}
	return files
}

type importerFunc func(path string) (*types.Package, error)

// Import implements types.Importer.
func (f importerFunc) Import(path string) (*types.Package, error) { return f(path) }

// importerOf resolves p's imports to the packages the graph holds for it, so a
// test variant sees the variants it was built against.
func importerOf(p *packages.Package) types.Importer {
	return importerFunc(func(path string) (*types.Package, error) {
		if path == "unsafe" {
			return types.Unsafe, nil
		}
		q := p.Imports[path]
		if q == nil || q.Types == nil || !q.Types.Complete() {
			return nil, fmt.Errorf("no type information for %q", path)
		}
		return q.Types, nil
	})
}

func goVersion(p *packages.Package) string {
	if p.Module == nil || p.Module.GoVersion == "" {
		return ""
	}
	return "go" + p.Module.GoVersion
}

func newInfo() *types.Info {
	return &types.Info{
		Types:        map[ast.Expr]types.TypeAndValue{},
		Defs:         map[*ast.Ident]types.Object{},
		Uses:         map[*ast.Ident]types.Object{},
		Implicits:    map[ast.Node]types.Object{},
		Instances:    map[*ast.Ident]types.Instance{},
		Scopes:       map[ast.Node]*types.Scope{},
		Selections:   map[*ast.SelectorExpr]*types.Selection{},
		FileVersions: map[*ast.File]string{},
	}
}

func addError(p *packages.Package, kind packages.ErrorKind, err error) {
	p.Errors = append(p.Errors, packages.Error{Pos: "-", Msg: err.Error(), Kind: kind})
}

// addTypeError records a type checker error with its position.
func addTypeError(p *packages.Package, err error) {
	var te types.Error
	if !errors.As(err, &te) {
		addError(p, packages.TypeError, err)
		return
	}
	p.TypeErrors = append(p.TypeErrors, te)
	p.Errors = append(p.Errors, packages.Error{Pos: te.Fset.Position(te.Pos).String(), Msg: te.Msg, Kind: packages.TypeError})
}

func illTyped(p *packages.Package) bool {
	if len(p.Errors) > 0 {
		return true
	}
	for _, q := range p.Imports {
		if q.IllTyped {
			return true
		}
	}
	return false
}
