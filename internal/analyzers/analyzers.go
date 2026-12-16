// Package analyzers registers the custom go/analysis passes for Go-TOPS laws.
package analyzers

import (
	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/analyzers/config"
	"github.com/Hedronite/go-tops/internal/analyzers/ctxroot"
	"github.com/Hedronite/go-tops/internal/analyzers/errmatch"
	"github.com/Hedronite/go-tops/internal/analyzers/g42"
	"github.com/Hedronite/go-tops/internal/analyzers/httptimeout"
	"github.com/Hedronite/go-tops/internal/analyzers/sqlparam"
	"github.com/Hedronite/go-tops/internal/analyzers/synctest"
	"github.com/Hedronite/go-tops/internal/analyzers/unsafeuse"
)

// LawID maps an analyzer name to a law id.
var LawID = map[string]string{
	"synctest":    "G-08",
	"errmatch":    "G-11",
	"ctxroot":     "G-17",
	"httptimeout": "G-19",
	"unsafeuse":   "G-25",
	"sqlparam":    "G-38",
	"g42":         "G-42",
}

// G7 activation hook: G-13 (internal/analyzers/g13.Analyzer) and G-15
// (internal/analyzers/g15.Analyzer) are implemented and tested in G2 but stay
// out of this release's driver set until protocol 1.1.0 activates them with:
// add "g13": "G-13" and "g15": "G-15" to LawID; append g13.Analyzer and
// g15.Analyzer to All(); add "G-13": true and "G-15": true to liveReaders and
// analyzerLaws; then update profiles, docs counts, and the example report in
// the same protocol-change PR.

// All is every custom analyzer, in stable order.
func All() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		synctest.Analyzer,
		errmatch.Analyzer,
		ctxroot.Analyzer,
		httptimeout.Analyzer,
		unsafeuse.Analyzer,
		sqlparam.Analyzer,
		g42.Analyzer,
	}
}

// ResetConfig restores package-level analyzer settings after a run.
func ResetConfig() {
	ctxroot.ModuleDir = ""
	ctxroot.AllowPaths = ctxroot.DefaultAllowPaths
	config.Reset()
	g42.ResetBuildContext()
}
