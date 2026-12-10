package baseline

import (
	"slices"
	"strings"
)

// legacyJudged are the laws 0.4.x judged. A baseline without `judged` was
// written before the judged list landed; early protocol 0.5.0 builds wrote such
// files too. It holds the ones of these that apply to the class (§6.7).
var legacyJudged = []string{
	"G-02", "G-07", "G-08", "G-11", "G-12", "G-16", "G-17", "G-18",
	"G-19", "G-25", "G-26", "G-33", "G-34", "G-37", "G-38", "G-40",
}

// Held is the laws the ledger holds rows for: its `judged`, or for a file
// without one the laws of legacyJudged among applicable.
func Held(f File, applicable []string) []string {
	if f.Judged != nil {
		return f.Judged
	}
	return slices.DeleteFunc(slices.Clone(legacyJudged), func(id string) bool { return !slices.Contains(applicable, id) })
}

// NewLaws are the laws of judged that the ledger does not hold: the ones whose
// rows are due, in the order judged gives them.
func NewLaws(f File, applicable, judged []string) []string {
	held := Held(f, applicable)
	var out []string
	for _, id := range judged {
		if !slices.Contains(held, id) {
			out = append(out, id)
		}
	}
	return out
}

// withJudged is the sorted union of two lists of law IDs.
func withJudged(a, b []string) []string {
	return sortedUnique(append(slices.Clone(a), b...))
}

// AcceptNewLaws is `baseline --accept-regression --new-laws`: it records the
// rows of the laws the run judges and the ledger does not hold, each with a
// record, adds those IDs to `judged` and raises judged_laws. It changes
// nothing else, and writes even when the new laws have no instance (§6.7).
// applicable are the laws of the class; due are the ones the status reports,
// each of which the run must have judged.
func AcceptNewLaws(old File, m Measure, applicable, due []string, reason, owner string) (File, []string, error) {
	if err := CheckAcceptArgs(reason, owner); err != nil {
		return File{}, nil, err
	}
	for _, id := range due {
		if !slices.Contains(m.Judged, id) {
			return File{}, nil, refuse("the run did not judge %s, whose row is due, so nothing is written", id)
		}
	}
	added := NewLaws(old, applicable, m.Judged)
	if len(added) == 0 {
		return File{}, nil, refuse("nothing to accept: the ledger holds every law this run judges")
	}
	entries, before := flat(old), flat(old)
	recs := slices.Clone(old.Regressions)
	for k, mv := range flat(m.asFile()) {
		if !lawRow(k, added) || !raises(entries, k, mv) {
			continue
		}
		entries[k] = mv
		var rec Regression
		rec, recs = recordFor(recs, k, mv, before, strings.TrimSpace(reason), strings.TrimSpace(owner))
		recs = append(recs, rec)
	}
	entries[ekey{kindJudgedLaws, keyJudgedLaws}] = float64(max(old.JudgedLaws, m.JudgedLaws))
	out := unflat(entries, sortedRecords(recs))
	out.Build = old.Build
	carry(&out, old)
	out.Judged = withJudged(Held(old, applicable), added)
	return out, added, nil
}

// lawRow says whether the entry k is a row of one of the laws: its refusals,
// or the acknowledgements that name it.
func lawRow(k ekey, laws []string) bool {
	if k.kind != kindLaws && k.kind != kindAck {
		return false
	}
	id, _, _ := strings.Cut(k.key, nameFileSeparator)
	return slices.Contains(laws, id)
}
