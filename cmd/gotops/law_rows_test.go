package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/baseline"
	"github.com/Hedronite/go-tops/internal/report"
)

// GO_TOPS.md §6.7 and §11: a release can judge a law its predecessor did not.
// `baseline --status` says law-rows-due and names the laws, and
// `baseline --accept-regression --new-laws` records their rows and nothing else.

const rowReason = "the release judges G-42 now"

// olderLedger is a ledger written before protocol 0.5.0: no judged list, so it
// holds the sixteen laws 0.4.x judged, with one function over the cap.
func olderLedger() string {
	return string(baseline.Marshal(baseline.Init(baseline.Measure{
		Build: cmdBuild, JudgedLaws: 16, Functions: map[string]float64{"example.com/app/a.Alpha": 30},
	})))
}

// legacyDue are the laws this release judges for binary-cli that a ledger
// without a judged list does not hold: the legacy sixteen omit G-42, and the
// 1.1.0, 1.2.0 and 1.3.0 laws are new.
func legacyDue() []string {
	return []string{"G-05", "G-06", "G-13", "G-15", "G-27", "G-31", "G-32", "G-36", "G-39", "G-42", "G-43", "G-44", "G-45", "G-46", "G-47"}
}

// judging is the fixture of a run that judges the release's laws and finds two
// instances of G-42 beside one of G-12.
func judging(t *testing.T, ids []string) *fixture {
	t.Helper()
	fx := newFixture()
	fx.rep.Laws = report.Laws{ApplicableJudged: len(ids)}
	for _, id := range ids {
		fx.rep.Laws.Results = append(fx.rep.Laws.Results, report.LawResult{ID: id, Verdict: "allow"})
	}
	fx.lawRefusals = map[string]map[string]int{"G-42": {"a/a.go": 2}, "G-12": {"b/b.go": 1}}
	fx.install(t)
	return fx
}

func TestStatusSaysWhenLawRowsAreDue(t *testing.T) {
	notThisOne := slices.DeleteFunc(releaseLaws(), func(id string) bool { return id == "G-42" })
	explicit := string(baseline.Marshal(baseline.Init(baseline.Measure{Build: cmdBuild, Judged: notThisOne})))
	recorded := mustSurvivors(t, nil)
	recorded.Judged = nil
	for name, c := range map[string]struct {
		cfg, ledger string
		code        int
		state       string
		laws        []string
	}{
		"a ledger from before 0.5.0":      {ratchetConfig(t), olderLedger(), 0, "law-rows-due", legacyDue()},
		"a judged list without the law":   {ratchetConfig(t), explicit, 0, "law-rows-due", []string{"G-42"}},
		"before the survivors record":     {ratchetConfig(t), string(baseline.Marshal(recorded)), 0, "law-rows-due", legacyDue()},
		"every law held":                  {ratchetConfig(t), statusLedger(), 0, "survivors-due", nil},
		"hard reads no law row":           {goodConfig(t), olderLedger(), 0, "survivors-due", nil},
		"under hard with the kind":        {goodConfig(t), string(baseline.Marshal(recorded)), 1, "not-ratchet", nil},
		"under ratchet, nothing to write": {ratchetConfig(t), recordedLedger(t), 1, "present", nil},
	} {
		_, mod := statusRepo(t, c.cfg, "", c.ledger)
		code, got, _ := statusIn(t, mod)
		if code != c.code || got.State != c.state || !slices.Equal(got.Laws, c.laws) {
			t.Errorf("%s: exit %d state %q laws %v, want %d %q %v", name, code, got.State, got.Laws, c.code, c.state, c.laws)
		}
		if (got.Build != nil) != (c.code == 0) {
			t.Errorf("%s: build %v", name, got.Build)
		}
	}
}

// The round trip of a law-row raise: due, written, committed, no longer due.
// Only the new law's row is recorded: the function the run scores above its
// entry, the one it scores beside it and G-12's refusal stay as they were.
func TestNewLawsRecordsTheNewRowsAndNothingElse(t *testing.T) {
	dir := repoWith(t, ratchetConfig(t), olderLedger())
	judging(t, releaseLaws())
	code, got, _ := statusIn(t, dir)
	wantStatus(t, code, got, 0, "law-rows-due")

	code, stdout, stderr := baselineIn(t, dir, "--accept-regression", "--new-laws", "--reason", "  "+rowReason+" ", "--owner", "@acme")
	if code != 0 || !strings.Contains(stdout, "The rows of "+strings.Join(legacyDue(), ", ")+" were recorded, 1 regression(s) under owner @acme") {
		t.Fatalf("%d %q %q", code, stdout, stderr)
	}
	f := readLedgerFile(t, dir)
	if f.JudgedLaws != len(releaseLaws()) || !slices.Equal(f.Judged, releaseLaws()) {
		t.Errorf("judged_laws %d judged %v, want %d %v", f.JudgedLaws, f.Judged, len(releaseLaws()), releaseLaws())
	}
	if len(f.Ledger.Laws) != 1 || f.Ledger.Laws["G-42"]["a/a.go"] != 2 {
		t.Errorf("law rows %v, want G-42 alone", f.Ledger.Laws)
	}
	if len(f.Ledger.Functions) != 1 || f.Ledger.Functions["example.com/app/a.Alpha"] != 30 || len(f.Ledger.Findings) != 0 || len(f.Ledger.Packages) != 0 {
		t.Errorf("another entry changed: %+v", f.Ledger)
	}
	want := baseline.Regression{Kind: "laws", Key: "G-42:a/a.go", To: 2, Reason: rowReason, Owner: "@acme"}
	if len(f.Regressions) != 1 || f.Regressions[0] != want {
		t.Errorf("regressions %+v, want %+v", f.Regressions, want)
	}
	commitAll(t, dir)
	code, got, _ = statusIn(t, dir)
	wantStatus(t, code, got, 0, "survivors-due")
	if code, _, stderr := baselineIn(t, dir, "--accept-regression", "--new-laws", "--reason", rowReason, "--owner", "me"); code != 1 || !strings.Contains(stderr, "holds every law judged for the class") {
		t.Errorf("again: %d %q", code, stderr)
	}
}

func TestNewLawsRefusals(t *testing.T) {
	accept := []string{"--accept-regression", "--new-laws", "--reason", rowReason, "--owner", "me"}
	for name, c := range map[string]struct {
		cfg    string
		judged []string
		args   []string
		arch   string
		code   int
		want   string
	}{
		"without accept":     {cfg: ratchetConfig(t), args: []string{"--new-laws"}, code: 2, want: "--new-laws goes with --accept-regression"},
		"with a kind":        {cfg: ratchetConfig(t), args: append([]string{"--kind", "survivors"}, accept...), code: 2, want: "--kind survivors does not"},
		"a two-word reason":  {cfg: ratchetConfig(t), args: []string{"--accept-regression", "--new-laws", "--reason", "bump pin", "--owner", "me"}, code: 2, want: "at least three words"},
		"under hard":         {cfg: goodConfig(t), args: accept, code: 1, want: "only enforce: ratchet reads"},
		"another leg":        {cfg: ratchetConfig(t), args: accept, arch: "mips", code: 1, want: "is not the ledger build"},
		"the law not judged": {cfg: ratchetConfig(t), judged: []string{"G-02"}, args: accept, code: 1, want: "did not judge G-05"},
		"advisory":           {cfg: advisoryConfig(t), args: accept, code: 1, want: "enforce: advisory"},
	} {
		dir := repoWith(t, c.cfg, olderLedger())
		judged := c.judged
		if judged == nil {
			judged = releaseLaws()
		}
		fx := judging(t, judged)
		if c.arch != "" {
			fx.build.GOARCH = c.arch
		}
		code, stdout, stderr := baselineIn(t, dir, c.args...)
		if code != c.code || !strings.Contains(stderr, c.want) {
			t.Errorf("%s: %d %q %q, want %d with %q", name, code, stdout, stderr, c.code, c.want)
		}
		if got := fileBytes(t, dir, ledgerRel); got != olderLedger() {
			t.Errorf("%s: the ledger changed:\n%s", name, got)
		}
	}
}
