package g27_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/config"
	"github.com/Hedronite/go-tops/internal/analyzers/g27"
)

func fixtureRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-27"))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestFixturesRaceOff(t *testing.T) {
	t.Cleanup(config.Reset)
	config.Set(config.Config{Race: false})
	analysistest.Run(t, fixtureRoot(t), g27.Analyzer, "tp", "tc")
}

func TestFixturesRaceOn(t *testing.T) {
	t.Cleanup(config.Reset)
	config.Set(config.Config{Race: true})
	analysistest.Run(t, fixtureRoot(t), g27.Analyzer, "tr")
}
