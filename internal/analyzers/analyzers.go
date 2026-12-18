// Package analyzers registers the custom go/analysis passes for Go-TOPS laws.
package analyzers

import (
	"golang.org/x/tools/go/analysis"

	"github.com/Hedronite/go-tops/internal/analyzers/config"
	"github.com/Hedronite/go-tops/internal/analyzers/ctxroot"
	"github.com/Hedronite/go-tops/internal/analyzers/errmatch"
	"github.com/Hedronite/go-tops/internal/analyzers/g05"
	"github.com/Hedronite/go-tops/internal/analyzers/g06"
	"github.com/Hedronite/go-tops/internal/analyzers/g13"
	"github.com/Hedronite/go-tops/internal/analyzers/g15"
	"github.com/Hedronite/go-tops/internal/analyzers/g20"
	"github.com/Hedronite/go-tops/internal/analyzers/g23"
	"github.com/Hedronite/go-tops/internal/analyzers/g24"
	"github.com/Hedronite/go-tops/internal/analyzers/g27"
	"github.com/Hedronite/go-tops/internal/analyzers/g31"
	"github.com/Hedronite/go-tops/internal/analyzers/g32"
	"github.com/Hedronite/go-tops/internal/analyzers/g39"
	"github.com/Hedronite/go-tops/internal/analyzers/g42"
	"github.com/Hedronite/go-tops/internal/analyzers/g43"
	"github.com/Hedronite/go-tops/internal/analyzers/g44"
	"github.com/Hedronite/go-tops/internal/analyzers/g45"
	"github.com/Hedronite/go-tops/internal/analyzers/g46"
	"github.com/Hedronite/go-tops/internal/analyzers/httptimeout"
	"github.com/Hedronite/go-tops/internal/analyzers/sqlparam"
	"github.com/Hedronite/go-tops/internal/analyzers/synctest"
	"github.com/Hedronite/go-tops/internal/analyzers/unsafeuse"
)

// LawID maps an analyzer name to a law id.
var LawID = map[string]string{
	"g05":         "G-05",
	"g06":         "G-06",
	"synctest":    "G-08",
	"errmatch":    "G-11",
	"g13":         "G-13",
	"g15":         "G-15",
	"ctxroot":     "G-17",
	"httptimeout": "G-19",
	"g20":         "G-20",
	"g23":         "G-23",
	"g24":         "G-24",
	"unsafeuse":   "G-25",
	"g27":         "G-27",
	"g31":         "G-31",
	"g32":         "G-32",
	"sqlparam":    "G-38",
	"g39":         "G-39",
	"g42":         "G-42",
	"g43":         "G-43",
	"g44":         "G-44",
	"g45":         "G-45",
	"g46":         "G-46",
}

// All is every custom analyzer, in stable order.
func All() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		g05.Analyzer,
		g06.Analyzer,
		synctest.Analyzer,
		errmatch.Analyzer,
		g13.Analyzer,
		g15.Analyzer,
		ctxroot.Analyzer,
		httptimeout.Analyzer,
		g20.Analyzer,
		g23.Analyzer,
		g24.Analyzer,
		unsafeuse.Analyzer,
		g27.Analyzer,
		g31.Analyzer,
		g32.Analyzer,
		sqlparam.Analyzer,
		g39.Analyzer,
		g42.Analyzer,
		g43.Analyzer,
		g44.Analyzer,
		g45.Analyzer,
		g46.Analyzer,
	}
}

// ResetConfig restores package-level analyzer settings after a run.
func ResetConfig() {
	ctxroot.ModuleDir = ""
	ctxroot.AllowPaths = ctxroot.DefaultAllowPaths
	config.Reset()
	g42.ResetBuildContext()
}
