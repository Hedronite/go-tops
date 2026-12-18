package g45_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g45"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-45", "src"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g45.Analyzer, "./tp", "./tn")
}
