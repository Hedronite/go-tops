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

// G7 activation hook: G-13 (internal/analyzers/g13.Analyzer), G-15
// (internal/analyzers/g15.Analyzer), G-20 (internal/analyzers/g20.Analyzer),
// G-39 (internal/analyzers/g39.Analyzer), G-23 (internal/analyzers/g23.Analyzer),
// G-24 (internal/analyzers/g24.Analyzer), G-27 (internal/analyzers/g27.Analyzer),
// G-32 (internal/analyzers/g32.Analyzer), G-43
// (internal/analyzers/g43.Analyzer) and G-44 (internal/analyzers/g44.Analyzer)
// are implemented and tested but stay out of this release's driver set until
// protocol 1.1.0 activates them with: add "g13": "G-13", "g15": "G-15",
// "g20": "G-20", "g39": "G-39", "g23": "G-23", "g24": "G-24", "g27": "G-27",
// "g32": "G-32", "g43": "G-43" and "g44": "G-44" to LawID; append g13.Analyzer,
// g15.Analyzer, g20.Analyzer, g39.Analyzer, g23.Analyzer, g24.Analyzer,
// g27.Analyzer, g32.Analyzer, g43.Analyzer and g44.Analyzer to All(); add
// "G-13": true, "G-15": true, "G-20": true, "G-39": true, "G-23": true,
// "G-24": true, "G-27": true, "G-32": true, "G-43": true and "G-44": true to
// liveReaders and analyzerLaws; also add G-21 (revive exported) to
// internal/lawpass/toolLawIDs and ToolLawIDs and G-36 (pinned gitleaks) to
// internal/lawpass/toolLawIDs and liveReaders (not ToolLawIDs: G-36 has no
// static marker fixture); then update profiles, docs counts, and the example
// report in the same protocol-change PR.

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
