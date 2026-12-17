package g32_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g32"
)

func TestFixtures(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-32"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, root, g32.Analyzer, "tp", "tn")
}
