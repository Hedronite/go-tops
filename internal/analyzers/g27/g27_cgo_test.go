//go:build cgo

package g27_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Hedronite/go-tops/internal/analyzers/config"
	"github.com/Hedronite/go-tops/internal/analyzers/g27"
)

func TestFixturesRaceOffCgo(t *testing.T) {
	t.Cleanup(config.Reset)
	config.Set(config.Config{Race: false})
	analysistest.Run(t, fixtureRoot(t), g27.Analyzer, "tc")
}
