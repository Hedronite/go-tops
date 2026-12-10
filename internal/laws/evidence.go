package laws

import (
	"github.com/Hedronite/go-tops/internal/lawpass"
	"github.com/Hedronite/go-tops/internal/report"
)

// Evidence is what the laws layer read from the gate run.
type Evidence struct {
	// LintPassOK is true when lint-laws.json was written and parsed.
	LintPassOK bool
	Lint       lawpass.LintResult
	// Hygiene is set when the hygiene layer ran in this gate run.
	Hygiene HygieneEvidence
	// AnalyzersOK is true when facts and in-process analyzers completed.
	AnalyzersOK bool
	// Analyzers holds per-law counts from facts and custom analyzers.
	Analyzers map[string]int
	// AnalyzersByFile holds analyzer diagnostics per law and file.
	AnalyzersByFile map[string]map[string]int
	// Refusals is the per-law per-file counts ledgered as laws.*.
	Refusals FileCounts
	// Acks is the per-law per-file acknowledgement ledger count.
	Acks FileCounts
	// Tier3 holds the release layers' answers for G-22 and G-35.
	Tier3 map[string]Tier3Evidence
}

// Tier3Evidence is one release layer's answer for its law (§7).
type Tier3Evidence struct {
	Ran       bool
	Pass      bool
	Instances int
}

// HygieneEvidence holds gate-1 outcomes for G-34 and G-40.
type HygieneEvidence struct {
	Ran              bool
	TidyPass         bool
	VerifyPass       bool
	VulnsPass        bool
	HygieneLayerFail bool
}

// HygieneFromLayers reads hygiene step outcomes for law judgment.
func HygieneFromLayers(layers []report.Layer) HygieneEvidence {
	for _, l := range layers {
		if l.ID != "hygiene" {
			continue
		}
		ev := HygieneEvidence{Ran: true, HygieneLayerFail: l.Outcome == "fail"}
		if d := l.Details; d != nil {
			ev.TidyPass = subOutcomePass(d, "tidy")
			ev.VerifyPass = subOutcomePass(d, "verify")
			ev.VulnsPass = subOutcomePass(d, "vulnerabilities")
		}
		return ev
	}
	return HygieneEvidence{}
}

func subOutcomePass(details map[string]any, key string) bool {
	raw, ok := details[key]
	if !ok {
		return false
	}
	if raw == nil {
		return false
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return false
	}
	if m == nil {
		return false
	}
	out, ok := m["outcome"].(string)
	return ok && out == "pass"
}
