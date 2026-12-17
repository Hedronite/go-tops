// Package laws holds the law catalog of GO_TOPS.md §8.2 and the stub the laws
// layer runs until the analyzers land (M5).
//
// The catalog loads from embedded laws/G-NN.yaml (§8.3). laws_test.go parses
// GO_TOPS.md and fails on any difference, so the two cannot drift.
package laws

import (
	"slices"
	"sort"
)

// Severity is the R or A column of §8.2.
type Severity string

// The two severities of §3.3: an instance of an R law is refused; an instance
// of an A law is acknowledged or refused.
const (
	SeverityR Severity = "R"
	SeverityA Severity = "A"
)

// Reader says how a law is judged (§8.1). The values are the report's
// lawResult.reader enum.
type Reader string

// The four readers.
const (
	ReaderAnalyzer Reader = "analyzer"
	ReaderTool     Reader = "tool"
	ReaderAttested Reader = "attested"
	ReaderTBD      Reader = "tbd"
)

// Verdict is what one law found (§3.3). The values are the core schema's
// verdict enum.
type Verdict string

// The verdicts of §3.3. Held is ratchet-only: instances at or under the ledger.
const (
	Allow        Verdict = "allow"
	Ack          Verdict = "ack"
	Held         Verdict = "held"
	Refuse       Verdict = "refuse"
	NotEvaluated Verdict = "not-evaluated"
)

// Reason is why a law is not-evaluated (§3.3). The values are the core
// schema's reasonCode enum.
type Reason string

// The three reason codes.
const (
	NoReader     Reason = "no_reader"
	ConfigOff    Reason = "config_off"
	InputMissing Reason = "input_missing"
)

// Law is one row of §8.2.
type Law struct {
	ID       string
	Title    string
	Severity Severity
	Reader   Reader
	// Tier is where the law is judged (§3.2): 0 for an analyzer, 1 for a
	// tool, 3 where §8.2 says "tier 3". An attested or tbd law has no reader
	// to run, so it sits at 0 and is always in range.
	Tier    int
	V01     bool // the ✓ column: a live reader is targeted for the first mechanical release
	Retired bool // the Law cell begins "Retired"
	Status  string
	// Classes are the classes the law applies to (§8.3): the classes list in
	// the law file when status is active. Retired laws apply to none.
	Classes []string
	// Since is the protocol version that introduced the law; empty for legacy
	// rows.
	Since string
}

// Active reports whether the law's status is active (§8.3).
func (l Law) Active() bool { return l.Status == "active" }

// Catalog returns every row of §8.2, retired ones included, in table order.
func Catalog() []Law {
	ensureCatalog()
	if catalogErr != nil {
		panic(catalogErr) //tops:ack G-13 embedded catalog parse failure is a broken build caught by tests
	}
	out := make([]Law, len(catalog))
	copy(out, catalog)
	return out
}

// Lookup finds a law by ID.
func Lookup(id string) (Law, bool) {
	ensureCatalog()
	if catalogErr != nil {
		panic(catalogErr) //tops:ack G-13 embedded catalog parse failure is a broken build caught by tests
	}
	for _, l := range catalog {
		if l.ID == id {
			return l, true
		}
	}
	return Law{}, false
}

// liveReaders holds the laws that have a reader in this release. The stub
// judges none, so none is listed; M5 adds each law as its reader lands.
// G7 activation hook: G-36 (pinned gitleaks, internal/lawpass/gitleaks.go) and
// G-44 (internal/analyzers/g44.Analyzer) are implemented and tested in G6 but
// stay out of liveReaders until protocol 1.1.0 freezes them with their profiles,
// toolLawIDs/analyzerLaws entries and docs counts.
var liveReaders = map[string]bool{
	"G-02": true, "G-07": true, "G-08": true, "G-11": true, "G-12": true,
	"G-16": true, "G-17": true, "G-18": true, "G-19": true, "G-25": true,
	"G-26": true, "G-33": true, "G-34": true, "G-37": true, "G-38": true, "G-40": true,
	"G-42": true,
}

// Live reports whether id has a reader implemented in this release.
func Live(id string) bool { return liveReaders[id] }

// Counts are the release-level figures of §12.3: the same for every class.
type Counts struct {
	Catalog      int // every row, retired ones included
	Active       int // rows that are not retired
	V01          int // active rows marked ✓: the target of "17 of 43 laws judged"
	Judged       int // active laws with a live reader in this release
	NotEvaluated int // active laws without one
}

// Release returns the release-level counts.
func Release() Counts {
	var c Counts
	for _, l := range Catalog() {
		c.Catalog++
		if !l.Active() {
			continue
		}
		c.Active++
		if l.V01 {
			c.V01++
		}
		if liveReaders[l.ID] {
			c.Judged++
		} else {
			c.NotEvaluated++
		}
	}
	return c
}

// Applicable returns the active laws that apply to the class (§8.3), sorted
// by ID. It reads the classes list in each law file.
func Applicable(class string) []Law {
	var out []Law
	for _, l := range Catalog() {
		if l.Active() && slices.Contains(l.Classes, class) {
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
