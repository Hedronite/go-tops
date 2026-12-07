package g42_test

import (
	"go/version"
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/g42"
)

// A module below Go 1.27 passes with goleak.VerifyTestMain only.
func TestGoleakForm(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "src"), g42.Analyzer,
		"./tp/nomain", "./tp/notests", "./tp/verifynone", "./tp/norun", "./tp/elsewhere",
		"./tp/profile126", "./tp/generated", "./tp/excludedmain", "./tp/dotother",
		"./tn/internalmain", "./tn/external", "./tn/alias", "./tn/dot", "./tn/testonly", "./tn/excluded",
		"./tn/wggo")
}

// A module at Go 1.27 or later may use the goroutineleak profile instead.
func TestProfileForm(t *testing.T) {
	if version.Compare(runtime.Version(), "go1.27") < 0 {
		t.Skipf("the 1.27 fixtures need a 1.27 toolchain, this is %s", runtime.Version())
	}
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go127", "src"), g42.Analyzer,
		"./tn/profile", "./tn/chained", "./tn/declared", "./tn/goleak",
		"./tp/nowrite", "./tp/countfirst", "./tp/beforerun", "./tp/discarded",
		"./tp/noexit", "./tp/otherprofile", "./tp/norun", "./tp/otherrun", "./tp/otherlookup")
}
