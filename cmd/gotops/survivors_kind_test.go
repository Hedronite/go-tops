package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/baseline"
	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/gobuild"
	"github.com/Hedronite/go-tops/internal/report"
)

// fakeSurvivors replaces the tier 2 run with a fixed measure and records the
// shard directory it was given.
func fakeSurvivors(t *testing.T, run *baseline.Survivors, fail *error) *string {
	t.Helper()
	shards := new(string)
	old := measureSurvivors
	measureSurvivors = func(_ context.Context, env *gate.Env, _ baseline.Build) (baseline.Survivors, error) {
		*shards = env.MutationShards
		if fail != nil && *fail != nil {
			return baseline.Survivors{}, *fail
		}
		return *run, nil
	}
	t.Cleanup(func() { measureSurvivors = old })
	return shards
}

const accept = "the parser grows one arm"

// §6.7: --init records the kind from the tier 2 run, a plain write lowers it,
// --accept-regression raises it; judged_laws and the build come with a new file.
func TestBaselineKindSurvivorsRecordsLowersAndRaises(t *testing.T) {
	dir := repoWith(t, goodConfig(t), "")
	fx := newFixture()
	fx.install(t)
	run := baseline.Survivors{Files: map[string]int{"a/a.go": 3}, TimedOut: []string{"k1"}}
	shards := fakeSurvivors(t, &run, nil)

	code, stdout, stderr := baselineIn(t, dir, "--init", "--kind", "survivors", "--mutation-shards", "sh")
	if code != 0 || !strings.Contains(stdout, "survivors 3 in 1 file(s), 1 timed-out key(s)") {
		t.Fatalf("init: %d %q %q", code, stdout, stderr)
	}
	if *shards != "sh" {
		t.Errorf("shards %q", *shards)
	}
	f := readLedgerFile(t, dir)
	if f.JudgedLaws != 2 || !f.Build.Equal(cmdBuild) || f.Ledger.Survivors["a/a.go"] != 3 || len(f.Ledger.Functions) != 0 || !slices.Equal(f.SurvivorsTimedOut, []string{"k1"}) {
		t.Fatalf("init wrote %+v", f)
	}
	if fx.ran != 1 {
		t.Errorf("the feeding layers ran %d times", fx.ran)
	}
	commitAll(t, dir)

	run = baseline.Survivors{Files: map[string]int{"a/a.go": 1, "b/b.go": 4}}
	if code, _, stderr := baselineIn(t, dir, "--kind", "survivors"); code != 0 {
		t.Fatalf("lower: %d %q", code, stderr)
	}
	f = readLedgerFile(t, dir)
	if f.Ledger.Survivors["a/a.go"] != 1 || len(f.Ledger.Survivors) != 1 || f.SurvivorsTimedOut != nil {
		t.Fatalf("lower wrote %+v", f)
	}
	commitAll(t, dir)

	if code, _, stderr := baselineIn(t, dir, "--kind", "survivors", "--accept-regression", "--reason", accept, "--owner", "me"); code != 0 {
		t.Fatalf("raise: %d %q", code, stderr)
	}
	f = readLedgerFile(t, dir)
	if f.Ledger.Survivors["b/b.go"] != 4 || len(f.Regressions) != 1 || f.Regressions[0].Owner != "me" || fx.ran != 1 {
		t.Fatalf("raise wrote %+v, feeding ran %d", f, fx.ran)
	}
}

// Under ratchet the kind is added to the ledger there is, and nothing else moves.
func TestBaselineKindSurvivorsAddsTheKindToALedger(t *testing.T) {
	dir := repoWith(t, ratchetConfig(t), "")
	fx := newFixture()
	fx.install(t)
	if code, _, stderr := baselineIn(t, dir, "--init"); code != 0 {
		t.Fatalf("%d %q", code, stderr)
	}
	commitAll(t, dir)
	before := readLedgerFile(t, dir)
	run := baseline.Survivors{}
	fakeSurvivors(t, &run, nil)
	if code, _, stderr := baselineIn(t, dir, "--init", "--kind", "survivors"); code != 0 {
		t.Fatalf("%d %q", code, stderr)
	}
	after := readLedgerFile(t, dir)
	if after.Ledger.Survivors == nil || len(after.Ledger.Functions) != len(before.Ledger.Functions) || after.JudgedLaws != before.JudgedLaws || fx.ran != 1 {
		t.Errorf("after %+v, feeding ran %d", after, fx.ran)
	}
}

func TestBaselineKindSurvivorsRefusals(t *testing.T) {
	recorded := string(baseline.Marshal(mustSurvivors(t, map[string]int{"a/a.go": 1})))
	plain := string(baseline.Marshal(baseline.Init(baseline.Measure{Build: cmdBuild})))
	off := goodConfig(t) + "gates:\n  mutation: {enabled: false, reason: \"the engine is not wired yet\", expires: \"2099-01-01\"}\n"
	for name, c := range map[string]struct {
		cfg, ledger string
		prepare     func(t *testing.T, dir string, fx *fixture)
		args        []string
		code        int
		want        string
	}{
		"advisory":         {cfg: advisoryConfig(t), args: []string{"--init"}, code: 1, want: "enforce: advisory"},
		"mutation off":     {cfg: off, args: []string{"--init"}, code: 1, want: "mutation gate is off"},
		"recorded":         {cfg: goodConfig(t), ledger: recorded, args: []string{"--init"}, code: 1, want: "already records"},
		"nothing recorded": {cfg: goodConfig(t), ledger: plain, code: 1, want: "records no survivors kind"},
		"no file":          {cfg: goodConfig(t), code: 1, want: "records no survivors kind"},
		"deleted": {
			cfg: goodConfig(t), ledger: recorded, args: []string{"--init"}, code: 1, want: "deleting the file is not a reset",
			prepare: func(t *testing.T, dir string, _ *fixture) {
				if err := os.Remove(filepath.Join(dir, ledgerRel)); err != nil {
					t.Fatal(err)
				}
			},
		},
		"another leg": {
			cfg: goodConfig(t), ledger: recorded, code: 1, want: "is not the ledger build",
			prepare: func(_ *testing.T, _ string, fx *fixture) { fx.build.GOARCH = "mips" },
		},
		"a hand edit": {
			cfg: goodConfig(t), ledger: recorded, code: 2, want: "differs from HEAD",
			prepare: func(t *testing.T, dir string, _ *fixture) { writeFile(t, dir, ledgerRel, recorded+"\n") },
		},
		"not a ledger": {cfg: goodConfig(t), ledger: "x", code: 2, want: ""},
		"bad config":   {cfg: "nonsense: [", args: []string{"--init"}, code: 2, want: "configuration is invalid"},
	} {
		dir := repoWith(t, c.cfg, c.ledger)
		fx := newFixture()
		fx.install(t)
		run := baseline.Survivors{}
		fakeSurvivors(t, &run, nil)
		if c.prepare != nil {
			c.prepare(t, dir, fx)
		}
		code, _, stderr := baselineIn(t, dir, append(c.args, "--kind", "survivors")...)
		if code != c.code || !strings.Contains(stderr, c.want) {
			t.Errorf("%s: exit %d stderr %q, want %d %q", name, code, stderr, c.code, c.want)
		}
	}
}

func mustSurvivors(t *testing.T, files map[string]int) baseline.File {
	t.Helper()
	f, err := baseline.InitSurvivors(nil, baseline.Measure{Build: cmdBuild, Judged: releaseLaws()}, baseline.Survivors{Files: files})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// A run that does not finish, or a write the rules refuse, records nothing.
func TestBaselineKindSurvivorsWritesNothingOnFailure(t *testing.T) {
	recorded := string(baseline.Marshal(mustSurvivors(t, map[string]int{"a/a.go": 2})))
	dir := repoWith(t, goodConfig(t), recorded)
	newFixture().install(t)
	run := baseline.Survivors{Files: map[string]int{"a/a.go": 2}}
	fail := errors.New("shard 2 of 3 is missing")
	fakeSurvivors(t, &run, &fail)
	code, _, stderr := baselineIn(t, dir, "--kind", "survivors")
	if code != 1 || !strings.Contains(stderr, "nothing is recorded: shard 2 of 3 is missing") {
		t.Errorf("%d %q", code, stderr)
	}
	fail = nil
	code, _, stderr = baselineIn(t, dir, "--kind", "survivors", "--accept-regression", "--reason", accept, "--owner", "me")
	if code != 1 || !strings.Contains(stderr, "nothing to accept") {
		t.Errorf("%d %q", code, stderr)
	}
	data, err := os.ReadFile(filepath.Join(dir, ledgerRel))
	if err != nil || string(data) != recorded {
		t.Errorf("the ledger changed: %v\n%s", err, data)
	}
}

func TestKindArguments(t *testing.T) {
	for name, args := range map[string][]string{
		"another kind":        {"--kind", "laws"},
		"kind with status":    {"--kind", "survivors", "--status"},
		"kind with rename":    {"--kind", "survivors", "--rename", "a", "b"},
		"shards with no kind": {"--mutation-shards", "d"},
	} {
		if _, err := parseBaselineArgs(args); err == nil {
			t.Errorf("%s: parsed", name)
		}
	}
	a, err := parseBaselineArgs([]string{"--init", "--kind", "survivors", "--mutation-shards", "d"})
	if err != nil || !a.init || a.kind != "survivors" || a.shards != "d" {
		t.Errorf("%+v %v", a, err)
	}
}

// tierTwoRepo is a small real module with a weak test, under hard.
func tierTwoRepo(t *testing.T, ledger string) string {
	t.Helper()
	dir := module(t, goodConfig(t))
	writeFile(t, dir, "m.go", "package app\n\n// Max returns the larger.\nfunc Max(a, b int) int {\n\tif a > b {\n\t\treturn a\n\t}\n\treturn b\n}\n")
	writeFile(t, dir, "m_test.go", "package app\n\nimport \"testing\"\n\nfunc TestMax(t *testing.T) {\n\tif Max(2, 1) != 2 || Max(1, 2) != 2 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n")
	if ledger != "" {
		writeFile(t, dir, ledgerRel, ledger)
	}
	statusGit(t, dir, "init", "-q", "-b", "main")
	statusGit(t, dir, "add", "-A")
	statusGit(t, dir, "commit", "-q", "-m", "base")
	statusGit(t, dir, "update-ref", "refs/remotes/origin/main", "main")
	return dir
}

// The default measure is the engine over the whole module, or over its shards.
func TestBaselineKindSurvivorsRunsTheTierTwoMutation(t *testing.T) {
	dir := tierTwoRepo(t, "")
	fx := newFixture()
	fx.install(t)
	fx.build = hostBuild(t, dir)
	code, stdout, stderr := baselineIn(t, dir, "--init", "--kind", "survivors")
	if code != 0 || !strings.Contains(stdout, "survivors 1 in 1 file(s)") {
		t.Fatalf("%d %q %q", code, stdout, stderr)
	}
	cfg := gate.Config{Mutation: gate.MutationConfig{Engine: "overlay"}}
	if _, err := measureSurvivors(context.Background(), &gate.Env{Dir: t.TempDir(), Config: cfg, Exec: gate.OS{}}, baseline.Build{}); err == nil {
		t.Error("measured a directory that is no repository")
	}
}

func hostBuild(t *testing.T, dir string) baseline.Build {
	t.Helper()
	b, err := gobuild.Resolve(context.Background(), dir, gobuild.Build{CGOEnabled: true})
	if err != nil {
		t.Fatal(err)
	}
	b.Tags = []string{}
	return b
}

func staleExemption() []report.Exemption {
	return []report.Exemption{{Path: "gone.go", Layer: "mutation", Reason: "stale entry for testing", Owner: "me", Expires: "2099-01-01"}}
}

// An exemption that matches nothing stops the write, as it fails the gate.
func TestTheTierTwoMeasureRefusesAStaleExemption(t *testing.T) {
	dir := tierTwoRepo(t, "")
	cfg := gate.Config{Mutation: gate.MutationConfig{Engine: "overlay"}, Exemptions: staleExemption()}
	_, err := measureSurvivors(context.Background(), &gate.Env{Dir: dir, Config: cfg, Exec: gate.OS{}}, hostBuild(t, dir))
	if err == nil || !strings.Contains(fmt.Sprint(err), "gone.go") {
		t.Errorf("err %v", err)
	}
}

// §11: survivors-due under ratchet or hard while the mutation gate is on and the
// baseline records no kind.
func TestStatusSaysWhenTheSurvivorsRecordIsDue(t *testing.T) {
	recorded := string(baseline.Marshal(mustSurvivors(t, nil)))
	plain := statusLedger()
	off := func(cfg string) string {
		return cfg + "gates:\n  mutation: {enabled: false, reason: \"the engine is not wired yet\", expires: \"2099-01-01\"}\n"
	}
	for name, c := range map[string]struct {
		cfg, ledger string
		code        int
		state       string
		tree        bool
	}{
		"ratchet without the kind":   {ratchetConfig(t), plain, 0, "survivors-due", true},
		"ratchet with the kind":      {ratchetConfig(t), recorded, 1, "present", true},
		"ratchet with mutation off":  {off(ratchetConfig(t)), plain, 1, "present", true},
		"hard with no baseline":      {goodConfig(t), "", 0, "survivors-due", false},
		"hard without the kind":      {goodConfig(t), plain, 0, "survivors-due", true},
		"hard with the kind":         {goodConfig(t), recorded, 1, "not-ratchet", false},
		"hard with mutation off":     {off(goodConfig(t)), "", 1, "not-ratchet", false},
		"hard, a ledger that is not": {goodConfig(t), "x", 2, "error", true},
	} {
		_, mod := statusRepo(t, c.cfg, "", c.ledger)
		code, got, _ := statusIn(t, mod)
		if code != c.code || got.State != c.state || got.Tree != c.tree {
			t.Errorf("%s: exit %d state %q tree %v, want %d %q %v", name, code, got.State, got.Tree, c.code, c.state, c.tree)
		}
		if (got.Build != nil) != (c.state == "survivors-due") {
			t.Errorf("%s: build %v", name, got.Build)
		}
	}
	// Under hard a baseline the base has and the tree lost is a deletion.
	root, mod := statusRepo(t, goodConfig(t), "", recorded)
	if err := os.Remove(filepath.Join(mod, ledgerRel)); err != nil {
		t.Fatal(err)
	}
	commitPR(t, root, "drop it")
	code, got, _ := statusIn(t, mod)
	wantStatus(t, code, got, 1, "deleted")
	code, got, _ = statusIn(t, mod, "--base", "nowhere")
	wantStatus(t, code, got, 2, "error")
}

func custodyEnv(dir, enforce string) *gate.Env {
	return &gate.Env{Dir: dir, Base: "origin/main", Config: gate.Config{Enforce: enforce, BaselinePath: ledgerRel}}
}

// R8, R10: custody compares the baseline with its diff base on the ledger leg.
func TestSurvivorsCustodyComparesWithTheDiffBase(t *testing.T) {
	base := mustSurvivors(t, map[string]int{"a/a.go": 1})
	raised := mustSurvivors(t, map[string]int{"a/a.go": 2})
	for name, c := range map[string]struct {
		enforce string
		tree    string
		build   string
		want    string
	}{
		"unchanged":            {"hard", string(baseline.Marshal(base)), "amd64", ""},
		"raised":               {"hard", string(baseline.Marshal(raised)), "amd64", "raised from 1 to 2"},
		"raised under ratchet": {"ratchet", string(baseline.Marshal(raised)), "amd64", ""},
		"on another leg":       {"hard", string(baseline.Marshal(raised)), "arm64", ""},
		"removed":              {"ratchet", "", "amd64", "was deleted"},
	} {
		dir := repoWith(t, goodConfig(t), string(baseline.Marshal(base)))
		statusGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
		fx := newFixture()
		fx.install(t)
		fx.build.GOARCH = c.build
		if c.tree == "" {
			if err := os.Remove(filepath.Join(dir, ledgerRel)); err != nil {
				t.Fatal(err)
			}
		} else {
			writeFile(t, dir, ledgerRel, c.tree)
		}
		got, err := survivorsCustody(context.Background(), custodyEnv(dir, c.enforce))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if (c.want == "") != (len(got) == 0) || !strings.Contains(strings.Join(got, " "), c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestSurvivorsCustodyWithNothingToCompare(t *testing.T) {
	fx := newFixture()
	fx.install(t)
	ledger := string(baseline.Marshal(mustSurvivors(t, nil)))
	ctx := context.Background()
	if got, err := survivorsCustody(ctx, &gate.Env{}); got != nil || err != nil {
		t.Errorf("no baseline path: %q %v", got, err)
	}
	// No baseline anywhere, and no diff base to read: nothing to hold.
	if got, err := survivorsCustody(ctx, custodyEnv(repoWith(t, goodConfig(t), ""), "hard")); got != nil || err != nil {
		t.Errorf("nothing: %q %v", got, err)
	}
	// A baseline whose diff base cannot be read is not judged by a guess.
	if _, err := survivorsCustody(ctx, custodyEnv(repoWith(t, goodConfig(t), ledger), "hard")); err == nil {
		t.Error("judged with no diff base")
	}
	if _, err := survivorsCustody(ctx, custodyEnv(repoWith(t, goodConfig(t), "x"), "hard")); err == nil {
		t.Error("read a file that is no ledger")
	}
	dir := repoWith(t, goodConfig(t), ledger)
	statusGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	runBuild = func(context.Context, string) (baseline.Build, error) { return baseline.Build{}, errors.New("no go") }
	if _, err := survivorsCustody(ctx, custodyEnv(dir, "hard")); err == nil || fmt.Sprint(err) != "no go" {
		t.Errorf("err %v", err)
	}
}

// The gate runs the custody: a hand-raised survivors entry fails it under hard.
func TestTheGateFailsAHandRaisedSurvivorsEntry(t *testing.T) {
	dir := tierTwoRepo(t, "")
	build := hostBuild(t, dir)
	file := func(n int) string {
		f := mustSurvivors(t, map[string]int{"m.go": n})
		f.Build = build
		return string(baseline.Marshal(f))
	}
	writeFile(t, dir, ledgerRel, file(1))
	statusGit(t, dir, "add", "-A")
	statusGit(t, dir, "commit", "-q", "-m", "record")
	statusGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	args := []string{"gate", "--only", "tests"}
	if code, stdout, stderr := gotopsEnv(t, dir, nil, args...); code != 0 {
		t.Fatalf("unchanged: %d\n%s%s", code, stdout, stderr)
	}
	writeFile(t, dir, ledgerRel, file(5))
	code, stdout, _ := gotopsEnv(t, dir, nil, args...)
	if code != 1 || !strings.Contains(stdout, "survivors: survivors entry m.go raised from 1 to 5 with no regressions record") {
		t.Errorf("%d\n%s", code, stdout)
	}
}

func TestSurvivorsAllowanceIsTheLedgerBuilds(t *testing.T) {
	recorded := mustSurvivors(t, map[string]int{"a/a.go": 2})
	recorded.SurvivorsTimedOut = []string{"k"}
	ledger := string(baseline.Marshal(recorded))
	ctx := context.Background()

	dir := repoWith(t, goodConfig(t), ledger)
	t.Chdir(dir)
	got, err := survivorsAllowance(ctx, dir, cmdBuild)
	if err != nil || !got.Recorded || got.Files["a/a.go"] != 2 || !slices.Equal(got.TimedOut, []string{"k"}) {
		t.Errorf("%+v %v", got, err)
	}
	other := cmdBuild
	other.GOARCH = "mips"
	got, err = survivorsAllowance(ctx, dir, other)
	if err != nil || got.Recorded || got.Files != nil || !strings.Contains(got.OtherBuild, "linux/amd64") {
		t.Errorf("another build: %+v %v", got, err)
	}
	for name, l := range map[string]string{"no baseline": "", "no kind": statusLedger()} {
		d := repoWith(t, goodConfig(t), l)
		if got, err := survivorsAllowance(ctx, d, cmdBuild); err != nil || got.Recorded || got.OtherBuild != "" {
			t.Errorf("%s: %+v %v", name, got, err)
		}
	}
	for name, d := range map[string]string{"not a ledger": repoWith(t, goodConfig(t), "x"), "bad config": repoWith(t, "x: [", "")} {
		if _, err := survivorsAllowance(ctx, d, cmdBuild); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestMutationShardArguments(t *testing.T) {
	for _, bad := range [][]string{nil, {"--shard", "1"}, {"--shard", "a/2"}, {"--shard", "1/b"}, {"--shard", "0/2"}, {"--shard", "3/2"}, {"--shard", "1/1", "x"}, {"--bogus"}, {"--shard", "1/99999999999999999999"}} {
		if _, _, err := parseShard(bad); err == nil {
			t.Errorf("%v parsed", bad)
		}
	}
	if i, n, err := parseShard([]string{"--shard", "2/2"}); i != 2 || n != 2 || err != nil {
		t.Errorf("%d %d %v", i, n, err)
	}
}

func TestMutationShardWritesItsResult(t *testing.T) {
	dir := tierTwoRepo(t, "")
	code, stdout, stderr := gotopsIn(t, dir, "mutation-shard", "--shard", "1/1")
	if code != 0 || !strings.Contains(stdout, ".go-tops/mutation-shard-1-of-1.json written: shard 1 of 1, 1 file(s)") {
		t.Fatalf("%d %q %q", code, stdout, stderr)
	}
	if code, _, stderr := gotopsIn(t, dir, "mutation-shard", "--shard", "9/1"); code != 2 || stderr == "" {
		t.Errorf("usage: %d %q", code, stderr)
	}
	if code, stdout, _ := gotopsIn(t, dir, "mutation-shard", "--help"); code != 0 || !strings.Contains(stdout, "usage: gotops mutation-shard") {
		t.Errorf("help: %d %q", code, stdout)
	}
	writeFile(t, dir, "m_test.go", "package app\n\nimport \"testing\"\n\nfunc TestMax(t *testing.T) { t.Fatal(\"broken\") }\n")
	if code, _, stderr := gotopsIn(t, dir, "mutation-shard", "--shard", "1/1"); code != 1 || stderr == "" {
		t.Errorf("red tests: %d %q", code, stderr)
	}
	writeFile(t, dir, "m_test.go", "package app\n")
	if err := os.RemoveAll(filepath.Join(dir, ".go-tops")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, ".go-tops", "a file")
	if code, _, stderr := gotopsIn(t, dir, "mutation-shard", "--shard", "1/1"); code != 3 || stderr == "" {
		t.Errorf("cannot write: %d %q", code, stderr)
	}
	bad := repoWith(t, "nonsense: [", "")
	if code, _, stderr := gotopsIn(t, bad, "mutation-shard", "--shard", "1/1"); code != 2 || stderr == "" {
		t.Errorf("bad config: %d %q", code, stderr)
	}
}

func TestTheBaselinePathReachesTheRunner(t *testing.T) {
	dir := repoWith(t, goodConfig(t), "")
	cfg, err := loadGateConfig(context.Background(), dir)
	if err != nil || cfg.BaselinePath != ".go-tops/baseline.json" {
		t.Errorf("default: %q %v", cfg.BaselinePath, err)
	}
	dir = repoWith(t, goodConfig(t)+"baseline: debt/ledger.json\n", "")
	if cfg, err := loadGateConfig(context.Background(), dir); err != nil || cfg.BaselinePath != "debt/ledger.json" {
		t.Errorf("named: %q %v", cfg.BaselinePath, err)
	}
}
