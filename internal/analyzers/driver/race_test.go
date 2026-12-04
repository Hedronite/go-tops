package driver_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Hedronite/go-tops/internal/analyzers/driver"
)

// raceModule is a module in which many packages range over the result of a
// standard-library call whose type is a generic instance read from export
// data. The instance is shared by every importer and expanded on first use, so
// the packages' type checks reach the two go/types paths of the L18 race on one
// type: callExpr asks whether it is complete while range expands it.
func raceModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{"go.mod": "module example.com/loadrace\n\ngo 1.26\n"}
	for i := range 64 {
		files[fmt.Sprintf("p%02d/p.go", i)] = fmt.Sprintf("package p%02d\n\nimport \"strings\"\n\n// F calls and ranges.\nfunc F(s string) {\n\tfor range strings.SplitSeq(s, \",\") {\n\t}\n}\n", i)
	}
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

// TestRunLoadsWithoutATypeCheckerRace reproduces L18: under -race a parallel
// type check of this module reports a data race in go/types.
func TestRunLoadsWithoutATypeCheckerRace(t *testing.T) {
	dir := raceModule(t)
	// Each load makes new instances, so each is one more chance to collide.
	for range 4 {
		if _, err := driver.Run(context.Background(), dir); err != nil {
			t.Fatal(err)
		}
	}
}
