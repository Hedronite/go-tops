package gate

import "github.com/Hedronite/go-tops/internal/report"

// LayerConfig is one layer's switch in go-tops.yaml (§9): enabled: false needs
// a reason, and for crap and mutation an expires.
type LayerConfig struct {
	Enabled bool
	Reason  string
	Expires string
}

// Config is the resolved view of go-tops.yaml the runner needs: the class
// profile merged with the repo's file. Loading, validating and merging it is
// the job of `check`; the runner takes the result.
type Config struct {
	Module  string
	Class   string
	Enforce string // hard | ratchet | advisory (§6.7)
	// AdvisoryExpires is the advisory key's expires date, set under advisory.
	AdvisoryExpires string
	// Base is the merge base the diff-scoped layers read; default origin/main.
	Base string
	// ReportPath is where the report goes; default .go-tops/report.json.
	ReportPath string
	// BaselinePath is the module-relative path of the baseline, for the custody
	// of the survivors kind; empty judges none.
	BaselinePath string

	// Layers holds the switch of each layer by ID. A layer with no entry is enabled.
	Layers map[string]LayerConfig

	// TestsRace is gates.tests.race of the effective configuration.
	TestsRace bool
	// RequiredLaws is laws.required: the laws whose not-evaluated fails the gate.
	RequiredLaws []string
	// ReleaseRequiredLaws is laws.release_required: required only at tier 3.
	ReleaseRequiredLaws []string
	// AckLedger is laws.ack_ledger: .go-tops/acks.yaml by default.
	AckLedger  string
	Exemptions []report.Exemption

	Hygiene  HygieneConfig
	Coverage CoverageConfig
	Crap     CrapConfig
	Mutation MutationConfig

	Fuzz         FuzzConfig
	Reproducible ReproducibleConfig
	APICompat    APICompatConfig
	SBOMSig      SBOMSigConfig
	Stress       StressConfig
	// Allocs are layers.allocs.budgets.
	Allocs []AllocBudget
	Bench  BenchConfig
}

// FuzzConfig is layers.fuzz (§7).
type FuzzConfig struct {
	Targets  []string // "<go list package pattern>:<function-name glob>"
	Calls    []string // G-43 input: functions that need a Fuzz caller and seed
	Duration string   // the -fuzztime of each target
}

// ReproducibleConfig is layers.reproducible (§7).
type ReproducibleConfig struct {
	Packages []string // main packages built twice
}

// APICompatConfig is layers.api-compat (§7); it has no keys of its own.
type APICompatConfig struct{}

// SBOMSigConfig is layers.sbom-sig (§7).
type SBOMSigConfig struct {
	SBOMFormat string // cyclonedx-json | spdx-json
	Signature  string // required | optional
}

// StressConfig is layers.stress (§7).
type StressConfig struct {
	Count   int
	Timeout string // the -timeout of the run
}

// AllocBudget is a ceiling on one benchmark's allocs/op (§7).
type AllocBudget struct {
	Benchmark   string // "<package>:<name>", a sub-benchmark included
	AllocsPerOp int
}

// BenchConfig is layers.bench (§7).
type BenchConfig struct {
	Host          string // the label GOTOPS_BENCH_HOST must equal
	Baseline      string // the benchmark output the run is compared with
	RegressionPct *float64
}

// HygieneConfig is gates.hygiene.
type HygieneConfig struct {
	LintConfig string   // golangci_lint.config
	VulnDB     string   // govulncheck.db, the -db URL or path
	FailOn     string   // govulncheck.fail_on: reachable
	Depguard   bool     // deps.depguard
	Licenses   []string // deps.licenses.allow
}

// CoverageConfig is gates.coverage.
type CoverageConfig struct {
	StatementsFloor     float64
	ExcludeGenerated    bool
	IntegrationEnabled  bool
	IntegrationPackages []string
}

// MutationConfig is gates.mutation (§6.4).
type MutationConfig struct {
	Engine         string
	UnexplainedMax int
	MaxRSSMB       int
	Ledger         string
}

// CrapConfig is gates.crap.
type CrapConfig struct {
	Cap              float64
	ErrGuardDiscount bool
	WrapFunctions    []string
}

// layer returns the switch for a layer, enabled when the config says nothing.
func (c Config) layer(id string) LayerConfig {
	if lc, ok := c.Layers[id]; ok {
		return lc
	}
	return LayerConfig{Enabled: true}
}

// BaseRef is the diff base of a run: the --base option, else the configured base,
// else origin/main. The gate and `baseline --status` read the same one.
func (c Config) BaseRef(opt string) string { return c.base(opt) }

func (c Config) base(opt string) string {
	switch {
	case opt != "":
		return opt
	case c.Base != "":
		return c.Base
	}
	return "origin/main"
}

func (c Config) reportPath() string {
	if c.ReportPath != "" {
		return c.ReportPath
	}
	return report.DefaultPath
}
