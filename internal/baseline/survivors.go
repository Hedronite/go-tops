package baseline

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
)

// Survivors is what a tier 2 run on the ledger build measured: the unexplained
// survivors of each file, and the keys of the mutants that timed out (§6.4).
type Survivors struct {
	Files    map[string]int
	TimedOut []string
}

// The record a `--kind survivors` write leaves when it changes
// survivors_timed_out. Such a change has no other trace, and gate fails a hand
// edit of the list as it does a raise.
const (
	timedOutReason = "written by gotops baseline --kind survivors"
	timedOutOwner  = "gotops"
)

func sortedUnique(keys []string) []string {
	out := slices.Clone(keys)
	slices.Sort(out)
	return slices.Compact(out)
}

// listDigest names a list of timed-out keys.
func listDigest(keys []string) string {
	sum := sha256.Sum256([]byte(strings.Join(sortedUnique(keys), "\n")))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// carry carries what the flat form of a ledger does not hold: that the
// survivors kind is recorded, even when empty, the timed-out keys and the IDs of
// the judged laws.
func carry(dst *File, src File) {
	if src.Ledger.Survivors != nil && dst.Ledger.Survivors == nil {
		dst.Ledger.Survivors = map[string]int{}
	}
	dst.SurvivorsTimedOut = slices.Clone(src.SurvivorsTimedOut)
	dst.Judged = slices.Clone(src.Judged)
}

// InitSurvivors records the survivors kind (`baseline --init --kind
// survivors`). old is the baseline to add it to, or nil to write one that holds
// the kind alone, beside the build and judged_laws of m. Nothing else changes,
// and a baseline that records the kind already refuses.
func InitSurvivors(old *File, m Measure, run Survivors) (File, error) {
	out := File{Build: m.Build, JudgedLaws: m.JudgedLaws, Judged: slices.Clone(m.Judged)}
	if old != nil {
		if old.Ledger.Survivors != nil {
			return File{}, refuse("the baseline already records the survivors kind: a later write is `gotops baseline --kind survivors`")
		}
		out = copyFile(*old)
	}
	out.Ledger.Survivors = map[string]int{}
	for file, n := range run.Files {
		if n > 0 {
			out.Ledger.Survivors[file] = n
		}
	}
	out.SurvivorsTimedOut = nonEmptyList(sortedUnique(run.TimedOut))
	return out, nil
}

// LowerSurvivors is `baseline --kind survivors`: it lowers entries and removes
// paid ones, never adds or raises one, replaces survivors_timed_out with the
// run's keys, and changes no other kind.
func LowerSurvivors(old File, run Survivors) (File, error) {
	if old.Ledger.Survivors == nil {
		return File{}, refuse("the baseline records no survivors kind: record it with `gotops baseline --init --kind survivors`")
	}
	entries := flat(old)
	for k, was := range entries {
		if k.kind != kindSurvivors {
			continue
		}
		if now := float64(run.Files[k.key]); now > 0 {
			entries[k] = min(was, now)
		} else {
			delete(entries, k)
		}
	}
	return rewriteSurvivors(old, entries, old.Regressions, run.TimedOut), nil
}

// AcceptSurvivors is `baseline --kind survivors --accept-regression`: it also
// raises or adds the entries the run measures above the ledger, each with a
// record of the reason and the owner.
func AcceptSurvivors(old File, run Survivors, reason, owner string) (File, error) {
	if err := CheckAcceptArgs(reason, owner); err != nil {
		return File{}, err
	}
	lowered, err := LowerSurvivors(old, run)
	if err != nil {
		return File{}, err
	}
	entries, before := flat(lowered), flat(old)
	recs := slices.Clone(lowered.Regressions)
	accepted := false
	for file, n := range run.Files {
		k := ekey{kindSurvivors, file}
		if n < 1 || !raises(entries, k, float64(n)) {
			continue
		}
		entries[k] = float64(n)
		var rec Regression
		rec, recs = recordFor(recs, k, float64(n), before, reason, strings.TrimSpace(owner))
		recs = append(recs, rec)
		accepted = true
	}
	if !accepted {
		return File{}, ErrNothingToAccept
	}
	return rewriteSurvivors(lowered, entries, recs, run.TimedOut), nil
}

// rewriteSurvivors is old with the survivors entries and timed-out keys
// replaced, its records pruned, and the record of a changed list.
func rewriteSurvivors(old File, entries map[ekey]float64, recs []Regression, timedOut []string) File {
	for k := range entries {
		if k.kind == kindTimedOut {
			delete(entries, k)
		}
	}
	keys := nonEmptyList(sortedUnique(timedOut))
	if keys != nil {
		entries[ekey{kindTimedOut, listDigest(keys)}] = float64(len(keys))
	}
	kept := prune(recs, entries)
	changed := !slices.Equal(keys, nonEmptyList(sortedUnique(old.SurvivorsTimedOut)))
	if changed && keys != nil {
		kept = append(kept, Regression{Kind: kindTimedOut, Key: listDigest(keys), To: float64(len(keys)), Reason: timedOutReason, Owner: timedOutOwner})
	}
	out := unflat(entries, sortedRecords(kept))
	out.Build = old.Build
	carry(&out, old)
	out.SurvivorsTimedOut = keys
	if len(out.Regressions) == 0 {
		out.Regressions = nil
	}
	return out
}

// SurvivorsCustody is what the survivors kind forbids a run to accept against
// the baseline of the diff base, whatever its tier (§6.7). base and cur are nil
// where there is no file. With raises set, a raised or added entry, or a change
// of survivors_timed_out, with no record is a problem too: under ratchet the
// ratchet reports those itself.
func SurvivorsCustody(base, cur *File, withRaises bool) []string {
	switch {
	case base == nil || base.Ledger.Survivors == nil:
		return nil
	case cur == nil:
		return []string{"the baseline that records the survivors kind was deleted"}
	case cur.Ledger.Survivors == nil:
		return []string{"ledger.survivors was removed: once recorded the kind stays, empty or not"}
	case !withRaises:
		return nil
	}
	return unrecordedRaises(base, cur)
}

// unrecordedRaises are the changes of the survivors kind that need a record
// and have none.
func unrecordedRaises(base, cur *File) []string {
	var out []string
	for _, c := range Raised(*base, *cur) {
		if c.Kind != kindSurvivors && c.Kind != kindTimedOut {
			continue
		}
		if !slices.ContainsFunc(cur.Regressions, func(r Regression) bool { return matches(c, r) }) {
			out = append(out, unrecordedSurvivors(c))
		}
	}
	return out
}

// matches reports whether r records the change c: its kind, key and new value,
// which for this kind is a count.
func matches(c Change, r Regression) bool {
	return r.Kind == c.Kind && r.Key == c.Key && r.To == c.To
}

func unrecordedSurvivors(c Change) string {
	switch {
	case c.Kind == kindTimedOut:
		return "survivors_timed_out changed with no record: only a `gotops baseline --kind survivors` write changes it"
	case c.From == nil:
		return fmt.Sprintf("survivors entry %s added at %g with no regressions record (baseline --kind survivors --accept-regression)", c.Key, c.To)
	}
	return fmt.Sprintf("survivors entry %s raised from %g to %g with no regressions record (baseline --kind survivors --accept-regression)", c.Key, *c.From, c.To)
}
