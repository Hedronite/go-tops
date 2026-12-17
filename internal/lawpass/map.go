// Package lawpass runs the isolated delegated law lint pass.
package lawpass

import (
	"regexp"
	"strings"
)

var gosecRule = regexp.MustCompile(`\b(G401|G404|G501|G505)\b`)

var simpleLinterLaw = map[string]string{
	"errcheck":      "G-12",
	"errorlint":     "G-11",
	"noctx":         "G-16",
	"contextcheck":  "G-16",
	"bodyclose":     "G-18",
	"sqlclosecheck": "G-18",
	"rowserrcheck":  "G-18",
	"revive":        "G-21",
	"gitleaks":      "G-36",
}

// lawForIssue maps one lint finding to a law id, or "" when unmapped.
func lawForIssue(is LintIssue) string {
	if id, ok := simpleLinterLaw[is.FromLinter]; ok {
		return id
	}
	if is.FromLinter == "gosec" {
		return gosecLaw(is.Text)
	}
	if is.FromLinter == "govet" {
		return govetLaw(is.Text)
	}
	return ""
}

func gosecLaw(text string) string {
	if gosecRule.MatchString(text) {
		return "G-37"
	}
	return ""
}

func govetLaw(text string) string {
	low := strings.ToLower(text)
	if strings.Contains(low, "waitgroup") {
		return "G-02"
	}
	if strings.Contains(low, "copylocks") {
		return "G-07"
	}
	return ""
}

// CountByLaw counts issues per law id.
func CountByLaw(issues []LintIssue) map[string]int {
	out := map[string]int{}
	for _, is := range issues {
		if id := lawForIssue(is); id != "" {
			out[id]++
		}
	}
	return out
}

// CountsByLawFile counts mapped issues per law id and module-relative file path.
func CountsByLawFile(issues []LintIssue, rel func(filename string) string) map[string]map[string]int {
	out := map[string]map[string]int{}
	for _, is := range issues {
		id := lawForIssue(is)
		if id == "" {
			continue
		}
		bumpLawFile(out, id, rel(is.Pos.Filename))
	}
	return out
}

func bumpLawFile(out map[string]map[string]int, law, file string) {
	if out[law] == nil {
		out[law] = map[string]int{}
	}
	out[law][file]++
}

// toolLawIDs are tier-1 laws judged from lint-laws.json.
// G7 activation hook: G-21 (revive exported) is implemented and tested in G4
// but stays out of toolLawIDs until protocol 1.1.0 activates it: add "G-21" to
// toolLawIDs and ToolLawIDs and "G-21": true to liveReaders, then update
// profiles, docs counts, and the example report in the same protocol-change PR.
//
// G-36 (pinned gitleaks v8.30.1) is implemented and tested in G6 but stays out
// of toolLawIDs until protocol 1.1.0 activates it: lawpass.Run already runs
// gitleaks and maps its findings to G-36, so G7 adds "G-36" to toolLawIDs and
// "G-36": true to liveReaders and the launch profiles. Do not add G-36 to
// ToolLawIDs: its committed fixture is clean and its negative leak is
// synthesized at runtime in tests, never appearing as a // want marker.
var toolLawIDs = []string{"G-02", "G-07", "G-11", "G-12", "G-16", "G-18", "G-37"}

// IsToolLaw reports whether id is judged from lint-laws.json.
func IsToolLaw(id string) bool {
	for _, x := range toolLawIDs {
		if x == id {
			return true
		}
	}
	return false
}
