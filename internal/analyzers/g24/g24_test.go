package g24_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g24"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-24"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g24.Analyzer, "tp", "tn")
}
