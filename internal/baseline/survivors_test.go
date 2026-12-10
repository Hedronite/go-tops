package baseline_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/baseline"
)

func run(timedOut []string, files ...any) baseline.Survivors {
	out := baseline.Survivors{Files: map[string]int{}, TimedOut: timedOut}
	for i := 0; i < len(files); i += 2 {
		name, ok1 := files[i].(string)
		n, ok2 := files[i+1].(int)
		if ok1 && ok2 {
			out.Files[name] = n
		}
	}
	return out
}

func mustInit(t *testing.T, old *baseline.File, m baseline.Measure, s baseline.Survivors) baseline.File {
	t.Helper()
	f, err := baseline.InitSurvivors(old, m, s)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func roundTrip(t *testing.T, f baseline.File) (baseline.File, string) {
	t.Helper()
	data := baseline.Marshal(f)
	if err := validate(t, data); err != nil {
		t.Fatalf("not a baseline: %v\n%s", err, data)
	}
	back, err := baseline.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if again := baseline.Marshal(back); string(again) != string(data) {
		t.Fatalf("not stable:\n%s\n%s", data, again)
	}
	return back, string(data)
}

// §6.7: a baseline written for the kind alone holds the build and judged_laws,
// and the key stays when the run found no survivor.
func TestInitSurvivorsRecordsTheKindEvenWhenEmpty(t *testing.T) {
	f := mustInit(t, nil, baseline.Measure{Build: testBuild, JudgedLaws: 17, Functions: map[string]float64{"m.F": 20}}, run(nil, "z.go", 0))
	if _, ok := f.Ledger.Survivors["z.go"]; ok {
		t.Error("a count of 0 became an entry")
	}
	back, text := roundTrip(t, f)
	if back.Ledger.Survivors == nil || len(back.Ledger.Survivors) != 0 || back.JudgedLaws != 17 || !back.Build.Equal(testBuild) {
		t.Fatalf("%+v", back)
	}
	if !strings.Contains(text, `"survivors": {}`) || strings.Contains(text, "functions") || strings.Contains(text, "timed_out") {
		t.Errorf("%s", text)
	}
	if _, err := baseline.InitSurvivors(&back, baseline.Measure{}, run(nil)); err == nil || !strings.Contains(fmt.Sprint(err), "already records") {
		t.Errorf("a second record: %v", err)
	}
	plain, text := roundTrip(t, baseline.Init(legacy()))
	if plain.Ledger.Survivors != nil || strings.Contains(text, "survivors") {
		t.Errorf("a ledger that never recorded the kind: %s", text)
	}
}

func TestInitSurvivorsAddsTheKindAndChangesNothingElse(t *testing.T) {
	old := baseline.Init(legacy())
	f := mustInit(t, &old, baseline.Measure{JudgedLaws: 99, Build: baseline.Build{GOOS: "plan9"}}, run([]string{"k2", "k1", "k1"}, "a.go", 2, "b.go", 1))
	back, text := roundTrip(t, f)
	if back.JudgedLaws != old.JudgedLaws || !back.Build.Equal(old.Build) || len(back.Ledger.Functions) != 8 || len(back.Regressions) != 0 {
		t.Errorf("%+v", back)
	}
	if back.Ledger.Survivors["a.go"] != 2 || back.Ledger.Survivors["b.go"] != 1 || !slices.Equal(back.SurvivorsTimedOut, []string{"k1", "k2"}) {
		t.Errorf("%s", text)
	}
	if old.Ledger.Survivors != nil {
		t.Error("the input changed")
	}
}

func recorded(t *testing.T) baseline.File {
	t.Helper()
	old := baseline.Init(legacy())
	return mustInit(t, &old, baseline.Measure{}, run([]string{"k1"}, "a.go", 3, "b.go", 2))
}

// Writes only lower; a paid entry goes, a new one is not added, and a changed
// list of timed-out keys carries its record.
func TestLowerSurvivorsLowersAndReplacesTheKeys(t *testing.T) {
	old := recorded(t)
	f, err := baseline.LowerSurvivors(old, run([]string{"k9"}, "a.go", 1, "c.go", 4))
	if err != nil {
		t.Fatal(err)
	}
	back, text := roundTrip(t, f)
	if len(back.Ledger.Survivors) != 1 || back.Ledger.Survivors["a.go"] != 1 || !slices.Equal(back.SurvivorsTimedOut, []string{"k9"}) {
		t.Fatalf("%s", text)
	}
	if len(back.Regressions) != 1 || back.Regressions[0].Kind != "survivors_timed_out" || back.Regressions[0].To != 1 || back.Regressions[0].Owner != "gotops" {
		t.Errorf("records %+v", back.Regressions)
	}
	same, err := baseline.LowerSurvivors(back, run([]string{"k9"}, "a.go", 5))
	if err != nil {
		t.Fatal(err)
	}
	if same.Ledger.Survivors["a.go"] != 1 || len(same.Regressions) != 1 {
		t.Errorf("an unchanged list keeps its record and no entry rises: %+v", same)
	}
	empty, err := baseline.LowerSurvivors(back, run(nil))
	if err != nil {
		t.Fatal(err)
	}
	if empty.Ledger.Survivors == nil || len(empty.Ledger.Survivors) != 0 || empty.SurvivorsTimedOut != nil || empty.Regressions != nil {
		t.Errorf("everything paid: %+v", empty)
	}
	if _, err := baseline.LowerSurvivors(baseline.Init(legacy()), run(nil)); err == nil || !strings.Contains(fmt.Sprint(err), "records no survivors kind") {
		t.Errorf("no kind: %v", err)
	}
}

func TestAcceptSurvivorsRaisesWithARecord(t *testing.T) {
	old := recorded(t)
	f, err := baseline.AcceptSurvivors(old, run([]string{"k1"}, "a.go", 5, "b.go", 1, "c.go", 2, "d.go", 0), goodReason, " maintainer ")
	if err != nil {
		t.Fatal(err)
	}
	back, text := roundTrip(t, f)
	if back.Ledger.Survivors["a.go"] != 5 || back.Ledger.Survivors["b.go"] != 1 || back.Ledger.Survivors["c.go"] != 2 {
		t.Fatalf("%s", text)
	}
	byKey := map[string]baseline.Regression{}
	for _, r := range back.Regressions {
		byKey[r.Key] = r
	}
	a, c := byKey["a.go"], byKey["c.go"]
	if a.From == nil || *a.From != 3 || a.To != 5 || a.Owner != "maintainer" || c.From != nil || c.To != 2 || len(back.Regressions) != 2 {
		t.Errorf("records %+v", back.Regressions)
	}
	again, err := baseline.AcceptSurvivors(back, run([]string{"k1"}, "a.go", 6, "b.go", 1, "c.go", 2), goodReason, "maintainer")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range again.Regressions {
		if r.Key == "a.go" && (r.From == nil || *r.From != 3 || r.To != 6) {
			t.Errorf("a raised again keeps its first from: %+v", r)
		}
	}
	if len(again.Regressions) != 2 {
		t.Errorf("records %+v", again.Regressions)
	}
	for name, c := range map[string]struct {
		old           baseline.File
		run           baseline.Survivors
		reason, owner string
	}{
		"nothing to raise": {old, run([]string{"k1"}, "a.go", 3), goodReason, "maintainer"},
		"a short reason":   {old, run(nil, "a.go", 9), "no", "maintainer"},
		"no owner":         {old, run(nil, "a.go", 9), goodReason, ""},
		"no kind":          {baseline.Init(legacy()), run(nil, "a.go", 9), goodReason, "maintainer"},
	} {
		if _, err := baseline.AcceptSurvivors(c.old, c.run, c.reason, c.owner); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	one, err := baseline.AcceptSurvivors(old, run([]string{"k1"}, "a.go", 3, "b.go", 2, "e.go", 1), goodReason, "maintainer")
	if err != nil || one.Ledger.Survivors["e.go"] != 1 || len(one.Regressions) != 1 {
		t.Errorf("a new count of 1: %+v %v", one.Regressions, err)
	}
	if _, err := baseline.AcceptSurvivors(old, run([]string{"k1"}), goodReason, "m"); !errors.Is(err, baseline.ErrNothingToAccept) {
		t.Errorf("err %v", err)
	}
}

// The other writes carry the kind and its keys through unchanged.
func TestPlainWritesKeepTheSurvivorsKind(t *testing.T) {
	old := mustInit(t, nil, baseline.Measure{Build: testBuild}, run([]string{"k1"}, "a.go", 3))
	lowered := baseline.Lower(old, baseline.Measure{Build: testBuild})
	if lowered.Ledger.Survivors["a.go"] != 3 || !slices.Equal(lowered.SurvivorsTimedOut, []string{"k1"}) {
		t.Errorf("lower: %+v", lowered)
	}
	empty := mustInit(t, nil, baseline.Measure{Build: testBuild}, run(nil))
	if got := baseline.Lower(empty, baseline.Measure{Build: testBuild}); got.Ledger.Survivors == nil {
		t.Error("lower dropped a recorded empty kind")
	}
	accepted, err := baseline.Accept(empty, legacy(), goodReason, "maintainer")
	if err != nil || accepted.Ledger.Survivors == nil {
		t.Errorf("accept: %+v %v", accepted.Ledger.Survivors, err)
	}
	renamed, err := baseline.Rename(accepted, "m/a.F1", "m/a.G1", baseline.KeySets{Functions: []string{"m/a.G1"}})
	if err != nil || renamed.Ledger.Survivors == nil {
		t.Errorf("rename: %+v %v", renamed.Ledger.Survivors, err)
	}
	moved, err := baseline.LowerSurvivors(old, run([]string{"k2"}, "a.go", 3))
	if err != nil {
		t.Fatal(err)
	}
	if got := baseline.Lower(moved, baseline.Measure{Build: testBuild}); len(got.Regressions) != 1 {
		t.Errorf("a plain write pruned the record of the keys: %+v", got.Regressions)
	}
}

// R8, R10: what the diff base forbids.
func TestSurvivorsCustody(t *testing.T) {
	base := recorded(t)
	same := func() *baseline.File { f, _ := roundTrip(t, base); return &f }
	change := func(edit func(*baseline.File)) *baseline.File {
		f := same()
		edit(f)
		return f
	}
	raised := change(func(f *baseline.File) { f.Ledger.Survivors["a.go"] = 4 })
	added := change(func(f *baseline.File) { f.Ledger.Survivors["z.go"] = 1 })
	keys := change(func(f *baseline.File) { f.SurvivorsTimedOut = append(f.SurvivorsTimedOut, "hand") })
	lowered := change(func(f *baseline.File) { f.Ledger.Survivors["a.go"] = 1; delete(f.Ledger.Survivors, "b.go") })
	removed := change(func(f *baseline.File) { f.Ledger.Survivors = nil })
	for name, c := range map[string]struct {
		cur    *baseline.File
		raises bool
		want   string
	}{
		"unchanged":               {same(), true, ""},
		"lowered":                 {lowered, true, ""},
		"raised":                  {raised, true, "survivors entry a.go raised from 3 to 4"},
		"added":                   {added, true, "survivors entry z.go added at 1"},
		"timed-out keys by hand":  {keys, true, "survivors_timed_out changed with no record"},
		"raised, left to ratchet": {raised, false, ""},
		"the kind removed":        {removed, false, "ledger.survivors was removed"},
		"the baseline deleted":    {nil, false, "was deleted"},
	} {
		got := baseline.SurvivorsCustody(&base, c.cur, c.raises)
		if (c.want == "") != (len(got) == 0) || c.want != "" && !strings.Contains(strings.Join(got, " "), c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	// A base without the kind, or no base, has nothing to hold: the first record.
	plain := baseline.Init(legacy())
	if got := baseline.SurvivorsCustody(&plain, raised, true); len(got) != 0 {
		t.Errorf("first record: %q", got)
	}
	if got := baseline.SurvivorsCustody(nil, raised, true); len(got) != 0 {
		t.Errorf("no base: %q", got)
	}
	// The raise rule of the ratchet sees the same changes, and not the first record.
	if got := baseline.Raised(plain, *raised); slices.ContainsFunc(got, func(c baseline.Change) bool { return strings.HasPrefix(c.Kind, "survivors") }) {
		t.Errorf("a first record reads as a raise: %+v", got)
	}
	if got := baseline.Raised(base, *keys); len(got) != 1 || got[0].Kind != "survivors_timed_out" {
		t.Errorf("raised %+v", got)
	}
}

// A record accepts only the change it names: its kind, its key and its value.
func TestCustodyNeedsTheRecordOfThatChange(t *testing.T) {
	base := recorded(t)
	raised, _ := roundTrip(t, base)
	raised.Ledger.Survivors["a.go"] = 4
	record := func(kind, key string, to float64) baseline.Regression {
		return baseline.Regression{Kind: kind, Key: key, To: to, Reason: goodReason, Owner: "maintainer"}
	}
	for name, c := range map[string]struct {
		rec baseline.Regression
		ok  bool
	}{
		"the record":    {record("survivors", "a.go", 4), true},
		"another kind":  {record("laws", "a.go", 4), false},
		"another key":   {record("survivors", "b.go", 4), false},
		"a lower value": {record("survivors", "a.go", 3), false},
		"a higher one":  {record("survivors", "a.go", 5), false},
	} {
		cur := raised
		cur.Regressions = []baseline.Regression{c.rec}
		if got := baseline.SurvivorsCustody(&base, &cur, true); (len(got) == 0) != c.ok {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// A write's own record is what lets the gate accept it.
func TestCustodyAcceptsTheWrites(t *testing.T) {
	base := recorded(t)
	lowered, err := baseline.LowerSurvivors(base, run([]string{"k7"}, "a.go", 2, "b.go", 2))
	if err != nil {
		t.Fatal(err)
	}
	accepted, err := baseline.AcceptSurvivors(base, run([]string{"k1", "k2"}, "a.go", 7, "b.go", 2, "n.go", 1), goodReason, "maintainer")
	if err != nil {
		t.Fatal(err)
	}
	emptied, err := baseline.LowerSurvivors(base, run(nil, "a.go", 3, "b.go", 2))
	if err != nil {
		t.Fatal(err)
	}
	for name, cur := range map[string]baseline.File{"lower": lowered, "accept": accepted, "no timed-out key left": emptied} {
		back, _ := roundTrip(t, cur)
		if got := baseline.SurvivorsCustody(&base, &back, true); len(got) != 0 {
			t.Errorf("%s: %q", name, got)
		}
	}
}
