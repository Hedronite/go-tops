package gate

import (
	"slices"
	"testing"
)

func TestAnalyzerConfigCarriesRaceAndFuzzCalls(t *testing.T) {
	cfg := cfg()
	cfg.TestsRace = true
	cfg.Fuzz.Calls = []string{"./internal/spec:Parse*"}
	got := analyzerConfig(cfg)
	if !got.Race || !slices.Equal(got.FuzzCalls, []string{"./internal/spec:Parse*"}) {
		t.Fatalf("analyzerConfig = %+v, want Race true FuzzCalls [./internal/spec:Parse*]", got)
	}
	cfg.TestsRace = false
	cfg.Fuzz.Calls = nil
	got = analyzerConfig(cfg)
	if got.Race || len(got.FuzzCalls) != 0 {
		t.Fatalf("analyzerConfig zero = %+v, want Race false and no FuzzCalls", got)
	}
}
