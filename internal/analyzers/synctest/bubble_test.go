package synctest_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/synctest"
)

// time.Sleep inside a testing/synctest bubble is legal; outside it is refused.
func TestSynctestBubble(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "src"), synctest.Analyzer, "./bubble", "./outside")
}
