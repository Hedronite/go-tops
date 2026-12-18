package g46_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g46"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-46", "src"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g46.Analyzer, "./tp", "./tn")
}
