// Package g24 implements G-24: no package-level mutable state in library-core.
//
// The analyzer refuses package-level var declarations in non-test files while
// allowing blank interface assertions (var _ I = ...), immutable sentinel
// errors from errors.New or fmt.Errorf, compiled regular expressions from
// regexp.MustCompile or regexp.MustCompilePOSIX, //go:embed vars, and
// declarations accompanied by //tops:ack G-24 with a rationale of at least
// three words.
package g24

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/acks"
)

const diagVar = "package-level mutable var; use const, a function, or add //tops:ack G-24 <reason> (G-24)"

type qualified struct {
	pkg  string
	name string
}

var immutableCalls = map[qualified]bool{
	{"errors", "New"}:              true,
	{"fmt", "Errorf"}:              true,
	{"regexp", "MustCompile"}:      true,
	{"regexp", "MustCompilePOSIX"}: true,
}

// Analyzer reports package-level mutable var declarations in non-test code.
var Analyzer = &analysis.Analyzer{
	Name: "g24",
	Doc:  "flags package-level mutable var declarations (G-24)",
	Run:  run,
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
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		if gd.Tok == token.VAR {
			inspectGenDecl(pass, f, gd)
		}
	}
}

func inspectGenDecl(pass *analysis.Pass, f *ast.File, gd *ast.GenDecl) {
	for _, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		checkSpec(pass, f, gd, vs)
	}
}

func checkSpec(pass *analysis.Pass, f *ast.File, gd *ast.GenDecl, vs *ast.ValueSpec) {
	if specAllowed(pass, gd, vs) || hasAck(pass, f, vs.Pos()) {
		return
	}
	pass.Reportf(vs.Pos(), "%s", diagVar)
}

func specAllowed(pass *analysis.Pass, gd *ast.GenDecl, vs *ast.ValueSpec) bool {
	if allBlank(vs.Names) {
		return true
	}
	if hasEmbed(gd, vs) {
		return true
	}
	return immutable(pass, vs)
}

func allBlank(names []*ast.Ident) bool {
	if len(names) == 0 {
		return false
	}
	for _, n := range names {
		if n.Name != "_" {
			return false
		}
	}
	return true
}

func hasEmbed(gd *ast.GenDecl, vs *ast.ValueSpec) bool {
	return embedDoc(gd.Doc) || embedDoc(vs.Doc)
}

func embedDoc(cg *ast.CommentGroup) bool {
	if cg == nil {
		return false
	}
	for _, c := range cg.List {
		if strings.HasPrefix(strings.TrimSpace(c.Text), "//go:embed") {
			return true
		}
	}
	return false
}

func immutable(pass *analysis.Pass, vs *ast.ValueSpec) bool {
	if len(vs.Values) == 0 || len(vs.Values) != len(vs.Names) {
		return false
	}
	for _, v := range vs.Values {
		if !isImmutableInit(pass, v) {
			return false
		}
	}
	return true
}

func isImmutableInit(pass *analysis.Pass, expr ast.Expr) bool {
	call, ok := unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	pkg, name, ok := callee(pass, call.Fun)
	if !ok {
		return false
	}
	return immutableCalls[qualified{pkg, name}]
}

func callee(pass *analysis.Pass, fun ast.Expr) (string, string, bool) {
	sel, ok := unparen(fun).(*ast.SelectorExpr)
	if !ok {
		return "", "", false
	}
	if pass.TypesInfo != nil {
		if fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func); ok && fn.Pkg() != nil {
			return fn.Pkg().Path(), fn.Name(), true
		}
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", "", false
	}
	return id.Name, sel.Sel.Name, true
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

func isTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(f.Pos()).Filename, "_test.go")
}

func hasAck(pass *analysis.Pass, f *ast.File, pos token.Pos) bool {
	line := pass.Fset.Position(pos).Line
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			cline := pass.Fset.Position(c.Slash).Line
			if cline != line && cline != line-1 {
				continue
			}
			if isG24Ack(c.Text) {
				return true
			}
		}
	}
	return false
}

func isG24Ack(text string) bool {
	law, _, ok := acks.Comment(text)
	return ok && law == "G-24"
}
