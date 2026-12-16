package main

import (
	"reflect"
	"testing"

	"github.com/Hedronite/go-tops/internal/config"
	"github.com/Hedronite/go-tops/internal/gate"
)

func TestAllocsHasItsOwnSwitch(t *testing.T) {
	on, off := true, false
	one := []config.AllocBudget{{Benchmark: "./p:BenchmarkA"}}
	for name, c := range map[string]struct {
		enabled *bool
		reason  string
		budgets []config.AllocBudget
		want    gate.LayerConfig
	}{
		"nothing declared":    {want: gate.LayerConfig{Reason: "no allocation budgets declared"}},
		"an empty list":       {budgets: []config.AllocBudget{}, want: gate.LayerConfig{Reason: "no allocation budgets declared"}},
		"budgets declared":    {budgets: one, want: gate.LayerConfig{Enabled: true}},
		"on with no budgets":  {enabled: &on, want: gate.LayerConfig{Enabled: true}},
		"off with a reason":   {enabled: &off, reason: "no budgets yet", budgets: one, want: gate.LayerConfig{Reason: "no budgets yet"}},
		"off, nothing listed": {enabled: &off, reason: "later", want: gate.LayerConfig{Reason: "later"}},
	} {
		if got := allocsSwitch(c.enabled, c.reason, c.budgets); got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}

// The runner reads every layers key of the four class layers.
func TestTheClassLayerSettingsReachTheRunner(t *testing.T) {
	count, allocs, limit := 20, 12, 5.0
	var in config.Config
	in.Layers.Fuzz.Targets = []string{"./p:Fuzz*"}
	in.Layers.Fuzz.Calls = []string{"./p:Parse*"}
	in.Layers.Fuzz.Timed.Duration = "5m"
	in.Layers.Stress.Count, in.Layers.Stress.Timeout = &count, "90m"
	in.Layers.Allocs.Budgets = []config.AllocBudget{{Benchmark: "./p:BenchmarkA", AllocsPerOp: &allocs}, {Benchmark: "./p:BenchmarkB"}}
	in.Layers.Bench.Host, in.Layers.Bench.Baseline, in.Layers.Bench.RegressionPct = "bench-1", "base.txt", &limit
	for _, flag := range []**bool{&in.Layers.Fuzz.Enabled, &in.Layers.Stress.Enabled, &in.Layers.Bench.Enabled} {
		on := true
		*flag = &on
	}
	eff, err := config.Effective(&config.Config{Class: "binary-cli", Layers: in.Layers})
	if err != nil {
		t.Fatal(err)
	}
	got, err := toGateConfig(eff)
	if err != nil {
		t.Fatal(err)
	}
	if want := (gate.FuzzConfig{Targets: []string{"./p:Fuzz*"}, Calls: []string{"./p:Parse*"}, Duration: "5m"}); !reflect.DeepEqual(got.Fuzz, want) {
		t.Errorf("fuzz %+v", got.Fuzz)
	}
	if !got.TestsRace {
		t.Error("gates.tests.race did not reach the runner config")
	}
	if want := (gate.StressConfig{Count: 20, Timeout: "90m"}); got.Stress != want {
		t.Errorf("stress %+v", got.Stress)
	}
	if want := []gate.AllocBudget{{Benchmark: "./p:BenchmarkA", AllocsPerOp: 12}, {Benchmark: "./p:BenchmarkB"}}; !reflect.DeepEqual(got.Allocs, want) {
		t.Errorf("allocs %+v", got.Allocs)
	}
	if got.Bench.Host != "bench-1" || got.Bench.Baseline != "base.txt" || got.Bench.RegressionPct == nil || *got.Bench.RegressionPct != 5 {
		t.Errorf("bench %+v", got.Bench)
	}
	if !got.Layers["allocs"].Enabled {
		t.Errorf("allocs switch %+v", got.Layers["allocs"])
	}
}

func TestTheRealClassLayersReplaceTheStubs(t *testing.T) {
	seen := map[string]bool{}
	for _, l := range gate.Layers() {
		if c, ok := l.(gate.Commanded); !ok || c.HasCommand() {
			seen[l.ID()] = true
		}
	}
	for _, id := range []string{"hygiene", "tests", "coverage", "crap", "mutation", "allocs", "fuzz", "stress", "bench"} {
		if !seen[id] {
			t.Errorf("%s is still a stub", id)
		}
	}
}

func TestAnAbsentNumberReadsAsZero(t *testing.T) {
	if intOr0(nil) != 0 {
		t.Error("an absent number is not 0")
	}
}
