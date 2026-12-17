package laws

import (
	"maps"

	"github.com/Hedronite/go-tops/internal/lawpass"
)

// FileCounts is a per-file count map keyed by law id.
type FileCounts map[string]map[string]int

// RefusalCounts is per-law per-file instances the gate would refuse before acks.
func RefusalCounts(ev Evidence, rel func(string) string) FileCounts {
	return mergeCounts(lawpass.CountsByLawFile(ev.Lint.Issues, rel), ev.AnalyzersByFile)
}

// RefusalCountsForClass is RefusalCounts filtered to the laws that apply to
// class (§8.3). Non-applicable laws never become ledger rows or ratchet counts.
func RefusalCountsForClass(ev Evidence, class string, rel func(string) string) FileCounts {
	return filterCounts(RefusalCounts(ev, rel), class)
}

func filterCounts(c FileCounts, class string) FileCounts {
	if len(c) == 0 {
		return nil
	}
	applicable := applicableLaws(class)
	out := FileCounts{}
	for law, files := range c {
		if !applicable[law] || len(files) == 0 {
			continue
		}
		out[law] = maps.Clone(files)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func applicableLaws(class string) map[string]bool {
	set := map[string]bool{}
	for _, l := range Applicable(class) {
		set[l.ID] = true
	}
	return set
}

// LawFindingsForClass returns the law-pass lint issues that map to a law
// applicable to class, the ones that can contribute to a class law row.
func LawFindingsForClass(issues []lawpass.LintIssue, class string) []lawpass.LintIssue {
	if len(issues) == 0 {
		return nil
	}
	applicable := applicableLaws(class)
	var out []lawpass.LintIssue
	for _, is := range issues {
		if applicable[lawpass.LawForIssue(is)] {
			out = append(out, is)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func mergeCounts(a, b map[string]map[string]int) FileCounts {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	out := FileCounts{}
	for law, files := range a {
		for file, n := range files {
			if out[law] == nil {
				out[law] = map[string]int{}
			}
			out[law][file] += n
		}
	}
	for law, files := range b {
		for file, n := range files {
			if out[law] == nil {
				out[law] = map[string]int{}
			}
			out[law][file] += n
		}
	}
	return out
}
