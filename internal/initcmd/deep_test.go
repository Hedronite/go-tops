package initcmd

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// The drop-in's second workflow, the deep job (GO_TOPS.md §11): each step's own
// script is run here under bash, with a fake gh and a fake go.

type deepJob struct {
	Needs    any    `yaml:"needs"`
	If       string `yaml:"if"`
	Timeout  int    `yaml:"timeout-minutes"`
	Steps    []step `yaml:"steps"`
	Strategy struct {
		Matrix map[string][]any `yaml:"matrix"`
	} `yaml:"strategy"`
}

type deepWorkflow struct {
	On          map[string]any     `yaml:"on"`
	Permissions map[string]string  `yaml:"permissions"`
	Jobs        map[string]deepJob `yaml:"jobs"`
}

func parseDeep(t *testing.T, text string) deepWorkflow {
	t.Helper()
	var wf deepWorkflow
	if err := yaml.Unmarshal([]byte(text), &wf); err != nil {
		t.Fatal(err)
	}
	return wf
}

func dropInDeep(t *testing.T) (deepWorkflow, string) {
	t.Helper()
	dir := newModule(t, "github.com/acme/demo", "1.26")
	if code, _, errs := run(opts(dir, "binary-cli")); code != ExitOK {
		t.Fatal(errs)
	}
	text := read(t, dir, ".github/workflows/go-tops-deep.yml")
	return parseDeep(t, text), text
}

func deepStep(t *testing.T, wf deepWorkflow, job, name string) step {
	t.Helper()
	for _, s := range wf.Jobs[job].Steps {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("job %s has no step %q", job, name)
	return step{}
}

// §11, R9 F3 and R17 N1: a schedule, a dispatch and the pull request that records
// the survivors kind, read-only
// permissions, pinned actions, a stated limit on every job, the shard form,
// tests only on native runners and the other two platforms compiled only.
func TestTheDeepWorkflowIsTheDropInOfSection11(t *testing.T) {
	wf, text := dropInDeep(t)
	var triggers []string
	for k := range wf.On {
		triggers = append(triggers, k)
	}
	slices.Sort(triggers)
	if !slices.Equal(triggers, []string{"pull_request", "schedule", "workflow_dispatch"}) {
		t.Errorf("triggers %v", triggers)
	}
	want := map[string]string{"contents": "read", "actions": "read", "pull-requests": "read"}
	if len(wf.Permissions) != len(want) {
		t.Errorf("permissions %v", wf.Permissions)
	}
	for k, v := range want {
		if wf.Permissions[k] != v {
			t.Errorf("permission %s = %q, want %q", k, wf.Permissions[k], v)
		}
	}
	pin := regexp.MustCompile(`^[^@\s]+@[0-9a-f]{40}$`)
	for name, j := range wf.Jobs {
		if j.Timeout < 1 || j.Timeout > 360 {
			t.Errorf("job %s: timeout-minutes %d", name, j.Timeout)
		}
		for _, s := range j.Steps {
			if s.Uses != "" && !pin.MatchString(s.Uses) {
				t.Errorf("job %s: %q is not pinned by a commit SHA", name, s.Uses)
			}
			if strings.Contains(s.Run, "${{ inputs.") || strings.Contains(s.Run, "${{ github.ref") {
				t.Errorf("job %s step %q splices an input into its script", name, s.Name)
			}
		}
	}
	for _, name := range []string{"mutation", "gate", "survivors"} {
		if wf.Jobs[name].Timeout != 360 {
			t.Errorf("job %s: %d minutes, want the hosted limit, which covers the stress -timeout", name, wf.Jobs[name].Timeout)
		}
	}
	for _, wanted := range []string{
		"gotops mutation-shard --shard ${{ matrix.shard }}/${{ strategy.job-total }}",
		"args=(--max-tier 2 --mutation-shards .go-tops/shards)",
		"os: [ubuntu-latest, macos-latest]",
		"run: go test ./...",
		"linux/arm64 darwin/amd64",
		"go test -c -o /dev/null ./...",
		`CGO_ENABLED: "0"`,
	} {
		if !strings.Contains(text, wanted) {
			t.Errorf("the deep workflow lacks %q", wanted)
		}
	}
	if got := wf.Jobs["gate"].If; got != "needs.plan.outputs.mode == 'gate'" {
		t.Errorf("gate if %q", got)
	}
}

// fakeBin is a directory of fake programs, each a bash script.
func fakeBin(t *testing.T, scripts map[string]string) string {
	t.Helper()
	bin := t.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/bash\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return bin
}

// bashStep runs a step's script as the runner does and returns its exit code,
// its output and what it wrote to GITHUB_OUTPUT.
func bashStep(t *testing.T, dir, bin, script string, env ...string) (int, string, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "output")
	cmd := exec.CommandContext(context.Background(), "bash", "-e", "-c", script)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "GITHUB_OUTPUT="+out)
	cmd.Env = append(cmd.Env, env...)
	text, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		code = cmd.ProcessState.ExitCode()
	}
	written, err := os.ReadFile(out)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return code, string(text), string(written)
}

const labeled = `echo "protocol-change"`

func TestTheDeepModeStepRefusesAWriteItMayNotMake(t *testing.T) {
	wf, _ := dropInDeep(t)
	script := deepStep(t, wf, "plan", "what this run does").Run
	for name, c := range map[string]struct {
		mode, reason, owner, branch, gh string
		code                            int
		out                             string
	}{
		"a schedule":             {branch: "main", out: "mode=gate\n"},
		"a gate dispatch":        {mode: "gate", branch: "main", out: "mode=gate\n"},
		"lower on a branch":      {mode: "lower", branch: "fix", out: "mode=lower\n"},
		"lower on main":          {mode: "lower", branch: "main", code: 1},
		"raise":                  {mode: "raise", reason: "three whole words", owner: "me", branch: "fix", gh: labeled, out: "mode=raise\n"},
		"raise with no reason":   {mode: "raise", owner: "me", branch: "fix", gh: labeled, code: 1},
		"raise with no owner":    {mode: "raise", reason: "three whole words", branch: "fix", gh: labeled, code: 1},
		"raise with no label":    {mode: "raise", reason: "r r r", owner: "me", branch: "fix", gh: `echo "other-label"`, code: 1},
		"raise, lookup fails":    {mode: "raise", reason: "r r r", owner: "me", branch: "fix", gh: "exit 1", code: 1},
		"an unknown mode":        {mode: "erase", branch: "fix", code: 1},
		"a reason with a script": {mode: "raise", reason: `"$(touch spliced)" two three`, owner: "me", branch: "fix", gh: labeled, out: "mode=raise\n"},
	} {
		dir := t.TempDir()
		bin := fakeBin(t, map[string]string{"gh": c.gh})
		code, text, out := bashStep(t, dir, bin, script, "EVENT=workflow_dispatch", "LABELS=null", "INPUT_SURVIVORS="+c.mode, "INPUT_REASON="+c.reason, "INPUT_OWNER="+c.owner, "BRANCH="+c.branch, "DEFAULT_BRANCH=main")
		if code != c.code || out != c.out {
			t.Errorf("%s: exit %d output %q, want %d %q\n%s", name, code, out, c.code, c.out, text)
		}
		if _, err := os.Stat(filepath.Join(dir, "spliced")); err == nil {
			t.Errorf("%s: the reason was run as a script", name)
		}
	}
}

// R10: a run that does no tier 2 work while the record is due is not green, and
// neither is one that cannot tell.
func TestTheDeepStatusStepFailsWhileTheRecordIsDue(t *testing.T) {
	wf, _ := dropInDeep(t)
	script := deepStep(t, wf, "plan", "is a survivors record due (baseline --status)").Run
	for name, c := range map[string]struct {
		line string
		exit string
		code int
		out  string
	}{
		"recorded under ratchet": {line: `{"state":"present","path":"x/b.json"}`, exit: "1", out: "path=x/b.json\n"},
		"mutation off or hard":   {line: `{"state":"not-ratchet"}`, exit: "1", out: "path=.go-tops/baseline.json\n"},
		"due":                    {line: `{"state":"survivors-due"}`, exit: "0", code: 1},
		"no first ledger":        {line: `{"state":"first-ledger-due"}`, exit: "0", code: 1},
		"law rows due":           {line: `{"state":"law-rows-due","laws":["G-42"]}`, exit: "0", code: 1},
		"deleted":                {line: `{"state":"deleted"}`, exit: "1", code: 1},
		"cannot tell":            {line: `{"state":"error"}`, exit: "2", code: 1},
		"no line":                {line: "", exit: "1", code: 1},
		"present with exit 0":    {line: `{"state":"present"}`, exit: "0", code: 1},
	} {
		bin := fakeBin(t, map[string]string{"go": "echo '" + c.line + "'\nexit " + c.exit})
		code, text, out := bashStep(t, t.TempDir(), bin, script)
		if code != c.code || out != c.out {
			t.Errorf("%s: exit %d output %q, want %d %q\n%s", name, code, out, c.code, c.out, text)
		}
		if name == "due" && (!strings.Contains(text, "does no tier 2 work and fails") || !strings.Contains(text, "labeled protocol-change")) {
			t.Errorf("due: %s", text)
		}
		if name == "law rows due" && !strings.Contains(text, "go-tops.yml records the rows") {
			t.Errorf("law rows due: %s", text)
		}
	}
}

// history is a repository with a commit before the record and one that holds it,
// and returns their SHAs.
func history(t *testing.T) (dir, before, recorded string) {
	t.Helper()
	dir = t.TempDir()
	git := func(args ...string) string {
		cmd := exec.CommandContext(context.Background(), "git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	commit := func(content string) string {
		write(t, dir, ".go-tops/baseline.json", content)
		git("add", "-A")
		git("-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", content)
		return git("rev-parse", "HEAD")
	}
	git("init", "-q")
	before = commit(`{"ledger": {}}`)
	recorded = commit(`{"ledger": {"survivors": {}}}`)
	return dir, before, recorded
}

// R9 F1, R10: provisional until a run on main passed at a commit that holds the
// kind; a lookup that fails fails the run.
func TestTheDeepRecordIsProvisionalUntilARunPassedAtIt(t *testing.T) {
	wf, _ := dropInDeep(t)
	script := deepStep(t, wf, "plan", "is the survivors record provisional").Run
	dir, before, recorded := history(t)
	for name, c := range map[string]struct {
		gh   string
		code int
		out  string
	}{
		"no passed run":                 {gh: "true", out: "first=true\n"},
		"passed before the record only": {gh: "echo " + before, out: "first=true\n"},
		"passed at the record":          {gh: "echo " + recorded + "; echo " + before, out: "first=false\n"},
		"the lookup fails":              {gh: "exit 1", code: 1},
		"a run at an unknown commit":    {gh: "echo 0123456789012345678901234567890123456789", code: 1},
	} {
		code, text, out := bashStep(t, dir, fakeBin(t, map[string]string{"gh": c.gh}), script, "BASELINE=.go-tops/baseline.json", "GH_REPO=a/b")
		if c.code != 0 {
			if code == 0 || out != "" {
				t.Errorf("%s: exit %d output %q, want a failure", name, code, out)
			}
			continue
		}
		if code != 0 || out != c.out {
			t.Errorf("%s: exit %d output %q, want %q\n%s", name, code, out, c.out, text)
		}
	}
	// A repository whose HEAD holds no record, such as one with mutation off,
	// has nothing provisional to check.
	write(t, dir, ".go-tops/other.json", `{"ledger": {}}`)
	cmd := exec.CommandContext(context.Background(), "git", "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-a", "--allow-empty", "-m", "x")
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	code, text, out := bashStep(t, dir, fakeBin(t, map[string]string{"gh": "exit 1"}), script, "BASELINE=.go-tops/absent.json", "GH_REPO=a/b")
	if code != 0 || out != "first=false\n" {
		t.Errorf("no record at HEAD: exit %d output %q\n%s", code, out, text)
	}
}

// recording is a fake go that writes its arguments, one per line.
const recording = `printf '%s\n' "$@" >> "$ARGS"`

func recordedArgs(t *testing.T, script string, env ...string) (int, string) {
	t.Helper()
	args := filepath.Join(t.TempDir(), "args")
	code, _, _ := bashStep(t, t.TempDir(), fakeBin(t, map[string]string{"go": recording}), script, append(env, "ARGS="+args)...)
	data, err := os.ReadFile(args)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return code, strings.Join(strings.Split(strings.TrimSpace(string(data)), "\n"), " ")
}

func TestTheDeepGateReadsTheShardsAndChecksAProvisionalRecord(t *testing.T) {
	wf, _ := dropInDeep(t)
	script := deepStep(t, wf, "gate", "gate --max-tier 2").Run
	base := "tool -modfile=tools/go.mod gotops gate --max-tier 2 --mutation-shards .go-tops/shards"
	for first, want := range map[string]string{"false": base, "true": base + " --first-record survivors"} {
		if code, got := recordedArgs(t, script, "FIRST="+first); code != 0 || got != want {
			t.Errorf("first=%s: exit %d args %q, want %q", first, code, got, want)
		}
	}
	if code, got := recordedArgs(t, script, "FIRST="); code == 0 || got != "" {
		t.Errorf("no answer from the plan: exit %d ran %q", code, got)
	}
}

func TestTheDeepWriteRunsTheAskedWrite(t *testing.T) {
	wf, _ := dropInDeep(t)
	script := deepStep(t, wf, "survivors", "baseline --kind survivors").Run
	base := "tool -modfile=tools/go.mod gotops baseline --kind survivors --mutation-shards .go-tops/shards"
	if code, got := recordedArgs(t, script, "MODE=lower", "INPUT_REASON=", "INPUT_OWNER="); code != 0 || got != base {
		t.Errorf("lower: exit %d args %q", code, got)
	}
	if code, got := recordedArgs(t, script, "MODE=record", "INPUT_REASON=", "INPUT_OWNER="); code != 0 || got != base+" --init" {
		t.Errorf("record: exit %d args %q", code, got)
	}
	if code, got := recordedArgs(t, script, "MODE=none", "INPUT_REASON=", "INPUT_OWNER="); code == 0 || got != "" {
		t.Errorf("no write mode: exit %d ran %q", code, got)
	}
	code, got := recordedArgs(t, script, "MODE=raise", "INPUT_REASON=one two three", "INPUT_OWNER=me")
	if want := base + " --accept-regression --reason one two three --owner me"; code != 0 || got != want {
		t.Errorf("raise: exit %d args %q, want %q", code, got, want)
	}
}

func TestTheDeepJudgeReadsTheReport(t *testing.T) {
	wf, _ := dropInDeep(t)
	script := deepStep(t, wf, "gate", "judge the deep gate").Run
	report := func(outcome string, enforced bool, ran int, enforce, ratchet string) string {
		e := "false"
		if enforced {
			e = "true"
		}
		return `{"summary":{"outcome":"` + outcome + `","enforced":` + e + `},"layer_counts":{"ran":` + strconv.Itoa(ran) + `,"enabled_in_range":6},"enforce":"` + enforce + `","ratchet":{"outcome":"` + ratchet + `"}}`
	}
	for name, c := range map[string]struct {
		report string
		pass   bool
	}{
		"a pass":              {report("pass", true, 6, "hard", ""), true},
		"a ratchet pass":      {report("pass", true, 6, "ratchet", "pass"), true},
		"a fail":              {report("fail", true, 6, "hard", ""), false},
		"advisory":            {report("pass", false, 6, "advisory", ""), false},
		"a layer did not run": {report("pass", true, 5, "hard", ""), false},
		"ratchet skipped":     {report("pass", true, 6, "ratchet", "skip"), false},
		"not a report":        {"{", false},
		"no report at all":    {"", false},
	} {
		dir := t.TempDir()
		if c.report != "" {
			write(t, dir, ".go-tops/report.json", c.report)
		}
		code, text, _ := bashStep(t, dir, t.TempDir(), script)
		if (code == 0) != c.pass {
			t.Errorf("%s: exit %d, want pass %v\n%s", name, code, c.pass, text)
		}
	}
}

// §11, R10: the tier 1 workflow runs its gate legs as usual while only the
// survivors kind is due; the deep workflow is the one that waits for it.
func TestTheGateWorkflowProceedsWhileOnlySurvivorsAreDue(t *testing.T) {
	dir := newModule(t, "github.com/acme/demo", "1.26")
	if code, _, errs := run(opts(dir, "binary-cli")); code != ExitOK {
		t.Fatal(errs)
	}
	steps := workflowSteps(t, dir)
	i := indexOf2(steps, func(s step) bool { return s.ID == "status" })
	bin := fakeBin(t, map[string]string{"go": `echo '{"state":"survivors-due"}'`})
	code, text, out := bashStep(t, dir, bin, steps[i].Run)
	if code != 0 || !strings.Contains(out, "action=proceed\n") {
		t.Errorf("exit %d output %q\n%s", code, out, text)
	}
	if co := read(t, dir, ".github/CODEOWNERS"); !strings.Contains(co, "/.github/workflows/go-tops-deep.yml @acme") {
		t.Errorf("CODEOWNERS does not own the deep workflow:\n%s", co)
	}
}

// R13: init pins benchstat and names the saved fuzz and benchmark output.
func TestInitPinsBenchstatAndIgnoresTierTwoOutput(t *testing.T) {
	dir := newModule(t, "github.com/acme/demo", "1.26")
	if code, _, errs := run(opts(dir, "binary-cli")); code != ExitOK {
		t.Fatal(errs)
	}
	mod := read(t, dir, "tools/go.mod")
	for _, want := range []string{"\tgolang.org/x/perf/cmd/benchstat\n", "golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c"} {
		if !strings.Contains(mod, want) {
			t.Errorf("tools/go.mod lacks %q:\n%s", want, mod)
		}
	}
	ignore := read(t, dir, ".gitignore")
	for _, want := range []string{"\n.go-tops/fuzz/\n", "\n.go-tops/bench.out\n"} {
		if !strings.Contains(ignore, want) {
			t.Errorf(".gitignore lacks %q:\n%s", want, ignore)
		}
	}
}
