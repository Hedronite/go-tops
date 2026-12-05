package baseline_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/baseline"
	"github.com/Hedronite/go-tops/internal/report"
)

// §6.7: the baseline records `judged`, the IDs of the laws its writing run
// judged, and --new-laws records only the rows of the laws it does not hold.

var applicable = []string{"G-02", "G-12", "G-40", "G-42", "G-43"}

func TestTheJudgedListIsWrittenAndRead(t *testing.T) {
	head := "{\n  \"build\": {\n    \"cgo_enabled\": true,\n    \"goarch\": \"amd64\",\n    \"goos\": \"linux\",\n    \"tags\": [\"race\"]\n  },\n"
	tail := "  \"judged_laws\": 0,\n  \"ledger\": {}\n}\n"
	for name, c := range map[string]struct {
		judged []string
		block  string
	}{
		"before 0.5.0": {nil, ""},
		"none judged":  {[]string{}, "  \"judged\": [],\n"},
		"sorted once":  {[]string{"G-42", "G-02", "G-42"}, "  \"judged\": [\n    \"G-02\",\n    \"G-42\"\n  ],\n"},
	} {
		got := string(baseline.Marshal(baseline.File{Build: testBuild, Judged: c.judged}))
		if got != head+c.block+tail {
			t.Errorf("%s:\n%s", name, got)
			continue
		}
		back, err := baseline.Parse([]byte(got))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if (back.Judged == nil) != (c.judged == nil) || string(baseline.Marshal(back)) != got {
			t.Errorf("%s: read back %#v", name, back.Judged)
		}
	}
}

func TestHeldAndNewLaws(t *testing.T) {
	older := baseline.File{}
	if got := baseline.Held(older, applicable); !slices.Equal(got, []string{"G-02", "G-12", "G-40"}) {
		t.Errorf("a file without the list holds %v", got)
	}
	if got := baseline.NewLaws(older, applicable, []string{"G-02", "G-42"}); !slices.Equal(got, []string{"G-42"}) {
		t.Errorf("new %v", got)
	}
	listed := baseline.File{Judged: []string{"G-42"}}
	if got := baseline.NewLaws(listed, applicable, []string{"G-02", "G-42"}); !slices.Equal(got, []string{"G-02"}) {
		t.Errorf("new beside a list %v", got)
	}
	if got := baseline.NewLaws(baseline.File{Judged: []string{}}, applicable, []string{"G-02"}); !slices.Equal(got, []string{"G-02"}) {
		t.Errorf("an empty list holds nothing: %v", got)
	}
}

func measured(judged ...string) baseline.Measure {
	return baseline.Measure{
		Build: testBuild, JudgedLaws: len(judged), Judged: judged,
		Functions: map[string]float64{"m.F": 50, "m.New": 20},
		Laws:      baseline.Counts{"G-12": {"b.go": 9}, "G-42": {"a.go": 2}},
		Ack:       baseline.Counts{"G-42": {"c.go": 1}, "G-12": {"b.go": 3}},
		Nolint:    baseline.Counts{"revive": {"a.go": 4}},
	}
}

func TestAcceptNewLawsChangesOnlyTheNewLawsRows(t *testing.T) {
	old := baseline.Init(baseline.Measure{
		Build: testBuild, JudgedLaws: 3, Functions: map[string]float64{"m.F": 30, "m.Paid": 15},
		Laws: baseline.Counts{"G-12": {"b.go": 1}},
	})
	old.Ledger.Survivors, old.SurvivorsTimedOut = map[string]int{"a.go": 1}, []string{"k"}
	got, added, err := baseline.AcceptNewLaws(old, measured("G-02", "G-12", "G-40", "G-42"), applicable, []string{"G-42"}, "one two three", " me ")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(added, []string{"G-42"}) || !slices.Equal(got.Judged, []string{"G-02", "G-12", "G-40", "G-42"}) || got.JudgedLaws != 4 {
		t.Errorf("added %v judged %v judged_laws %d", added, got.Judged, got.JudgedLaws)
	}
	var changed []string
	for _, c := range baseline.Raised(old, got) {
		changed = append(changed, c.Kind+" "+c.Key)
	}
	if want := []string{"laws G-42:a.go", "suppressions.ack G-42:c.go"}; !slices.Equal(changed, want) {
		t.Errorf("raised %v, want %v", changed, want)
	}
	if len(baseline.Raised(got, old)) != 1 { // the way back lowers judged_laws and nothing else is lower or gone
		t.Errorf("something was lowered or removed: %v", baseline.Raised(got, old))
	}
	if len(got.Regressions) != 2 || got.Regressions[0].From != nil || got.Regressions[0].Owner != "me" {
		t.Errorf("records %+v", got.Regressions)
	}
	if got.Ledger.Survivors["a.go"] != 1 || !slices.Equal(got.SurvivorsTimedOut, []string{"k"}) || !got.Build.Equal(testBuild) {
		t.Errorf("survivors or build changed: %+v", got)
	}
}

// It writes even when the new law has no instance, and judged_laws never falls.
func TestAcceptNewLawsWithNoInstance(t *testing.T) {
	old := baseline.Init(baseline.Measure{Build: testBuild, JudgedLaws: 9})
	got, _, err := baseline.AcceptNewLaws(old, baseline.Measure{JudgedLaws: 1, Judged: []string{"G-42"}}, applicable, []string{"G-42"}, "one two three", "me")
	if err != nil {
		t.Fatal(err)
	}
	if got.JudgedLaws != 9 || len(got.Regressions) != 0 || len(got.Ledger.Laws) != 0 || !slices.Contains(got.Judged, "G-42") {
		t.Errorf("%+v", got)
	}
}

func TestAcceptNewLawsRefusals(t *testing.T) {
	old := baseline.Init(baseline.Measure{Build: testBuild})
	for name, c := range map[string]struct {
		judged, due []string
		reason      string
		want        string
	}{
		"a short reason":   {judged: []string{"G-42"}, reason: "two words", want: "at least three words"},
		"the due law left": {judged: []string{"G-02"}, due: []string{"G-42"}, reason: "one two three", want: "did not judge G-42"},
		"nothing new":      {judged: []string{"G-02", "G-12"}, reason: "one two three", want: "nothing to accept"},
	} {
		_, _, err := baseline.AcceptNewLaws(old, baseline.Measure{Judged: c.judged}, applicable, c.due, c.reason, "me")
		var ref *baseline.RefusalError
		if !errors.As(err, &ref) || !strings.Contains(ref.Msg, c.want) {
			t.Errorf("%s: %v, want a refusal saying %q", name, err, c.want)
		}
	}
}

// --init records the list, a full accept adds to it, and no other write of the
// ledger loses or grows it.
func TestWhichWritesChangeTheJudgedList(t *testing.T) {
	first := baseline.Init(measured("G-02", "G-12"))
	if !slices.Equal(first.Judged, []string{"G-02", "G-12"}) {
		t.Fatalf("init %v", first.Judged)
	}
	later := measured("G-02", "G-42")
	later.Functions["m.Later"] = 25
	if got := baseline.Lower(first, later); !slices.Equal(got.Judged, first.Judged) {
		t.Errorf("a plain write: %v", got.Judged)
	}
	all, err := baseline.Accept(first, later, "one two three", "me")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(all.Judged, []string{"G-02", "G-12", "G-42"}) {
		t.Errorf("a full accept: %v", all.Judged)
	}
	if got, err := baseline.Accept(first, baseline.Measure{Functions: map[string]float64{"m.G": 40}, JudgedLaws: 2}, "one two three", "me"); err != nil || !slices.Equal(got.Judged, first.Judged) {
		t.Errorf("an accept of a run that names no law: %v %v", got.Judged, err)
	}
	renamed, err := baseline.Rename(first, "m.F", "m.G", baseline.KeySets{Functions: []string{"m.G"}})
	if err != nil || !slices.Equal(renamed.Judged, first.Judged) {
		t.Errorf("rename: %v %v", renamed.Judged, err)
	}
	kind, err := baseline.InitSurvivors(&first, baseline.Measure{Judged: []string{"G-99"}}, baseline.Survivors{})
	if err != nil || !slices.Equal(kind.Judged, first.Judged) {
		t.Errorf("the survivors record: %v %v", kind.Judged, err)
	}
	for name, write := range map[string]func() (baseline.File, error){
		"lower": func() (baseline.File, error) { return baseline.LowerSurvivors(kind, baseline.Survivors{}) },
		"raise": func() (baseline.File, error) {
			return baseline.AcceptSurvivors(kind, baseline.Survivors{Files: map[string]int{"a.go": 1}}, "one two three", "me")
		},
	} {
		if got, err := write(); err != nil || !slices.Equal(got.Judged, first.Judged) {
			t.Errorf("survivors %s: %v %v", name, got.Judged, err)
		}
	}
	alone, err := baseline.InitSurvivors(nil, measured("G-02"), baseline.Survivors{})
	if err != nil || !slices.Equal(alone.Judged, []string{"G-02"}) {
		t.Errorf("a new baseline for the kind: %v %v", alone.Judged, err)
	}
}

func TestJudgedIDsAreTheLawsTheRunJudged(t *testing.T) {
	f := newFeeds(t)
	f.in.Report.Laws = report.Laws{ApplicableJudged: 2, Results: []report.LawResult{
		{ID: "G-42", Verdict: "refuse"}, {ID: "G-43", Verdict: "not-evaluated"}, {ID: "G-02", Verdict: "allow"},
	}}
	m, err := baseline.Collect(f.in)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.Judged, []string{"G-02", "G-42"}) {
		t.Errorf("judged %v", m.Judged)
	}
}
