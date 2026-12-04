package g42

import (
	"go/ast"
	"go/token"
	"slices"
)

// readsProfile is the second form (GO_TOPS.md §7), in source order within
// TestMain: m.Run; then WriteTo of the goroutineleak profile, which runs the
// detection; only then Count, whose value is used; and an exit after it. A Count
// read before the write is always zero, so it disqualifies the body.
func readsProfile(body *ast.BlockStmt, names map[string]string, m string) bool {
	run := firstCall(body, func(c *ast.CallExpr) bool {
		x, sel := selector(c.Fun)
		return x == m && sel == "Run"
	})
	if !run.IsValid() {
		return false
	}
	on := profileCalls(body, names)
	write := firstAfter(on["WriteTo"], run)
	if !write.IsValid() || len(on["Count"]) == 0 || min(on["Count"][0], write) != write {
		return false
	}
	count := firstUsed(body, on["Count"])
	if !count.IsValid() {
		return false
	}
	return firstAfter(exits(body, names), count).IsValid()
}

// profileCalls is the positions of the method calls on the goroutineleak
// profile, by method, in source order: a call chained on the Lookup, or one on
// a variable the Lookup was assigned to.
func profileCalls(body *ast.BlockStmt, names map[string]string) map[string][]token.Pos {
	held := profileNames(body, names)
	calls := map[string][]token.Pos{}
	ast.Inspect(body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		s, ok := c.Fun.(*ast.SelectorExpr)
		if ok && isProfile(s.X, names, held) {
			calls[s.Sel.Name] = append(calls[s.Sel.Name], c.Pos())
		}
		return true
	})
	for _, at := range calls {
		slices.Sort(at)
	}
	return calls
}

func isLeakLookup(e ast.Expr, names map[string]string) bool {
	c, ok := e.(*ast.CallExpr)
	if !ok || !isCall(c, names, "runtime/pprof", "Lookup") || len(c.Args) != 1 {
		return false
	}
	lit, ok := c.Args[0].(*ast.BasicLit)
	return ok && lit.Value == `"goroutineleak"`
}

func isProfile(e ast.Expr, names map[string]string, held map[string]bool) bool {
	if id, ok := e.(*ast.Ident); ok {
		return held[id.Name]
	}
	return isLeakLookup(e, names)
}

// profileNames is the variables of body the leak profile is assigned to.
func profileNames(body *ast.BlockStmt, names map[string]string) map[string]bool {
	held := map[string]bool{}
	keep := func(lhs, rhs ast.Expr) {
		if id, ok := lhs.(*ast.Ident); ok && isLeakLookup(rhs, names) {
			held[id.Name] = true
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.AssignStmt:
			for i := range min(len(v.Lhs), len(v.Rhs)) {
				keep(v.Lhs[i], v.Rhs[i])
			}
		case *ast.ValueSpec:
			for i := range min(len(v.Names), len(v.Values)) {
				keep(v.Names[i], v.Values[i])
			}
		}
		return true
	})
	return held
}

// firstUsed is the first of the calls at these positions whose value is used:
// not a statement of its own, and not assigned to blank.
func firstUsed(body *ast.BlockStmt, at []token.Pos) token.Pos {
	unused := map[token.Pos]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.ExprStmt:
			unused[v.X.Pos()] = true
		case *ast.AssignStmt:
			markBlank(v, unused)
		}
		return true
	})
	i := slices.IndexFunc(at, func(p token.Pos) bool { return !unused[p] })
	if i < 0 {
		return token.NoPos
	}
	return at[i]
}

func markBlank(a *ast.AssignStmt, unused map[token.Pos]bool) {
	for i := range min(len(a.Lhs), len(a.Rhs)) {
		if id, ok := a.Lhs[i].(*ast.Ident); ok && id.Name == "_" {
			unused[a.Rhs[i].Pos()] = true
		}
	}
}

// exits is the positions of the calls that set the process's exit status.
func exits(body *ast.BlockStmt, names map[string]string) []token.Pos {
	var out []token.Pos
	ast.Inspect(body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if ok && (isCall(c, names, "os", "Exit") || isFatal(c, names)) {
			out = append(out, c.Pos())
		}
		return true
	})
	slices.Sort(out)
	return out
}

func isFatal(c *ast.CallExpr, names map[string]string) bool {
	return slices.ContainsFunc([]string{"Fatal", "Fatalf", "Fatalln"}, func(fn string) bool {
		return isCall(c, names, "log", fn)
	})
}

func firstCall(body *ast.BlockStmt, match func(*ast.CallExpr) bool) token.Pos {
	var at []token.Pos
	ast.Inspect(body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && match(c) {
			at = append(at, c.Pos())
		}
		return true
	})
	if len(at) == 0 {
		return token.NoPos
	}
	return slices.Min(at)
}

// firstAfter is the first of the sorted positions past after.
func firstAfter(at []token.Pos, after token.Pos) token.Pos {
	i := slices.IndexFunc(at, func(p token.Pos) bool { return max(p, after) != after })
	if i < 0 {
		return token.NoPos
	}
	return at[i]
}
