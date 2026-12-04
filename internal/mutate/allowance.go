package mutate

import (
	"context"
	"fmt"
	"slices"

	"github.com/Hedronite/go-tops/internal/gobuild"
)

// Allowance is what the survivors kind of the baseline allows a tier 2 run
// (§6.4, §6.7).
type Allowance struct {
	// Recorded is true when the baseline records the kind and this run is on its
	// build. Without it the kind holds at its hard form: no survivor is allowed.
	Recorded bool
	Files    map[string]int // unexplained survivors allowed per file
	TimedOut []string       // survivors_timed_out, for the provisional record
	// OtherBuild names the ledger's build when this run is not on it.
	OtherBuild string
}

// AllowanceLoader reads the allowance of the module in dir for a run of build.
type AllowanceLoader func(ctx context.Context, dir string, build gobuild.Build) (Allowance, error)

// DefaultAllowance is set by the command wiring, which knows where the baseline
// is. With none, a tier 2 run allows no survivor.
var DefaultAllowance AllowanceLoader

// UnexplainedByFile counts, per file, the survivors that count against the
// survivors kind: neither explained nor exempt.
func (e Evaluation) UnexplainedByFile() map[string]int {
	out := map[string]int{}
	for _, s := range e.counted() {
		out[s.Key.File]++
	}
	return out
}

// counted are the unexplained, not exempt survivors.
func (e Evaluation) counted() []Survivor {
	var out []Survivor
	for _, s := range e.Survivors {
		if s.Explained == nil && !slices.Contains(e.Exempt, s.Key.String()) {
			out = append(out, s)
		}
	}
	return out
}

// Over lists the files with more unexplained survivors than their entry, an
// absent entry meaning 0.
func (a Allowance) Over(ev Evaluation) []string {
	counts := ev.UnexplainedByFile()
	var out []string
	for _, file := range sortedFiles(counts) {
		limit := 0
		if a.Recorded {
			limit = a.Files[file]
		}
		if counts[file] > limit {
			out = append(out, fmt.Sprintf("%s: %d unexplained survivor(s), over its survivors entry of %d", file, counts[file], limit))
		}
	}
	return out
}

// Differs is the check of a provisional record (§6.7): every entry equals what
// this run measures, and a file with a survivor and no entry differs. The one
// allowance is a survivor whose key timed out in the recording run, which may
// be counted or not.
func (a Allowance) Differs(ev Evaluation) []string {
	if !a.Recorded {
		return []string{"there is no survivors record on this build to check"}
	}
	counts := ev.UnexplainedByFile()
	loose := map[string]int{}
	for _, s := range ev.counted() {
		if slices.Contains(a.TimedOut, s.Key.String()) {
			loose[s.Key.File]++
		}
	}
	files := map[string]bool{}
	for file := range counts {
		files[file] = true
	}
	for file := range a.Files {
		files[file] = true
	}
	var out []string
	for _, file := range sortedFiles(files) {
		entry, n := a.Files[file], counts[file]
		if entry > n || entry < n-loose[file] {
			out = append(out, fmt.Sprintf("%s: the survivors entry is %d and this run has %d", file, entry, n))
		}
	}
	return out
}
