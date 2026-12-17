package g43_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/config"
	"github.com/Hedronite/go-tops/internal/analyzers/g43"
)

func fixtureRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "testdata", "laws", "G-43"))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestFixturesReportsMissingCallerAndSeed(t *testing.T) {
	root := fixtureRoot(t)
	t.Cleanup(config.Reset)
	config.Set(config.Config{ModuleDir: filepath.Join(root, "src"), FuzzCalls: []string{"./tp:Parse*"}})
	analysistest.Run(t, root, g43.Analyzer, "tp")
}

func TestFixturesCleanWithCallersAndSeeds(t *testing.T) {
	root := fixtureRoot(t)
	t.Cleanup(config.Reset)
	config.Set(config.Config{ModuleDir: filepath.Join(root, "src"), FuzzCalls: []string{"./tn:Parse*"}})
	analysistest.Run(t, root, g43.Analyzer, "tn")
}

func TestFixturesEmptyCallsClean(t *testing.T) {
	root := fixtureRoot(t)
	t.Cleanup(config.Reset)
	config.Reset()
	analysistest.Run(t, root, g43.Analyzer, "tz")
}
