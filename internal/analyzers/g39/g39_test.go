package g39_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g39"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-39"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g39.Analyzer, "tp", "tn")
}
