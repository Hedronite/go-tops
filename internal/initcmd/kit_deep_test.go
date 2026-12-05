package initcmd

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The kit's own deep workflow (GO_TOPS.md §11): the drop-in's shape on the
// checkout's gotops, plus the pull request run that records the kit's first
// survivors on its ledger build.

func kitDeep(t *testing.T) (deepWorkflow, string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "go-tops-deep.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return parseDeep(t, string(data)), string(data)
}

func TestTheKitDeepWorkflowIsPinnedAndReadOnly(t *testing.T) {
	wf, text := kitDeep(t)
	for _, trigger := range []string{"schedule", "workflow_dispatch", "pull_request"} {
		if _, ok := wf.On[trigger]; !ok {
			t.Errorf("no %s trigger", trigger)
		}
	}
	if len(wf.Permissions) != 3 || wf.Permissions["contents"] != "read" || wf.Permissions["actions"] != "read" || wf.Permissions["pull-requests"] != "read" {
		t.Errorf("permissions %v", wf.Permissions)
	}
	pin := regexp.MustCompile(`^[^@\s]+@[0-9a-f]{40}$`)
	for name, j := range wf.Jobs {
		if j.Timeout < 1 || j.Timeout > 360 {
			t.Errorf("job %s: timeout-minutes %d", name, j.Timeout)
		}
		for _, s := range j.Steps {
			if s.Uses != "" && !pin.MatchString(s.Uses) {
				t.Errorf("job %s: %q is not pinned", name, s.Uses)
			}
			if strings.Contains(s.Run, "${{") && !strings.Contains(s.Run, "${{ matrix.shard }}/${{ strategy.job-total }}") {
				t.Errorf("job %s step %q splices an expression into its script", name, s.Name)
			}
		}
	}
	if got := len(wf.Jobs["mutation"].Strategy.Matrix["shard"]); got != 12 {
		t.Errorf("%d shards", got)
	}
	for _, want := range []string{
		"go run ./cmd/gotops mutation-shard --shard", "os: [ubuntu-latest, macos-latest]",
		"linux/arm64 darwin/amd64", "go test -c -o /dev/null ./...", "pull_request:\n    types: [opened, synchronize, reopened, labeled, unlabeled]",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("lacks %q", want)
		}
	}
}

// statusGo is a fake go whose `run ./cmd/gotops baseline --status` prints a
// state; go run exits 1 for any failure of the program.
func statusGo(state, exit string) string {
	return `echo '{"state":"` + state + `"}'` + "\nexit " + exit
}

func TestTheKitDeepPlanDecidesTheRun(t *testing.T) {
	wf, _ := kitDeep(t)
	script := deepStep(t, wf, "plan", "what this run does").Run
	label := `["bug","protocol-change"]`
	for name, c := range map[string]struct {
		event, labels, mode, branch, state, exit, gh string
		code                                         int
		out, text                                    string
	}{
		"a pull request, recorded":       {event: "pull_request", labels: `[]`, state: "not-ratchet", exit: "1", out: "mode=none\n"},
		"a pull request, due, labeled":   {event: "pull_request", labels: label, state: "survivors-due", exit: "0", out: "mode=record\n"},
		"a pull request, due, unlabeled": {event: "pull_request", labels: `["bug"]`, state: "survivors-due", exit: "0", code: 1, text: "label this pull request protocol-change"},
		"a pull request, cannot tell":    {event: "pull_request", labels: label, state: "error", exit: "1", code: 1, text: "could not"},
		"a schedule, recorded":           {event: "schedule", state: "not-ratchet", exit: "1", branch: "main", out: "mode=gate\n"},
		"a schedule while due":           {event: "schedule", state: "survivors-due", exit: "0", branch: "main", code: 1, text: "does no tier 2 work and fails"},
		"a dispatch to lower":            {event: "workflow_dispatch", mode: "lower", branch: "fix", out: "mode=lower\n"},
		"a dispatch to lower on main":    {event: "workflow_dispatch", mode: "lower", branch: "main", code: 1},
		"a raise with the label":         {event: "workflow_dispatch", mode: "raise", branch: "fix", gh: labeled, out: "mode=raise\n"},
		"a raise without the label":      {event: "workflow_dispatch", mode: "raise", branch: "fix", gh: "true", code: 1},
	} {
		bin := fakeBin(t, map[string]string{"go": statusGo(c.state, c.exit), "gh": c.gh})
		code, text, out := bashStep(t, t.TempDir(), bin, script,
			"EVENT="+c.event, "LABELS="+c.labels, "INPUT_SURVIVORS="+c.mode, "INPUT_REASON=one two three", "INPUT_OWNER=me", "BRANCH="+c.branch)
		if name == "a pull request, cannot tell" {
			c.text = "with the state 'error'"
		}
		if code != c.code || out != c.out || !strings.Contains(text, c.text) {
			t.Errorf("%s: exit %d output %q, want %d %q with %q\n%s", name, code, out, c.code, c.out, c.text, text)
		}
	}
}

func TestTheKitDeepWriteRecordsLowersOrRaises(t *testing.T) {
	wf, _ := kitDeep(t)
	script := deepStep(t, wf, "survivors", "baseline --kind survivors").Run
	base := "run ./cmd/gotops baseline --kind survivors --mutation-shards .go-tops/shards"
	for mode, want := range map[string]string{
		"record": base + " --init",
		"lower":  base,
		"raise":  base + " --accept-regression --reason one two three --owner me",
	} {
		if code, got := recordedArgs(t, script, "MODE="+mode, "INPUT_REASON=one two three", "INPUT_OWNER=me"); code != 0 || got != want {
			t.Errorf("%s: exit %d args %q, want %q", mode, code, got, want)
		}
	}
	if code, got := recordedArgs(t, script, "MODE=gate", "INPUT_REASON=", "INPUT_OWNER="); code == 0 || got != "" {
		t.Errorf("gate: exit %d ran %q", code, got)
	}
	// The recording run stays red until the file is committed.
	last := wf.Jobs["survivors"].Steps[len(wf.Jobs["survivors"].Steps)-1]
	if code, _, _ := bashStep(t, t.TempDir(), t.TempDir(), last.Run); code == 0 || last.If != "needs.plan.outputs.mode == 'record'" {
		t.Errorf("last step %q exits %d", last.If, code)
	}
}

func TestTheKitDeepGateNeedsAnAnswerAboutTheRecord(t *testing.T) {
	wf, _ := kitDeep(t)
	script := deepStep(t, wf, "gate", "gate --max-tier 2").Run
	base := "run ./cmd/gotops gate --max-tier 2 --mutation-shards .go-tops/shards"
	if code, got := recordedArgs(t, script, "FIRST=true"); code != 0 || got != base+" --first-record survivors" {
		t.Errorf("first: %d %q", code, got)
	}
	if code, _ := recordedArgs(t, script, "FIRST="); code == 0 {
		t.Error("ran with no answer")
	}
	judge := deepStep(t, wf, "gate", "judge the deep gate").Run
	for report, pass := range map[string]bool{
		`{"summary":{"outcome":"pass","enforced":true},"layer_counts":{"ran":1,"enabled_in_range":1},"layers":[{"id":"mutation","outcome":"pass"}]}`: true,
		`{"summary":{"outcome":"pass","enforced":true},"layer_counts":{"ran":1,"enabled_in_range":1},"layers":[{"id":"mutation","outcome":"skip"}]}`: false,
		`{"summary":{"outcome":"fail","enforced":true},"layer_counts":{"ran":1,"enabled_in_range":1},"layers":[{"id":"mutation","outcome":"pass"}]}`: false,
	} {
		dir := t.TempDir()
		write(t, dir, ".go-tops/report.json", report)
		if code, text, _ := bashStep(t, dir, t.TempDir(), judge); (code == 0) != pass {
			t.Errorf("%s: exit %d %s", report, code, text)
		}
	}
}
