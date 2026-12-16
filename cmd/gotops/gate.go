package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Hedronite/go-tops/internal/baseline"
	"github.com/Hedronite/go-tops/internal/cli"
	"github.com/Hedronite/go-tops/internal/config"
	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/laws"
	"github.com/Hedronite/go-tops/internal/report"
)

func init() {
	cli.Register(cli.Command{
		Name:    "gate",
		Summary: "run the gate: every enabled layer in range, laws last; writes .go-tops/report.json",
		Run:     runGate,
	})
}

func runGate(env cli.Env, args []string) int {
	ctx, stop := signalContext()
	defer stop()
	return gate.Main(ctx, args, gate.CommandDeps{
		LoadConfig:  loadGateConfig,
		CI:          os.Getenv("CI") == "true",
		ToolVersion: toolVersion(),
		ScanAcks:    scanAcks,
	}, env.Stdout, env.Stderr)
}

func scanAcks(dir, path string) (laws.FileCounts, error) {
	_, ack, err := baseline.ScanSuppressions(dir, path)
	return laws.FileCounts(ack), err
}

// loadGateConfig is `check` followed by the defaults of the class: the gate
// runs on the effective configuration, so no cap or floor is ever absent.
// Issues from check are a configuration failure (exit 2); a repository or file
// that cannot be read is an environment failure (exit 3).
func loadGateConfig(ctx context.Context, dir string) (gate.Config, error) {
	res, err := config.Check(ctx, dir, config.Options{})
	if err != nil {
		return gate.Config{}, &gate.EnvError{Err: err}
	}
	if len(res.Issues) > 0 {
		lines := make([]string, len(res.Issues))
		for i, is := range res.Issues {
			lines[i] = is.String()
		}
		return gate.Config{}, errors.New("\n" + strings.Join(lines, "\n"))
	}
	eff, err := config.Effective(res.Config)
	if err != nil {
		return gate.Config{}, &gate.EnvError{Err: err}
	}
	return toGateConfig(eff)
}

// toGateConfig turns an effective configuration into what the runner reads. It
// fails when a key the runner needs is absent, which Effective rules out.
func toGateConfig(e *config.Config) (gate.Config, error) {
	if err := requireEffective(e); err != nil {
		return gate.Config{}, err
	}
	c := gate.Config{
		Module:              e.Module,
		Class:               e.Class,
		Enforce:             e.Enforce,
		Base:                e.Gates.Mutation.Base,
		ReportPath:          e.Report.Path,
		BaselinePath:        cmp.Or(e.Baseline, defaultLedgerRel),
		TestsRace:           *e.Gates.Tests.Race,
		RequiredLaws:        e.Laws.Required,
		ReleaseRequiredLaws: e.Laws.ReleaseRequired,
		AckLedger:           e.Laws.AckLedger,
		Layers:              layerSwitches(e.Gates, e.Layers),
		Hygiene:             hygieneOf(e.Gates.Hygiene),
		Coverage:            coverageOf(e.Gates.Coverage),
		Crap:                crapOf(e.Gates.Crap),
		Mutation:            mutationOf(e.Gates.Mutation),
		Exemptions:          exemptionsOf(e.Exemptions),
		Fuzz:                gate.FuzzConfig{Targets: e.Layers.Fuzz.Targets, Calls: e.Layers.Fuzz.Calls, Duration: e.Layers.Fuzz.Timed.Duration},
		Reproducible:        gate.ReproducibleConfig{Packages: e.Layers.Reproducible.Packages},
		APICompat:           gate.APICompatConfig{},
		SBOMSig:             gate.SBOMSigConfig{SBOMFormat: e.Layers.SBOMSig.SBOMFormat, Signature: e.Layers.SBOMSig.Signature},
		Stress:              gate.StressConfig{Count: intOr0(e.Layers.Stress.Count), Timeout: e.Layers.Stress.Timeout},
		Allocs:              allocBudgets(e.Layers.Allocs.Budgets),
		Bench:               gate.BenchConfig{Host: e.Layers.Bench.Host, Baseline: e.Layers.Bench.Baseline, RegressionPct: e.Layers.Bench.RegressionPct},
	}
	if e.Advisory != nil {
		c.AdvisoryExpires = e.Advisory.Expires
	}
	return c, nil
}

// requireEffective checks that every key the gate reads has a value: the class
// defaults fill them all, so an absent one is a configuration that did not go
// through Effective.
func requireEffective(e *config.Config) error {
	g, l := e.Gates, e.Layers
	if g.Crap.Cap == nil || g.Coverage.StatementsFloor == nil || g.Crap.Enabled == nil || g.Mutation.Enabled == nil ||
		g.Tests.Race == nil || l.Fuzz.Enabled == nil || l.Stress.Enabled == nil || l.Bench.Enabled == nil {
		return fmt.Errorf("the configuration is not effective: a key the gate reads is absent")
	}
	return nil
}

// intOr0 is a number of go-tops.yaml, 0 when the key is absent.
func intOr0(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// allocBudgets are layers.allocs.budgets. check requires both keys of a budget,
// and an absent number reads as the strictest, 0.
func allocBudgets(in []config.AllocBudget) []gate.AllocBudget {
	var out []gate.AllocBudget
	for _, b := range in {
		out = append(out, gate.AllocBudget{Benchmark: b.Benchmark, AllocsPerOp: intOr0(b.AllocsPerOp)})
	}
	return out
}

// noBudgets is why the allocation layer is skipped in a repository that
// declares none (§7).
const noBudgets = "no allocation budgets declared"

// allocsSwitch is the switch of the allocation layer, which is its own and
// never layers.bench's (§7).
func allocsSwitch(enabled *bool, reason string, budgets []config.AllocBudget) gate.LayerConfig {
	switch {
	case enabled != nil && !*enabled:
		return gate.LayerConfig{Reason: reason}
	case enabled == nil && len(budgets) == 0:
		return gate.LayerConfig{Reason: noBudgets}
	}
	return gate.LayerConfig{Enabled: true}
}

// layerSwitches is the switch of each layer that has one in go-tops.yaml.
func layerSwitches(g config.Gates, l config.Layers) map[string]gate.LayerConfig {
	return map[string]gate.LayerConfig{
		"crap":         {Enabled: *g.Crap.Enabled, Reason: g.Crap.Reason, Expires: g.Crap.Expires},
		"mutation":     {Enabled: *g.Mutation.Enabled, Reason: g.Mutation.Reason, Expires: g.Mutation.Expires},
		"fuzz":         {Enabled: *l.Fuzz.Enabled, Reason: l.Fuzz.Reason},
		"stress":       {Enabled: *l.Stress.Enabled, Reason: l.Stress.Reason},
		"allocs":       allocsSwitch(l.Allocs.Enabled, l.Allocs.Reason, l.Allocs.Budgets),
		"bench":        {Enabled: *l.Bench.Enabled, Reason: l.Bench.Reason},
		"reproducible": {Enabled: *l.Reproducible.Enabled, Reason: l.Reproducible.Reason},
		"binary-vuln":  {Enabled: *l.BinaryVuln.Enabled, Reason: l.BinaryVuln.Reason},
		"api-compat":   {Enabled: *l.APICompat.Enabled, Reason: l.APICompat.Reason},
		"sbom-sig":     {Enabled: *l.SBOMSig.Enabled, Reason: l.SBOMSig.Reason},
	}
}

func hygieneOf(h config.Hygiene) gate.HygieneConfig {
	return gate.HygieneConfig{
		LintConfig: h.GolangciLint.Config,
		VulnDB:     h.Govulncheck.DB,
		FailOn:     h.Govulncheck.FailOn,
		Depguard:   h.Deps.Depguard != nil && *h.Deps.Depguard,
		Licenses:   h.Deps.Licenses.Allow,
	}
}

func coverageOf(c config.Coverage) gate.CoverageConfig {
	return gate.CoverageConfig{
		StatementsFloor:     *c.StatementsFloor,
		ExcludeGenerated:    c.ExcludeGenerated != nil && *c.ExcludeGenerated,
		IntegrationEnabled:  c.Integration.Enabled != nil && *c.Integration.Enabled,
		IntegrationPackages: c.Integration.Packages,
	}
}

func crapOf(c config.Crap) gate.CrapConfig {
	return gate.CrapConfig{
		Cap:              *c.Cap,
		ErrGuardDiscount: c.Complexity.ErrGuardDiscount != nil && *c.Complexity.ErrGuardDiscount,
		WrapFunctions:    c.Complexity.WrapFunctions,
	}
}

func exemptionsOf(in []config.Exemption) []report.Exemption {
	var out []report.Exemption
	for _, x := range in {
		out = append(out, report.Exemption{
			Path: x.Path, Symbol: x.Symbol, Layer: x.Layer, Shape: x.Shape, Reason: x.Reason, Owner: x.Owner, Expires: x.Expires,
		})
	}
	return out
}

func mutationOf(m config.Mutation) gate.MutationConfig {
	max := 0
	if m.UnexplainedSurvivorsMax != nil {
		max = *m.UnexplainedSurvivorsMax
	}
	return gate.MutationConfig{
		Engine:         m.Engine,
		UnexplainedMax: max,
		MaxRSSMB:       intOr0(m.MaxRSSMB),
		Ledger:         m.Ledger,
	}
}
