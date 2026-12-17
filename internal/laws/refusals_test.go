package laws

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Hedronite/go-tops/internal/lawpass"
)

func TestRefusalCountsMergesLintAndAnalyzers(t *testing.T) {
	ev := Evidence{
		LintPassOK:  true,
		AnalyzersOK: true,
		Lint: lawpass.LintResult{
			Issues: []lawpass.LintIssue{{FromLinter: "errcheck", Pos: lawpass.Pos{Filename: "a.go"}}},
		},
		AnalyzersByFile: map[string]map[string]int{
			"G-12": {"a.go": 2},
		},
	}
	rel := func(string) string { return "a.go" }
	got := RefusalCounts(ev, rel)
	if got["G-12"]["a.go"] != 3 {
		t.Fatalf("got %#v", got)
	}
}

func TestRefusalCountsEmptyInputs(t *testing.T) {
	if RefusalCounts(Evidence{Lint: lawpass.LintResult{}}, func(string) string { return "" }) != nil {
		t.Fatal("want nil")
	}
}

func TestRefusalCountsForClassFiltersToApplicableLaws(t *testing.T) {
	ev := Evidence{
		LintPassOK:  true,
		AnalyzersOK: true,
		Lint: lawpass.LintResult{
			Issues: []lawpass.LintIssue{
				{FromLinter: "revive", Pos: lawpass.Pos{Filename: "shared.go"}},   // G-21, library-core only
				{FromLinter: "errcheck", Pos: lawpass.Pos{Filename: "shared.go"}}, // G-12, every class
			},
		},
		AnalyzersByFile: map[string]map[string]int{
			"G-12": {"a.go": 1},
			"G-20": {"a.go": 2}, // binary-service only
			"G-23": {"a.go": 3}, // library-core only
			"G-24": {"a.go": 4}, // library-core only
		},
	}
	rel := func(string) string { return "shared.go" }
	cases := []struct {
		class string
		want  FileCounts
	}{
		{"binary-service", FileCounts{"G-12": {"a.go": 1, "shared.go": 1}, "G-20": {"a.go": 2}}},
		{"binary-cli", FileCounts{"G-12": {"a.go": 1, "shared.go": 1}}},
		{"library-core", FileCounts{"G-12": {"a.go": 1, "shared.go": 1}, "G-21": {"shared.go": 1}, "G-23": {"a.go": 3}, "G-24": {"a.go": 4}}},
	}
	for _, c := range cases {
		got := RefusalCountsForClass(ev, c.class, rel)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %#v, want %#v", c.class, got, c.want)
		}
		var ids []string
		for id := range got {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		var wantIDs []string
		for id := range c.want {
			wantIDs = append(wantIDs, id)
		}
		slices.Sort(wantIDs)
		if !slices.Equal(ids, wantIDs) {
			t.Errorf("%s: law ids %v, want %v", c.class, ids, wantIDs)
		}
	}
}

func TestRefusalCountsForClassEmptyOrNonApplicableIsNil(t *testing.T) {
	rel := func(string) string { return "x.go" }
	if got := RefusalCountsForClass(Evidence{}, "binary-service", rel); got != nil {
		t.Fatalf("empty evidence: got %#v, want nil", got)
	}
	ev := Evidence{
		LintPassOK: true,
		Lint: lawpass.LintResult{Issues: []lawpass.LintIssue{
			{FromLinter: "revive", Pos: lawpass.Pos{Filename: "x.go"}},
		}},
	}
	if got := RefusalCountsForClass(ev, "binary-service", rel); got != nil {
		t.Fatalf("non-applicable G-21 for binary-service: got %#v, want nil", got)
	}
	if got := RefusalCountsForClass(ev, "library-core", rel); got["G-21"]["x.go"] != 1 {
		t.Fatalf("applicable G-21 for library-core: got %#v", got)
	}
}

func TestLawFindingsForClassFiltersToApplicableMappedLaws(t *testing.T) {
	revive := lawpass.LintIssue{FromLinter: "revive", Text: "exported function Exported should have comment or be unexported", Pos: lawpass.Pos{Filename: "lib.go", Line: 8, Column: 1}}
	errcheck := lawpass.LintIssue{FromLinter: "errcheck", Text: "Error return value is not checked", Pos: lawpass.Pos{Filename: "app.go", Line: 6, Column: 2}}
	unmapped := lawpass.LintIssue{FromLinter: "gosec", Text: "G101: hardcoded credentials", Pos: lawpass.Pos{Filename: "app.go", Line: 10, Column: 3}}
	issues := []lawpass.LintIssue{revive, errcheck, unmapped}
	cases := []struct {
		class string
		want  []lawpass.LintIssue
	}{
		{"binary-service", []lawpass.LintIssue{errcheck}},
		{"binary-cli", []lawpass.LintIssue{errcheck}},
		{"library-core", []lawpass.LintIssue{revive, errcheck}},
	}
	for _, c := range cases {
		got := LawFindingsForClass(issues, c.class)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %#v, want %#v", c.class, got, c.want)
		}
	}
	if got := LawFindingsForClass(nil, "binary-service"); got != nil {
		t.Fatalf("nil issues: got %#v, want nil", got)
	}
	ev := Evidence{LintPassOK: true, Lint: lawpass.LintResult{Issues: []lawpass.LintIssue{revive}}}
	if got := LawFindingsForClass(ev.Lint.Issues, "binary-service"); got != nil {
		t.Fatalf("only non-applicable finding: got %#v, want nil", got)
	}
}

func TestMergeCountsAnalyzerOnly(t *testing.T) {
	got := mergeCounts(nil, map[string]map[string]int{"G-11": {"b.go": 2}})
	if got["G-11"]["b.go"] != 2 {
		t.Fatalf("got %#v", got)
	}
}

func TestMergeCountsReturnsNilWhenBothEmpty(t *testing.T) {
	if mergeCounts(map[string]map[string]int{}, map[string]map[string]int{}) != nil {
		t.Fatal("want nil")
	}
}
