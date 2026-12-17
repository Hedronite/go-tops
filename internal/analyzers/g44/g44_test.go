package g44_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g44"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-44", "src"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g44.Analyzer, "./tp", "./tn", "./ts")
}
