package gate

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestTierTwoOptions(t *testing.T) {
	for name, c := range map[string]struct {
		args  []string
		ok    bool
		first bool
		dir   string
		text  string
	}{
		"both at tier 2":         {args: []string{"--max-tier", "2", "--mutation-shards", "d", "--first-record", "survivors"}, ok: true, first: true, dir: "d"},
		"neither":                {args: []string{"--max-tier", "1"}, ok: true},
		"another kind":           {args: []string{"--max-tier", "2", "--first-record", "laws"}, text: "only the survivors kind"},
		"shards at tier 1":       {args: []string{"--mutation-shards", "d"}, text: "belong to --max-tier 2"},
		"first record at tier 1": {args: []string{"--first-record", "survivors"}, text: "belong to --max-tier 2"},
		"at tier 3":              {args: []string{"--max-tier", "3", "--first-record", "survivors"}, ok: true, first: true},
	} {
		var out, errs bufPrinter
		o, _, code, ok := parseOptions(c.args, &out, &errs)
		if ok != c.ok || o.FirstRecord != c.first || o.MutationShards != c.dir && c.ok {
			t.Errorf("%s: ok %v options %+v", name, ok, o)
		}
		if !c.ok && (code != ExitConfig || !strings.Contains(errs.String(), c.text)) {
			t.Errorf("%s: code %d %q", name, code, errs.String())
		}
	}
}

// The layers see the run's tier and its tier 2 options.
func TestTheRunHandsTheTierTwoOptionsToItsLayers(t *testing.T) {
	c := cfg()
	c.RequiredLaws = nil
	seen := &envLayer{}
	d := deps([]Layer{seen})
	mustRun(t, c, Options{MaxTier: 2, MutationShards: "d", FirstRecord: true}, d)
	if seen.env.MaxTier != 2 || seen.env.MutationShards != "d" || !seen.env.FirstRecord {
		t.Errorf("env %+v", seen.env)
	}
}

type envLayer struct{ env Env }

func (*envLayer) ID() string      { return "env" }
func (*envLayer) Tier() int       { return 1 }
func (*envLayer) Needs() []string { return nil }
func (l *envLayer) Run(_ context.Context, e *Env) Result {
	l.env = *e
	return Result{Outcome: Pass}
}

// §6.7: custody of the survivors kind runs under hard and ratchet, and a
// problem fails the run.
func TestCustodyFailsTheRunUnderHardAndRatchet(t *testing.T) {
	problem := func(context.Context, *Env) ([]string, error) { return []string{"entry raised", "kind removed"}, nil }
	for enforce, judged := range map[string]bool{"hard": true, "ratchet": true, "advisory": false} {
		c := cfg()
		c.RequiredLaws = nil
		c.Enforce = enforce
		if enforce == "advisory" {
			c.AdvisoryExpires = "2099-01-01"
		}
		d := deps(gateLayers(nil, nil))
		d.Custody = problem
		r := mustRun(t, c, opts(), d)
		failed := slices.Contains(r.Report.Summary.Failed, SurvivorsCustody)
		if failed != judged || strings.Contains(r.Text, "survivors: entry raised\nsurvivors: kind removed\n") != judged {
			t.Errorf("%s: failed %v\n%s", enforce, r.Report.Summary.Failed, r.Text)
		}
		if judged && r.ExitCode != ExitFail {
			t.Errorf("%s: exit %d", enforce, r.ExitCode)
		}
	}
}

func TestCustodyThatCannotJudgeFails(t *testing.T) {
	d := Deps{Custody: func(context.Context, *Env) ([]string, error) { return nil, errors.New("no base") }}
	if got := d.custodyStage(context.Background(), Config{Enforce: "hard"}, &Env{}, false); !slices.Equal(got, []string{"no base"}) {
		t.Errorf("%v", got)
	}
	if got := d.custodyStage(context.Background(), Config{Enforce: "hard"}, &Env{}, true); got != nil {
		t.Errorf("a stopped run was judged: %v", got)
	}
}

func TestTheDefaultCustodyJudgesWhenNoneIsGiven(t *testing.T) {
	old := DefaultCustody
	t.Cleanup(func() { DefaultCustody = old })
	DefaultCustody = nil
	if got := (Deps{}).custodyStage(context.Background(), Config{Enforce: "hard"}, &Env{}, false); got != nil {
		t.Errorf("no judge: %v", got)
	}
	DefaultCustody = func(context.Context, *Env) ([]string, error) { return []string{"d"}, nil }
	if got := (Deps{}).custodyStage(context.Background(), Config{Enforce: "ratchet"}, &Env{}, false); !slices.Equal(got, []string{"d"}) {
		t.Errorf("default: %v", got)
	}
	if custodyText(nil) != "" {
		t.Error("text for no problem")
	}
}

// R14: a dry run says what the runner would skip, the layer's own reason too.
func TestDryRunShowsALayerThatWouldNotRunHere(t *testing.T) {
	c := cfg()
	c.RequiredLaws = nil
	c.Layers = map[string]LayerConfig{"off": {Reason: "switched off"}}
	away := &skipper{fakeLayer: fakeLayer{id: "away", tier: 1}, reason: "not the named benchmark host"}
	here := &skipper{fakeLayer: fakeLayer{id: "here", tier: 1}}
	ls := []Layer{away, here, &fakeLayer{id: "off", tier: 1}, &fakeLayer{id: "deep", tier: 2}}
	r := mustRun(t, c, Options{MaxTier: 1, DryRun: true}, deps(ls))
	for _, want := range []string{
		"  away         tier 1  skip: not the named benchmark host\n",
		"  here         tier 1  would run\n",
		"  off          tier 1  skip: switched off\n",
		"  deep         tier 2  out of range\n",
	} {
		if !strings.Contains(r.Text, want) {
			t.Errorf("dry run lacks %q:\n%s", want, r.Text)
		}
	}
}
