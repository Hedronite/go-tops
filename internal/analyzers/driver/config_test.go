package driver

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"

	aconfig "github.com/Hedronite/go-tops/internal/analyzers/config"
	"github.com/Hedronite/go-tops/internal/analyzers/ctxroot"
)

func configProbeModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/configprobe\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "probe.go"), []byte("package configprobe\n\nfunc F() int { return 1 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func readingAnalyzer(seen *aconfig.Config) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "configprobe",
		Run: func(*analysis.Pass) (any, error) {
			*seen = aconfig.Load()
			return nil, nil
		},
	}
}

// The driver hands the run's config to analyzers under the module root and
// clears it afterwards, so one run cannot leak settings into the next.
func TestRunAnalyzersPropagatesConfigAndResetsIt(t *testing.T) {
	dir := configProbeModule(t)
	aconfig.Set(aconfig.Config{ModuleDir: "/stale", Race: true, FuzzCalls: []string{"./stale:F*"}})
	ctxroot.ModuleDir = "/stale"
	var seen aconfig.Config
	res, err := runAnalyzers(dir, nil, Config{Race: true, FuzzCalls: []string{"./internal/spec:Parse*"}}, []*analysis.Analyzer{readingAnalyzer(&seen)})
	if err != nil {
		t.Fatalf("runAnalyzers: %v", err)
	}
	if res.ByLaw == nil {
		t.Fatal("ByLaw nil")
	}
	if seen.ModuleDir != dir || !seen.Race || !slices.Equal(seen.FuzzCalls, []string{"./internal/spec:Parse*"}) {
		t.Fatalf("analyzer saw %+v, want ModuleDir %q Race true FuzzCalls [./internal/spec:Parse*]", seen, dir)
	}
	assertResetAfterRun(t)
}

// Zero values overwrite stale analyzer config too: the driver always applies
// the config it was given.
func TestRunAnalyzersAppliesZeroConfig(t *testing.T) {
	dir := configProbeModule(t)
	aconfig.Set(aconfig.Config{ModuleDir: "/stale", Race: true, FuzzCalls: []string{"./stale:F*"}})
	var seen aconfig.Config
	if _, err := runAnalyzers(dir, nil, Config{}, []*analysis.Analyzer{readingAnalyzer(&seen)}); err != nil {
		t.Fatalf("runAnalyzers: %v", err)
	}
	if seen.ModuleDir != dir || seen.Race || len(seen.FuzzCalls) != 0 {
		t.Fatalf("analyzer saw %+v, want ModuleDir %q Race false no FuzzCalls", seen, dir)
	}
	assertResetAfterRun(t)
}

func assertResetAfterRun(t *testing.T) {
	t.Helper()
	if got := aconfig.Load(); got.ModuleDir != "" || got.Race || len(got.FuzzCalls) != 0 {
		t.Fatalf("config after run = %+v, want zero", got)
	}
	if ctxroot.ModuleDir != "" {
		t.Fatalf("ctxroot.ModuleDir after run = %q, want empty", ctxroot.ModuleDir)
	}
	if !slices.Equal(ctxroot.AllowPaths, ctxroot.DefaultAllowPaths) {
		t.Fatalf("ctxroot.AllowPaths after run = %v, want default", ctxroot.AllowPaths)
	}
}
