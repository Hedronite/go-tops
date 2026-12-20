package gate

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A repeated/comma-separated --only trims, deduplicates and normalizes explicit
// requested names to config/plan order, while Needs closure still runs.
func TestOnlyMultiValueCommaTrimDedupPlanOrder(t *testing.T) {
	var ran []string
	c := cfg()
	c.RequiredLaws = nil
	r := mustRun(t, c, Options{MaxTier: 1, Only: []string{" crap , hygiene ", "crap", "tests"}}, deps(gateLayers(&ran, nil)))
	if !slices.Equal(r.Report.Only, []string{"hygiene", "tests", "crap"}) {
		t.Fatalf("Report.Only = %v, want explicit normalized [hygiene tests crap]", r.Report.Only)
	}
	wantLayers := []string{"hygiene", "tests", "coverage", "crap"}
	if got := ids(r); !slices.Equal(got, wantLayers) {
		t.Fatalf("report layers = %v, want plan order %v", got, wantLayers)
	}
	gotRan := slices.Clone(ran)
	slices.Sort(gotRan)
	wantRan := slices.Clone(wantLayers)
	slices.Sort(wantRan)
	if !slices.Equal(gotRan, wantRan) {
		t.Fatalf("ran %v, want %v", ran, wantLayers)
	}
	if r.ExitCode != 0 || r.Report.LayerCounts.EnabledInRange != 4 || r.Report.LayerCounts.Ran != 4 {
		t.Fatalf("exit %d counts %+v, want 0 and 4/4", r.ExitCode, r.Report.LayerCounts)
	}
}

// Needs closure of a multi-selected layer runs too, while Run.Only keeps the
// explicit requested names.
func TestOnlyClosureIncludesTierThreeNeeds(t *testing.T) {
	c := cfg()
	c.RequiredLaws = nil
	ls := append(gateLayers(nil, nil),
		&fakeLayer{id: "reproducible", tier: 3, res: res("reproducible", Pass)},
		&fakeLayer{id: "binary-vuln", tier: 3, needs: []string{"reproducible"}, res: res("binary-vuln", Pass)},
		&fakeLayer{id: "sbom-sig", tier: 3, needs: []string{"reproducible"}, res: res("sbom-sig", Pass)},
	)
	for _, tc := range []struct {
		only string
		want []string
	}{
		{"binary-vuln", []string{"reproducible", "binary-vuln"}},
		{"sbom-sig", []string{"reproducible", "sbom-sig"}},
	} {
		r := mustRun(t, c, Options{MaxTier: 3, Only: []string{tc.only}}, deps(ls))
		if !slices.Equal(r.Report.Only, []string{tc.only}) {
			t.Errorf("%s: Report.Only = %v, want [%s]", tc.only, r.Report.Only, tc.only)
		}
		if got := ids(r); !slices.Equal(got, tc.want) {
			t.Errorf("%s: layers = %v, want %v", tc.only, got, tc.want)
		}
		if r.ExitCode != 0 || r.Report.LayerCounts.EnabledInRange != 2 || r.Report.LayerCounts.Ran != 2 {
			t.Errorf("%s: exit %d counts %+v", tc.only, r.ExitCode, r.Report.LayerCounts)
		}
	}
}

func TestOnlyClosureIncludesMutationTests(t *testing.T) {
	c := cfg()
	c.RequiredLaws = nil
	r := mustRun(t, c, Options{MaxTier: 1, Only: []string{"mutation"}}, deps(gateLayers(nil, nil)))
	if !slices.Equal(r.Report.Only, []string{"mutation"}) {
		t.Fatalf("Report.Only = %v, want [mutation]", r.Report.Only)
	}
	if got, want := ids(r), []string{"tests", "mutation"}; !slices.Equal(got, want) {
		t.Fatalf("layers = %v, want %v", got, want)
	}
}

// laws is a boolean include beside real layers: it runs laws along with the
// selected layer and stays last in normalized Run.Only order.
func TestOnlyLawsIsBooleanInclude(t *testing.T) {
	var ran []string
	c := cfg()
	c.RequiredLaws = nil
	r := mustRun(t, c, Options{MaxTier: 1, Only: []string{"laws, hygiene"}}, deps(gateLayers(&ran, nil)))
	if !slices.Equal(r.Report.Only, []string{"hygiene", "laws"}) {
		t.Fatalf("Report.Only = %v, want [hygiene laws]", r.Report.Only)
	}
	if got := ids(r); !slices.Equal(got, []string{"hygiene"}) {
		t.Fatalf("layers = %v, want [hygiene]", got)
	}
	if len(ran) != 1 || ran[0] != "hygiene" {
		t.Fatalf("ran %v, want [hygiene]", ran)
	}
	if len(r.Report.Laws.Results) == 0 || len(r.Report.Laws.OutOfRange) >= len(r.Report.Laws.Results) {
		t.Fatalf("laws layer was left out of range by --only laws,hygiene: %+v", r.Report.Laws)
	}
}

func TestOnlyEmptyTokensFailClosed(t *testing.T) {
	for _, raw := range [][]string{{""}, {" "}, {"hygiene,"}, {",tests"}, {"hygiene,,tests"}, {"hygiene", ""}} {
		err := refusal(t, cfg(), Options{MaxTier: 1, Only: raw}, deps(gateLayers(nil, nil)), 2)
		if !strings.Contains(fmt.Sprint(err), "empty layer name") {
			t.Errorf("%q: error %v does not name the empty token", raw, err)
		}
	}
}

func TestOnlyUnknownAndRatchetFailClosed(t *testing.T) {
	for _, raw := range [][]string{{"nope"}, {"hygiene", "nope"}, {"ratchet"}} {
		err := refusal(t, cfg(), Options{MaxTier: 1, Only: raw}, deps(gateLayers(nil, nil)), 2)
		want := raw[len(raw)-1]
		if !strings.Contains(fmt.Sprint(err), want) || !strings.Contains(fmt.Sprint(err), "no such layer") {
			t.Errorf("%q: error %v does not name %q", raw, err, want)
		}
	}
}

func TestOnlyDisabledLayerFailsClosed(t *testing.T) {
	ls := append(gateLayers(nil, nil), &fakeLayer{id: "bench", tier: 2, res: res("bench", Pass)})
	for _, tc := range []struct {
		lc   LayerConfig
		want string
	}{
		{LayerConfig{Enabled: false, Reason: "no benchmarks"}, "layer bench is disabled: no benchmarks"},
		{LayerConfig{Enabled: false}, "layer bench is disabled"},
	} {
		c := cfg()
		c.Layers = map[string]LayerConfig{"bench": tc.lc}
		err := refusal(t, c, Options{MaxTier: 3, Only: []string{"bench"}}, deps(ls), 2)
		msg := fmt.Sprint(err)
		if !strings.Contains(msg, tc.want) {
			t.Errorf("%+v: error %q does not contain %q", tc.lc, msg, tc.want)
		}
		if tc.lc.Reason == "" && strings.Contains(msg, "disabled:") {
			t.Errorf("%+v: error %q should not have a reason suffix", tc.lc, msg)
		}
	}
	c := cfg()
	c.Layers = map[string]LayerConfig{"coverage": {Enabled: false, Reason: "off"}}
	err := refusal(t, c, Options{MaxTier: 1, Only: []string{"crap"}}, deps(gateLayers(nil, nil)), 2)
	if !strings.Contains(fmt.Sprint(err), "layer coverage is disabled") {
		t.Errorf("closure error %v does not name disabled coverage", err)
	}
}

func TestOnlyAboveMaxTierFailsClosed(t *testing.T) {
	ls := append(gateLayers(nil, nil), &fakeLayer{id: "api-compat", tier: 3, res: res("api-compat", Pass)})
	err := refusal(t, cfg(), Options{MaxTier: 2, Only: []string{"api-compat"}}, deps(ls), 2)
	msg := fmt.Sprint(err)
	for _, want := range []string{"api-compat", "tier 3", "--max-tier 2"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q lacks %q", msg, want)
		}
	}
}

// A class layer that SkipHere's on binary-cli/binary-service is not
// config-disabled: --only api-compat at tier 3 is an exit-0 in-range skip,
// matching the release-workflow loop. library-core runs the layer.
func TestOnlySkipHereIsNotConfigDisabled(t *testing.T) {
	runSkip := func(class string) *Run {
		c := cfg()
		c.Class = class
		c.RequiredLaws = nil
		l := &classSkipLayer{
			fakeLayer: fakeLayer{id: "api-compat", tier: 3, res: res("api-compat", Pass)},
			reason: func(env *Env) string {
				if env.Config.Class != "library-core" {
					return "class " + env.Config.Class + " has no public library API"
				}
				return ""
			},
		}
		return mustRun(t, c, Options{MaxTier: 3, Only: []string{"api-compat"}}, deps([]Layer{l}))
	}
	for _, class := range []string{"binary-cli", "binary-service"} {
		r := runSkip(class)
		if r.ExitCode != 0 || len(r.Report.Layers) != 1 {
			t.Fatalf("%s: exit %d layers %v", class, r.ExitCode, r.Report.Layers)
		}
		l := r.Report.Layers[0]
		if l.ID != "api-compat" || l.Outcome != "skip" || !strings.Contains(l.Reason, "class "+class+" has no public library API") {
			t.Errorf("%s: layer %+v, want in-range skip with class reason", class, l)
		}
		if lc := r.Report.LayerCounts; lc.EnabledInRange != 0 || lc.Ran != 0 {
			t.Errorf("%s: counts %+v, want 0/0 for a skip", class, lc)
		}
	}
	r := runSkip("library-core")
	if r.ExitCode != 0 || len(r.Report.Layers) != 1 || r.Report.Layers[0].Outcome != "pass" {
		t.Fatalf("library-core: exit %d layers %+v, want pass", r.ExitCode, r.Report.Layers)
	}
	if lc := r.Report.LayerCounts; lc.EnabledInRange != 1 || lc.Ran != 1 {
		t.Errorf("library-core: counts %+v, want 1/1", lc)
	}
}

type classSkipLayer struct {
	fakeLayer
	reason func(*Env) string
}

func (l *classSkipLayer) SkipHere(env *Env) string {
	if l.reason != nil {
		return l.reason(env)
	}
	return ""
}

func TestParseOnlyRepeatedCommaAndEmpty(t *testing.T) {
	var so, se bufPrinter
	o, _, code, ok := parseOptions([]string{"--only", " hygiene ", "--only", "tests, crap"}, &so, &se)
	if !ok || code != ExitOK || !slices.Equal(o.Only, []string{"hygiene", "tests", "crap"}) {
		t.Fatalf("parseOptions: ok=%v code=%d only=%v stderr=%q", ok, code, o.Only, se.String())
	}
	for _, args := range [][]string{{"--only", ""}, {"--only", " "}, {"--only", "tests,"}, {"--only", ",tests"}} {
		so.Reset()
		se.Reset()
		_, _, code, ok := parseOptions(args, &so, &se)
		if ok || code != ExitConfig || !strings.Contains(se.String(), "empty layer name") {
			t.Errorf("%v: ok=%v code=%d stderr=%q, want exit 2 empty layer name", args, ok, code, se.String())
		}
	}
}

func TestMainMultiOnlyDryRunAndFailClosedNoReport(t *testing.T) {
	var ran []string
	c := cfg()
	c.RequiredLaws = nil
	d := cmdDeps(t, gateLayers(&ran, nil), c)
	code, out, _ := run([]string{"--dry-run", "--max-tier", "1", "--only", " hygiene ", "--only", "tests,crap"}, d)
	if code != 0 || len(ran) != 0 {
		t.Fatalf("dry run: exit %d ran %v", code, ran)
	}
	for _, want := range []string{"hygiene", "tests", "coverage", "crap", "mutation", "would run", "out of range"} {
		if !strings.Contains(out, want) {
			t.Errorf("dry run output lacks %q:\n%s", want, out)
		}
	}
	assertNoReport(t, d)

	c = cfg()
	c.RequiredLaws = nil
	c.Layers = map[string]LayerConfig{"bench": {Enabled: false, Reason: "no benchmarks"}}
	ls := append(gateLayers(nil, nil),
		&fakeLayer{id: "bench", tier: 2, res: res("bench", Pass)},
		&fakeLayer{id: "api-compat", tier: 3, res: res("api-compat", Pass)},
	)
	d = cmdDeps(t, ls, c)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--only", "bench", "--max-tier", "3"}, "layer bench is disabled"},
		{[]string{"--only", "api-compat", "--max-tier", "2"}, "above --max-tier 2"},
		{[]string{"--only", ""}, "empty layer name"},
		{[]string{"--only", "tests,"}, "empty layer name"},
	} {
		code, _, stderr := run(tc.args, d)
		if code != 2 || !strings.Contains(stderr, tc.want) {
			t.Errorf("%v: exit %d stderr %q, want 2 and %q", tc.args, code, stderr, tc.want)
		}
		assertNoReport(t, d)
	}
}

func TestReportOnlyUnionOfSelectedLayersEmitted(t *testing.T) {
	c := cfg()
	c.RequiredLaws = nil
	r := mustRun(t, c, Options{MaxTier: 1, Only: []string{"hygiene", "tests", "coverage", "crap", "mutation"}}, deps(gateLayers(nil, nil)))
	if !slices.Equal(r.Report.Only, []string{"hygiene", "tests", "coverage", "crap", "mutation"}) {
		t.Fatalf("Report.Only = %v, want normalized explicit selection", r.Report.Only)
	}
}

func TestReportWallSecondsAndLayerSecondsEmitted(t *testing.T) {
	c := cfg()
	c.RequiredLaws = nil
	r := mustRun(t, c, opts(), deps(gateLayers(nil, nil)))
	if r.Report.WallSeconds == nil || *r.Report.WallSeconds < 0 {
		t.Fatalf("WallSeconds = %v", r.Report.WallSeconds)
	}
	if len(r.Report.Layers) != 5 {
		t.Fatalf("layers %d", len(r.Report.Layers))
	}
	for _, l := range r.Report.Layers {
		if l.Seconds == nil || *l.Seconds < 0 {
			t.Errorf("layer %s seconds = %v", l.ID, l.Seconds)
		}
	}
	if r.Report.Only != nil {
		t.Errorf("full run only = %v, want absent", r.Report.Only)
	}
}

func TestReportOnlyOmittedWhenFullEnabledRangeSelected(t *testing.T) {
	c := cfg()
	c.RequiredLaws = nil
	r := mustRun(t, c, Options{MaxTier: 1, Only: []string{"hygiene", "tests", "coverage", "crap", "mutation", "laws"}}, deps(gateLayers(nil, nil)))
	if r.Report.Only != nil {
		t.Fatalf("equivalent full selection wrote only = %v", r.Report.Only)
	}
	if len(r.Report.Layers) != 5 {
		t.Fatalf("layers %d, want 5", len(r.Report.Layers))
	}
	c.Layers = map[string]LayerConfig{"mutation": {Enabled: false, Reason: "off"}}
	r = mustRun(t, c, Options{MaxTier: 1, Only: []string{"hygiene", "tests", "coverage", "crap", "laws"}}, deps(gateLayers(nil, nil)))
	if r.Report.Only != nil {
		t.Fatalf("disabled layer excluded from enabled range; only = %v", r.Report.Only)
	}
}
