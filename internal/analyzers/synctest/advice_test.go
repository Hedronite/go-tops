package synctest_test

import (
	"go/version"
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/synctest"
)

// A module below Go 1.27 has no synctest.Sleep to be told about.
func TestAdviceBelow127(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "src"), synctest.Analyzer, "./tp", "./tn")
}

func TestAdviceFrom127(t *testing.T) {
	if version.Compare(runtime.Version(), "go1.27") < 0 {
		t.Skipf("the 1.27 fixtures need a 1.27 toolchain, this is %s", runtime.Version())
	}
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go127", "src"), synctest.Analyzer, "./tp")
}
