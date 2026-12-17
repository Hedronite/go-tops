package gate

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/Hedronite/go-tops/internal/lawpass"
	"github.com/Hedronite/go-tops/internal/laws"
)

func TestLawEvidenceScanAcksErrorFails(t *testing.T) {
	d := deps(nil)
	d.ScanAcks = func(string, string) (laws.FileCounts, error) {
		return nil, errors.New("broken acks")
	}
	_, err := lawEvidence(context.Background(), d, &Env{Dir: "."}, cfg(), Options{MaxTier: 1}, true, false, nil)
	if err == nil {
		t.Fatal("want error from ScanAcks")
	}
}

func TestLawEvidenceReturnsEarlyWhenLawsOutOfRange(t *testing.T) {
	d := deps(nil)
	ev, err := lawEvidence(context.Background(), d, &Env{Dir: "."}, cfg(), Options{MaxTier: 1}, false, false, nil)
	if err != nil || ev.LintPassOK || ev.AnalyzersOK {
		t.Fatalf("ev=%+v err=%v", ev, err)
	}
}

func TestLawEvidenceStoppedSkipsRefusals(t *testing.T) {
	d := deps(nil)
	ev, err := lawEvidence(context.Background(), d, &Env{Dir: "."}, cfg(), Options{MaxTier: 1}, true, true, nil)
	if err != nil || ev.LintPassOK || len(ev.Refusals) != 0 {
		t.Fatalf("ev=%+v err=%v", ev, err)
	}
}

func TestLawEvidenceSkipsRefusalsWhenLintFails(t *testing.T) {
	d := deps(nil)
	d.LawsRun = func(context.Context, string, string) (laws.RunnerResult, error) {
		return laws.RunnerResult{
			OK:        true,
			ByLawFile: map[string]map[string]int{"G-11": {"a.go": 1}},
		}, nil
	}
	d.LawPass = func(context.Context, *Env) (lawpass.LintResult, error) {
		return lawpass.LintResult{}, errors.New("lint broke")
	}
	env := &Env{Dir: "."}
	ev, err := lawEvidence(context.Background(), d, env, cfg(), Options{MaxTier: 1}, true, false, nil)
	if err != nil || ev.LintPassOK || ev.Refusals != nil || env.RatchetLawRefusals != nil {
		t.Fatalf("ev=%+v env=%v err=%v", ev, env.RatchetLawRefusals, err)
	}
}

func TestLawEvidenceSkipsRefusalsBelowTierOne(t *testing.T) {
	d := deps(nil)
	d.LawsRun = func(context.Context, string, string) (laws.RunnerResult, error) {
		return laws.RunnerResult{
			OK:        true,
			ByLawFile: map[string]map[string]int{"G-11": {"a.go": 1}},
		}, nil
	}
	env := &Env{Dir: "."}
	ev, err := lawEvidence(context.Background(), d, env, cfg(), Options{MaxTier: 0}, true, false, nil)
	if err != nil || ev.Refusals != nil || env.RatchetLawRefusals != nil {
		t.Fatalf("ev=%+v env=%v err=%v", ev, env.RatchetLawRefusals, err)
	}
}

func TestLawEvidenceAttachesRefusals(t *testing.T) {
	d := deps(nil)
	d.LawPass = func(context.Context, *Env) (lawpass.LintResult, error) {
		return lawpass.LintResult{
			ByLaw: map[string]int{"G-12": 1},
			Issues: []lawpass.LintIssue{{
				FromLinter: "errcheck",
				Pos:        lawpass.Pos{Filename: "a.go", Line: 1},
			}},
		}, nil
	}
	ev, err := lawEvidence(context.Background(), d, &Env{Dir: "."}, cfg(), Options{MaxTier: 1}, true, false, nil)
	if err != nil || !ev.LintPassOK {
		t.Fatalf("ev=%+v err=%v", ev, err)
	}
	if ev.Refusals["G-12"]["a.go"] != 1 {
		t.Fatalf("refusals=%+v", ev.Refusals)
	}
}

func TestAttachRefusalsSetsEnvMap(t *testing.T) {
	env := &Env{Dir: ".", Config: Config{Class: "binary-cli"}}
	ev := &laws.Evidence{
		LintPassOK: true,
		Lint: lawpass.LintResult{
			Issues: []lawpass.LintIssue{{
				FromLinter: "errcheck",
				Pos:        lawpass.Pos{Filename: "x.go", Line: 2},
			}},
		},
	}
	attachRefusals(env, ev)
	if env.RatchetLawRefusals == nil || ev.Refusals["G-12"]["x.go"] != 1 {
		t.Fatalf("env=%+v ev=%+v", env.RatchetLawRefusals, ev.Refusals)
	}
}

func TestAttachRefusalsScopesCountsAndFindingsToClass(t *testing.T) {
	revive := lawpass.LintIssue{FromLinter: "revive", Text: "exported function Exported should have comment", Pos: lawpass.Pos{Filename: "x.go", Line: 2, Column: 1}}
	errcheck := lawpass.LintIssue{FromLinter: "errcheck", Text: "Error return value is not checked", Pos: lawpass.Pos{Filename: "x.go", Line: 3, Column: 2}}
	unmapped := lawpass.LintIssue{FromLinter: "gosec", Text: "G101: hardcoded credentials", Pos: lawpass.Pos{Filename: "x.go", Line: 4, Column: 3}}
	ev := &laws.Evidence{
		LintPassOK:  true,
		AnalyzersOK: true,
		Lint:        lawpass.LintResult{Issues: []lawpass.LintIssue{revive, errcheck, unmapped}},
		AnalyzersByFile: map[string]map[string]int{
			"G-12": {"x.go": 1},
			"G-20": {"x.go": 1},
			"G-23": {"x.go": 1},
			"G-24": {"x.go": 1},
		},
	}
	cases := []struct {
		class        string
		wantRefusals laws.FileCounts
		wantLinters  []string
	}{
		{
			"binary-service",
			laws.FileCounts{"G-12": {"x.go": 2}, "G-20": {"x.go": 1}},
			[]string{"errcheck"},
		},
		{
			"binary-cli",
			laws.FileCounts{"G-12": {"x.go": 2}},
			[]string{"errcheck"},
		},
		{
			"library-core",
			laws.FileCounts{"G-12": {"x.go": 2}, "G-21": {"x.go": 1}, "G-23": {"x.go": 1}, "G-24": {"x.go": 1}},
			[]string{"errcheck", "revive"},
		},
	}
	for _, c := range cases {
		env := &Env{Dir: ".", Config: Config{Class: c.class}}
		gotEv := *ev
		gotEv.Lint.Issues = slices.Clone(ev.Lint.Issues)
		attachRefusals(env, &gotEv)
		if !reflect.DeepEqual(gotEv.Refusals, c.wantRefusals) {
			t.Errorf("%s: ev.Refusals = %#v, want %#v", c.class, gotEv.Refusals, c.wantRefusals)
		}
		if !reflect.DeepEqual(env.RatchetLawRefusals, map[string]map[string]int(c.wantRefusals)) {
			t.Errorf("%s: env.RatchetLawRefusals = %#v, want %#v", c.class, env.RatchetLawRefusals, c.wantRefusals)
		}
		var gotLinters []string
		for _, is := range env.RatchetLawFindings {
			gotLinters = append(gotLinters, is.FromLinter)
		}
		slices.Sort(gotLinters)
		if !slices.Equal(gotLinters, c.wantLinters) {
			t.Errorf("%s: env.RatchetLawFindings linters = %v, want %v", c.class, gotLinters, c.wantLinters)
		}
		if slices.Contains(c.wantLinters, "errcheck") {
			want := errcheck
			found := false
			for _, is := range env.RatchetLawFindings {
				if is == want {
					found = true
				}
			}
			if !found {
				t.Errorf("%s: env.RatchetLawFindings = %#v, want %#v preserved", c.class, env.RatchetLawFindings, want)
			}
		}
	}
}

func TestLawEvidenceCollectsAcks(t *testing.T) {
	want := laws.FileCounts{"G-12": {"a.go": 1}}
	d := deps(nil)
	d.ScanAcks = func(string, string) (laws.FileCounts, error) { return want, nil }
	ev, err := lawEvidence(context.Background(), d, &Env{Dir: "."}, cfg(), Options{MaxTier: 1}, true, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Acks["G-12"]["a.go"] != 1 {
		t.Fatalf("acks=%+v", ev.Acks)
	}
}
