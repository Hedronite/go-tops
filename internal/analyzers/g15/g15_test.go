package g15_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g15"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-15"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g15.Analyzer, "tp", "tn")
}
