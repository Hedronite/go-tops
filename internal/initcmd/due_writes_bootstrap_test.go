//go:build bootstrap

package initcmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// M6c G5: the two writes a labeled pull request carries, proven by running the
// drop-in's own steps with the pull request's gotops on a scratch module. The
// first ledger is cut down to one an older release would have written; the
// ubuntu leg refuses it unlabeled, records the leak law's rows when labeled and
// passes once they are committed. Then go-tops-deep.yml records the survivors
// kind the same way, and the deep gate's first-record check passes on it. Same
// needs as TestFirstLedgerBootstrapOnAPullRequest.

const leakSource = `package main

// Wait starts a goroutine and joins it: one go statement with no leak check.
func Wait() bool {
	done := make(chan bool)
	go func() { done <- true }()
	return <-done
}
`

const leakTest = `package main

import "testing"

func TestWait(t *testing.T) {
	if !Wait() {
		t.Fatal("not joined")
	}
}
`

func TestFirstLedgerThenLawRowsAndSurvivorsRoundTrip(t *testing.T) {
	for _, tool := range []string{"git", "jq", "bash", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("%s is required under -tags bootstrap: %v", tool, err)
		}
	}
	gotops := gotopsBinary(t)
	shim := goShim(t, gotops)
	temp := t.TempDir()
	dir := filepath.Join(temp, "fx")
	write(t, dir, "go.mod", "module github.com/example/fx\n\ngo 1.27.0\n")
	write(t, dir, "cmd/fx/main.go", bootstrapSource)
	write(t, dir, "cmd/fx/main_test.go", bootstrapTest)
	write(t, dir, "cmd/fx/wait.go", leakSource)
	write(t, dir, "cmd/fx/wait_test.go", leakTest)
	git := func(args ...string) string {
		return sh(t, dir, []string{"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com"}, "git", append([]string{"-c", "commit.gpgsign=false"}, args...)...)
	}
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-q", "-m", "base")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	sh(t, dir, nil, gotops, "init", "--class", "binary-cli", "--owner", "acme")
	git("add", "-A")
	git("commit", "-q", "-m", "adopt")

	skip := map[string]bool{}
	if _, err := exec.LookPath("golangci-lint"); err == nil {
		skip["install golangci-lint"] = true
	}
	if _, err := exec.LookPath("gitleaks"); err == nil {
		skip["install gitleaks"] = true
	}
	ledger := ".go-tops/baseline.json"
	jq := func(filter string) string { return sh(t, dir, nil, "jq", "-c", filter, ledger) }

	first := pullRequestRun(t, dir, shim, temp, skip)
	if first.failed != "the first ledger is written, not committed" {
		t.Fatalf("the first run failed at %q; ran: %v", first.failed, first.ran)
	}
	if got := jq(`[(.judged | index("G-42") != null), .ledger.laws["G-42"]]`); got != `[true,{"cmd/fx/wait.go":1}]` {
		t.Fatalf("the first ledger's judged list and G-42 row: %s", got)
	}
	// The ledger an older release would have written: no judged list, no row of
	// the new law and one law fewer judged. It is on the base.
	older := sh(t, dir, nil, "jq", `del(.judged, .ledger.laws["G-42"]) | .judged_laws -= 1 | if .ledger.laws == {} then del(.ledger.laws) else . end`, ledger)
	write(t, dir, ledger, older+"\n")
	git("add", "-A")
	git("commit", "-q", "-m", "an older ledger")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	git("checkout", "-q", "-b", "repin")

	const title = "pin the release with the leak law"
	unlabeled := labeledRun(t, dir, shim, temp, skip, `[]`, title)
	if got := unlabeled.outputs["status"]; got["state"] != "law-rows-due" || got["action"] != "laws" {
		t.Fatalf("status %v", got)
	}
	if unlabeled.failed != "write the newly judged law rows on the ledger leg" || unlabeled.did("upload the law rows") {
		t.Fatalf("an unlabeled pull request failed at %q; ran: %v", unlabeled.failed, unlabeled.ran)
	}
	if got := read(t, dir, ledger); got != older+"\n" {
		t.Fatalf("an unlabeled pull request changed the ledger:\n%s", got)
	}

	rows := labeledRun(t, dir, shim, temp, skip, `["protocol-change"]`, title)
	if rows.failed != "the law rows are written, not committed" {
		t.Fatalf("the labeled run failed at %q; ran: %v", rows.failed, rows.ran)
	}
	artifact := func(run *workflowRun) string {
		b, err := os.ReadFile(filepath.Join(run.artifact["go-tops-baseline"], "baseline.json"))
		if err != nil {
			t.Fatalf("no go-tops-baseline: %v", err)
		}
		return string(b)
	}
	if artifact(rows) != read(t, dir, ledger) {
		t.Fatal("the artifact is not the ledger the leg wrote")
	}
	if got := jq(`[.ledger.laws, [.regressions[] | [.kind, .key, .reason, .owner]]]`); got != `[{"G-42":{"cmd/fx/wait.go":1}},[["laws","G-42:cmd/fx/wait.go","`+title+`","@acme"]]]` {
		t.Errorf("rows and records: %s", got)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "record the law rows")

	after := labeledRun(t, dir, shim, temp, skip, `["protocol-change"]`, title)
	if after.failed != "" || after.outputs["status"]["state"] != "survivors-due" || !after.did("judge the gate") {
		t.Fatalf("with the rows committed the run failed at %q, status %v; ran: %v", after.failed, after.outputs["status"], after.ran)
	}

	// The survivors record, by go-tops-deep.yml's own steps.
	wf := parseDeep(t, read(t, dir, ".github/workflows/go-tops-deep.yml"))
	// The linter the install step of the first run put on PATH, where it ran.
	path := strings.Join(append(append([]string{shim}, first.pathAdds...), os.Getenv("PATH")), string(os.PathListSeparator))
	step := func(job, name string, env ...string) (int, string, string) {
		script := strings.NewReplacer("${{ matrix.shard }}", "1", "${{ strategy.job-total }}", "1").Replace(deepStep(t, wf, job, name).Run)
		return bashStep(t, dir, shim, script, append(env, "GOTOOLCHAIN=local", "CI=true", "PATH="+path)...)
	}
	plan := func(labels string) (int, string, string) {
		return step("plan", "what this run does", "EVENT=pull_request", "LABELS="+labels, "INPUT_SURVIVORS=", "INPUT_REASON=", "INPUT_OWNER=", "BRANCH=1/merge")
	}
	if code, text, out := plan(`[]`); code == 0 || out != "" || !strings.Contains(text, "label this pull request protocol-change") {
		t.Fatalf("unlabeled plan: exit %d output %q\n%s", code, out, text)
	}
	if code, text, out := plan(`["protocol-change"]`); code != 0 || out != "mode=record\n" {
		t.Fatalf("labeled plan: exit %d output %q\n%s", code, out, text)
	}
	// shards runs the one shard job at HEAD and puts its result where the jobs
	// that need it download it.
	shards := func() {
		if code, text, out := step("mutation", "run this shard of the mutation"); code != 0 || out != "written=true\n" {
			t.Fatalf("shard: exit %d output %q\n%s", code, out, text)
		}
		result, err := os.ReadFile(filepath.Join(dir, ".go-tops", "mutation-shard-1-of-1.json"))
		if err != nil {
			t.Fatal(err)
		}
		write(t, dir, ".go-tops/shards/go-tops-shard-1/mutation-shard-1-of-1.json", string(result))
	}
	shards()
	if code, text, _ := step("survivors", "baseline --kind survivors", "MODE=record", "INPUT_REASON=", "INPUT_OWNER="); code != 0 {
		t.Fatalf("record: exit %d\n%s", code, text)
	}
	if got := jq(`.ledger | has("survivors")`); got != "true" {
		t.Fatalf("no survivors kind recorded: %s", got)
	}
	git("add", ledger)
	git("commit", "-q", "-m", "record the survivors kind")
	if code, text, out := plan(`["protocol-change"]`); code != 0 || out != "mode=none\n" {
		t.Fatalf("plan after the record: exit %d output %q\n%s", code, out, text)
	}
	// The first dispatch on the default branch: the deep gate holds the record
	// to what it measures, and its judge passes.
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	shards()
	if code, text, _ := step("gate", "gate --max-tier 2", "FIRST=true"); code != 0 {
		t.Fatalf("the first deep gate: exit %d\n%s", code, tail(text))
	}
	if code, text, _ := step("gate", "judge the deep gate"); code != 0 {
		t.Fatalf("the deep judge: exit %d\n%s", code, tail(text))
	}
	last := pullRequestRun(t, dir, shim, temp, skip)
	if last.failed != "" || last.outputs["status"]["state"] != "present" {
		t.Errorf("the last run failed at %q, status %v", last.failed, last.outputs["status"])
	}
}
