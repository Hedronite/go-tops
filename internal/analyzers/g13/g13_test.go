package g13_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g13"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-13"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g13.Analyzer, "tp", "tn")
}
