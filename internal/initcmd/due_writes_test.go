package initcmd

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// The writes a pull request labeled protocol-change carries (GO_TOPS.md section
// 11): the rows of newly judged laws on the ubuntu leg of go-tops.yml, and the
// first survivors record in go-tops-deep.yml. Each step's own script runs here
// under bash with a fake go; a round trip with the real gotops is under
// -tags bootstrap.

const (
	lawWrite    = "write the newly judged law rows"
	lawUpload   = "upload the law rows"
	lawNotice   = "law rows are due, and the ubuntu leg writes them"
	lawNotDone  = "the law rows are written, not committed"
	labeledJSON = `["bug","protocol-change"]`
)

func dropIn(t *testing.T) string {
	t.Helper()
	dir := newModule(t, "github.com/acme/demo", "1.26")
	if code, _, errs := run(opts(dir, "binary-cli")); code != ExitOK {
		t.Fatal(errs)
	}
	return dir
}

// Adding the label has to start a run, in both workflows.
func TestBothWorkflowsRunWhenALabelChanges(t *testing.T) {
	dir := dropIn(t)
	want := []string{"opened", "synchronize", "reopened", "labeled", "unlabeled"}
	for _, name := range []string{"go-tops.yml", "go-tops-deep.yml"} {
		var wf struct {
			On map[string]struct {
				Types []string `yaml:"types"`
			} `yaml:"on"`
		}
		var loose struct {
			On map[string]any `yaml:"on"`
		}
		text := read(t, dir, ".github/workflows/"+name)
		if err := yaml.Unmarshal([]byte(text), &loose); err != nil {
			t.Fatal(err)
		}
		node, err := yaml.Marshal(map[string]any{"on": map[string]any{"pull_request": loose.On["pull_request"]}})
		if err != nil {
			t.Fatal(err)
		}
		if err := yaml.Unmarshal(node, &wf); err != nil {
			t.Fatal(err)
		}
		if got := wf.On["pull_request"].Types; !slices.Equal(got, want) {
			t.Errorf("%s: pull_request types %v, want %v", name, got, want)
		}
		if !strings.Contains(text, "pull-requests: read") {
			t.Errorf("%s reads the label without pull-requests: read", name)
		}
	}
}

func TestLawRowStepsFollowTheStatus(t *testing.T) {
	steps := workflowSteps(t, dropIn(t))
	names := []string{lawWrite, lawUpload, lawNotice, lawNotDone, "could not tell", "judge the gate", "write the first ledger", "upload the first ledger"}
	for _, c := range []struct {
		name       string
		event, leg string
		action     string
		want       []string
		gateRuns   bool
	}{
		{"the ubuntu leg writes the rows", "pull_request", "ubuntu", "laws", []string{lawWrite, lawUpload, lawNotDone}, false},
		{"the macOS leg runs no gate meanwhile", "pull_request", "macos", "laws", []string{lawNotice}, false},
		{"the floor leg has no gate", "pull_request", "floor", "laws", nil, false},
		{"nothing is due", "pull_request", "ubuntu", "proceed", []string{"judge the gate"}, true},
		{"a push writes nothing", "push", "ubuntu", "", []string{"judge the gate"}, true},
	} {
		ctx := map[string]string{"matrix.leg": c.leg, "github.event_name": c.event, "steps.status.outputs.action": c.action}
		for name, got := range ran(t, steps, ctx, names...) {
			if want := slices.Contains(c.want, name); got != want {
				t.Errorf("%s: step %q runs = %v, want %v", c.name, name, got, want)
			}
		}
		gate := steps[indexOf2(steps, func(s step) bool { return s.ID == "gate" })]
		if got := ifRunsCtx(t, gate.If, ctx); got != c.gateRuns {
			t.Errorf("%s: the gate runs = %v, want %v", c.name, got, c.gateRuns)
		}
	}
	u := stepNamed(t, steps, lawUpload)
	if u.With["name"] != "go-tops-baseline" || u.With["path"] != ".go-tops/baseline.json" || u.With["include-hidden-files"] != true || u.With["if-no-files-found"] != "error" {
		t.Errorf("the upload must carry the ledger as go-tops-baseline: %v", u.With)
	}
	w := stepNamed(t, steps, lawWrite)
	if w.Env["LABELS"] != "${{ toJson(github.event.pull_request.labels.*.name) }}" || w.Env["PR_TITLE"] != "${{ github.event.pull_request.title }}" || w.Env["GOTOOLCHAIN"] != "local" {
		t.Errorf("the labels and the title reach the step through its environment: %v", w.Env)
	}
}

// lawStep runs the law-row write of the drop-in in dir with a fake go that
// records its arguments one per line.
func lawStep(t *testing.T, dir, labels, title, goExit string) (code int, text string, args []string) {
	t.Helper()
	needTools(t)
	w := stepNamed(t, workflowSteps(t, dir), lawWrite)
	record := filepath.Join(t.TempDir(), "args")
	bin := fakeBin(t, map[string]string{"go": recording + "\nexit " + goExit})
	code, text, _ = bashStep(t, dir, bin, w.Run, "LABELS="+labels, "PR_TITLE="+title, "ARGS="+record)
	data, err := os.ReadFile(record)
	if err != nil {
		if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return code, text, nil
	}
	return code, text, strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// The title and the owner reach the command as one argument each, whatever they
// hold.
func TestLawRowWriteTakesTheTitleAndTheCodeownersOwner(t *testing.T) {
	dir := dropIn(t)
	title := `chore: pin "$(touch spliced)" for the leak law`
	code, text, args := lawStep(t, dir, labeledJSON, title, "0")
	want := []string{"tool", "-modfile=tools/go.mod", "gotops", "baseline", "--accept-regression", "--new-laws", "--reason", title, "--owner", "@acme"}
	if code != 0 || !slices.Equal(args, want) {
		t.Errorf("exit %d args %q, want %q\n%s", code, args, want, text)
	}
	if _, err := os.Stat(filepath.Join(dir, "spliced")); err == nil {
		t.Error("the title was run as a script")
	}
	// The last line for the ledger wins, as GitHub reads the file.
	write(t, dir, ".github/CODEOWNERS", "/.go-tops/ @old\n.go-tops/ @acme/gate @second\n/tools/ @other\n")
	if code, text, args := lawStep(t, dir, labeledJSON, title, "0"); code != 0 || args[len(args)-1] != "@acme/gate" {
		t.Errorf("exit %d owner %q\n%s", code, args, text)
	}
}

// Without the label the leg fails naming it and writes nothing; so it does
// without an owner, and a refused write is not a green step.
func TestLawRowWriteRefuses(t *testing.T) {
	dir := dropIn(t)
	for name, labels := range map[string]string{"no label": `[]`, "another label": `["bug","protocol-changes"]`, "no list": `null`} {
		code, text, args := lawStep(t, dir, labels, "one two three", "0")
		if code == 0 || args != nil || !strings.Contains(text, "::error::") || !strings.Contains(text, "label this pull request protocol-change") {
			t.Errorf("%s: exit %d ran %q\n%s", name, code, args, text)
		}
	}
	if code, text, args := lawStep(t, dir, labeledJSON, "pin", "2"); code == 0 || args == nil || !strings.Contains(text, "title, of three words or more") {
		t.Errorf("a refused write: exit %d ran %q\n%s", code, args, text)
	}
	write(t, dir, ".github/CODEOWNERS", "/tools/ @acme\n")
	if code, text, args := lawStep(t, dir, labeledJSON, "one two three", "0"); code == 0 || args != nil || !strings.Contains(text, "names no owner for /.go-tops/") {
		t.Errorf("no owner: exit %d ran %q\n%s", code, args, text)
	}
}

// R17 N1: a pull request records the survivors kind when it is due and labeled,
// refuses unlabeled naming the label, and otherwise does nothing.
func TestTheDeepPlanOfAPullRequest(t *testing.T) {
	needTools(t)
	wf, _ := dropInDeep(t)
	script := deepStep(t, wf, "plan", "what this run does").Run
	for name, c := range map[string]struct {
		line, exit, labels string
		code               int
		out, text          string
	}{
		"due and labeled":        {line: `{"state":"survivors-due"}`, exit: "0", labels: labeledJSON, out: "mode=record\n"},
		"due, unlabeled":         {line: `{"state":"survivors-due"}`, exit: "0", labels: `["bug"]`, code: 1, text: "label this pull request protocol-change"},
		"recorded":               {line: `{"state":"present"}`, exit: "1", labels: labeledJSON, out: "mode=none\n"},
		"hard, nothing due":      {line: `{"state":"not-ratchet"}`, exit: "1", labels: `[]`, out: "mode=none\n"},
		"the first ledger first": {line: `{"state":"first-ledger-due"}`, exit: "0", labels: `[]`, out: "mode=none\n", text: "go-tops.yml writes the ledger first (first-ledger-due)"},
		"law rows first":         {line: `{"state":"law-rows-due"}`, exit: "0", labels: labeledJSON, out: "mode=none\n", text: "go-tops.yml writes the ledger first (law-rows-due)"},
		"deleted":                {line: `{"state":"deleted"}`, exit: "1", labels: labeledJSON, code: 1},
		"cannot tell":            {line: `{"state":"error"}`, exit: "2", labels: labeledJSON, code: 1, text: "with the state 'error'"},
		"a disagreeing pair":     {line: `{"state":"survivors-due"}`, exit: "1", labels: labeledJSON, code: 1},
		"no line":                {line: "", exit: "1", labels: labeledJSON, code: 1},
	} {
		bin := fakeBin(t, map[string]string{"go": "echo '" + c.line + "'\nexit " + c.exit})
		code, text, out := bashStep(t, t.TempDir(), bin, script, "EVENT=pull_request", "LABELS="+c.labels, "INPUT_SURVIVORS=", "INPUT_REASON=", "INPUT_OWNER=", "BRANCH=7/merge")
		if code != c.code || out != c.out || !strings.Contains(text, c.text) {
			t.Errorf("%s: exit %d output %q, want %d %q with %q\n%s", name, code, out, c.code, c.out, c.text, text)
		}
	}
	for job, want := range map[string]string{
		"mutation":  "needs.plan.outputs.mode != 'none'",
		"gate":      "needs.plan.outputs.mode == 'gate'",
		"platforms": "needs.plan.outputs.mode == 'gate'",
		"cross":     "needs.plan.outputs.mode == 'gate'",
		"survivors": "needs.plan.outputs.mode == 'record' || needs.plan.outputs.mode == 'lower' || needs.plan.outputs.mode == 'raise'",
	} {
		if got := wf.Jobs[job].If; got != want {
			t.Errorf("job %s if %q, want %q", job, got, want)
		}
	}
	record := deepStep(t, wf, "survivors", "the record is written, not committed")
	if record.If != "needs.plan.outputs.mode == 'record'" {
		t.Errorf("if %q", record.If)
	}
	code, text, _ := bashStep(t, t.TempDir(), fakeBin(t, nil), record.Run)
	if code == 0 || !strings.Contains(text, "commit .go-tops/baseline.json unchanged") {
		t.Errorf("exit %d\n%s", code, text)
	}
}

// R17 N2: the record is checked again after a write that raises it, a re-recording
// included, not after one that only lowers; and only a scheduled or dispatched run of
// the default branch counts as having checked it.
func TestARaisedSurvivorsRecordIsProvisionalAgain(t *testing.T) {
	needTools(t)
	wf, _ := dropInDeep(t)
	provisionalAgain(t, deepStep(t, wf, "plan", "is the survivors record provisional").Run)
}

// M6c-R19: the kit's own workflow looks the record up the same way.
func TestTheKitChecksARaisedSurvivorsRecordAgain(t *testing.T) {
	needTools(t)
	wf, _ := kitDeep(t)
	provisionalAgain(t, deepStep(t, wf, "plan", "is the survivors record provisional").Run)
}

// provisionalAgain runs a workflow's provisional step over a run that passed at
// one record and a HEAD that holds another.
func provisionalAgain(t *testing.T, script string) {
	t.Helper()
	record := func(entries, records string) string {
		return `{"ledger": {"survivors": ` + entries + `}, "regressions": [` + records + `], "survivors_timed_out": []}`
	}
	raise := `{"kind":"survivors","key":"a.go","from":2,"to":4,"reason":"one two three","owner":"me"}`
	paid := strings.Replace(raise, `"to":4`, `"to":3`, 1)
	other := strings.Replace(raise, "one two three", "four five six", 1)
	for name, c := range map[string]struct {
		passed, head string // the record at the commit a run passed at, and at HEAD
		event        string
		first        string
	}{
		"unchanged":                  {record(`{"a.go":2}`, ""), record(`{"a.go":2}`, ""), "schedule", "false"},
		"only lowered":               {record(`{"a.go":2,"b.go":1}`, ""), record(`{"a.go":1}`, ""), "schedule", "false"},
		"emptied":                    {record(`{"a.go":2}`, ""), record(`{}`, ""), "workflow_dispatch", "false"},
		"raised":                     {record(`{"a.go":2}`, ""), record(`{"a.go":4}`, raise), "schedule", "true"},
		"a file added":               {record(`{"a.go":2}`, ""), record(`{"a.go":2,"b.go":1}`, ""), "schedule", "true"},
		"raised after a lower":       {record(`{"a.go":5}`, ""), record(`{"a.go":4}`, raise), "schedule", "true"},
		"raised anew":                {record(`{"a.go":4}`, raise), record(`{"a.go":4}`, other), "schedule", "true"},
		"a checked raise, then paid": {record(`{"a.go":4}`, raise), record(`{"a.go":3}`, paid), "schedule", "false"},
		"a pull request run passed":  {record(`{"a.go":2}`, ""), record(`{"a.go":2}`, ""), "pull_request", "true"},
	} {
		dir := t.TempDir()
		git := func(args ...string) string {
			cmd := exec.CommandContext(context.Background(), "git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
			return strings.TrimSpace(string(out))
		}
		git("init", "-q")
		write(t, dir, ".go-tops/baseline.json", c.passed)
		git("add", "-A")
		git("commit", "-q", "-m", "passed")
		passed := git("rev-parse", "HEAD")
		write(t, dir, ".go-tops/baseline.json", c.head)
		git("commit", "-q", "-a", "--allow-empty", "-m", "head")
		// The fake gh applies the step's own --jq filter to a list of runs.
		runs := filepath.Join(t.TempDir(), "runs.json")
		write(t, filepath.Dir(runs), "runs.json", `{"workflow_runs":[{"event":"`+c.event+`","head_sha":"`+passed+`"}]}`)
		bin := fakeBin(t, map[string]string{"gh": `jq -r "$4" "$RUNS"`})
		code, text, out := bashStep(t, dir, bin, script, "BASELINE=.go-tops/baseline.json", "GH_REPO=a/b", "RUNS="+runs)
		if code != 0 || out != "first="+c.first+"\n" {
			t.Errorf("%s: exit %d output %q, want first=%s\n%s", name, code, out, c.first, text)
		}
	}
}

// R17 N4: a shard with the mutation gate off writes no result and uploads none.
func TestTheShardJobUploadsOnlyAWrittenResult(t *testing.T) {
	needTools(t)
	wf, _ := dropInDeep(t)
	run := deepStep(t, wf, "mutation", "run this shard of the mutation")
	script := strings.NewReplacer("${{ matrix.shard }}", "1", "${{ strategy.job-total }}", "1").Replace(run.Run)
	for name, c := range map[string]struct {
		goScript string
		code     int
		out      string
	}{
		"skipped": {goScript: `echo "shard 1 of 1 skipped: the mutation gate is off: not wired"`, out: "written=false\n"},
		"ran":     {goScript: `mkdir -p .go-tops && echo '{}' > .go-tops/mutation-shard-1-of-1.json`, out: "written=true\n"},
		"failed":  {goScript: "exit 1", code: 1},
	} {
		code, text, out := bashStep(t, t.TempDir(), fakeBin(t, map[string]string{"go": c.goScript}), script)
		if code != c.code || out != c.out {
			t.Errorf("%s: exit %d output %q, want %d %q\n%s", name, code, out, c.code, c.out, text)
		}
	}
	for _, s := range wf.Jobs["mutation"].Steps {
		if strings.HasPrefix(s.Uses, "actions/upload-artifact@") && s.If != "steps.shard.outputs.written == 'true'" {
			t.Errorf("the shard upload runs if %q", s.If)
		}
	}
	if run.ID != "shard" {
		t.Errorf("step id %q", run.ID)
	}
}
