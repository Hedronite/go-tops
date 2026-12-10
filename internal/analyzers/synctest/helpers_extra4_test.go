package synctest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func parseFile(t *testing.T, src string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "p_test.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestSynctestImportNameAndBubbles(t *testing.T) {
	cases := map[string]string{
		`package p
import "testing/synctest"`: "synctest",
		`package p
import s "testing/synctest"`: "s",
		`package p
import _ "testing/synctest"`: "_",
		`package p
import . "testing/synctest"`: ".",
		`package p
import "testing"`: "",
	}
	for src, want := range cases {
		f := parseFile(t, src)
		if got := synctestImportName(f); got != want {
			t.Errorf("synctestImportName = %q, want %q", got, want)
		}
		if want == "" || want == "_" || want == "." {
			if got := len(synctestBubbles(f)); got != 0 {
				t.Errorf("synctestBubbles for %q = %d, want 0", want, got)
			}
		}
	}
	f := parseFile(t, `package p
import "testing"`)
	f.Imports = append(f.Imports,
		&ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: `"`}},
		&ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: `"testing/synctest"`}},
	)
	if got := synctestImportName(f); got != "synctest" {
		t.Fatalf("invalid import stopped the scan: %q", got)
	}
}

func TestCollectBubbleRanges(t *testing.T) {
	f := parseFile(t, `package p
import s "testing/synctest"
func TestX(t *testing.T) {
	s.Test(t, func(t *testing.T) {})
	s.Wait()
	Foo()
	other.Test(t, func(t *testing.T) {})
	s.Test(t, notALiteral)
}
`)
	if got := len(collectBubbleRanges(f, "synctest")); got != 0 {
		t.Fatalf("wrong import name matched: %d", got)
	}
	if got := len(collectBubbleRanges(f, "s")); got != 1 {
		t.Fatalf("bubble calls = %d, want 1", got)
	}
}

func TestInsideBubble(t *testing.T) {
	bubbles := [][2]token.Pos{{10, 20}}
	for pos, want := range map[token.Pos]bool{9: false, 10: true, 15: true, 20: true, 21: false} {
		if got := insideBubble(pos, bubbles); got != want {
			t.Errorf("insideBubble(%d) = %v, want %v", pos, got, want)
		}
	}
}
