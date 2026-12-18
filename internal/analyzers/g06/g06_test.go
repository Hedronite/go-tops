package g06_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g06"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-06", "src"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g06.Analyzer, "./tp", "./tn", "./ts")
}
