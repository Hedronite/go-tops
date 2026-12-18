package g05_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g05"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-05", "src"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g05.Analyzer, "./tp", "./tn", "./ts")
}
