package g20_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g20"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-20"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g20.Analyzer, "tp", "tn")
}
