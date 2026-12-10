package fuzz

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/gate"
)

// repo is a scratch repository with one package directory and a fake go.
type repo struct {
	t     *testing.T
	root  string
	calls []string
	// what each go command answers
	list, listed gate.Output
	fuzz         func(name string) (gate.Output, error)
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	root := t.TempDir()
	mkdir(t, filepath.Join(root, "p"))
	r := &repo{t: t, root: root}
	r.list = gate.Output{Stdout: []byte("m/p\t" + filepath.Join(root, "p") + "\n")}
	r.listed = names("FuzzB", "FuzzA", "TestX")
	r.fuzz = func(string) (gate.Output, error) { return ran(7), nil }
	return r
}

// names is a `go test -json -list` stream of package m/p.
func names(all ...string) gate.Output {
	var b strings.Builder
	b.WriteString("not json\n")
	for _, n := range all {
		b.WriteString(`{"Action":"output","Package":"m/p","Output":"` + n + `\n"}` + "\n")
	}
	b.WriteString(`{"Action":"start","Package":"m/p","Output":"FuzzStart\n"}` + "\n")
	b.WriteString(`{"Action":"output","Package":"m/p","Output":"ok  \tm/p\t0.1s\n"}` + "\n")
	return gate.Output{Stdout: []byte(b.String())}
}

// ran is a passing fuzz run's output: two status lines, the last one counted.
func ran(execs int) gate.Output {
	return gate.Output{Stdout: []byte("fuzz: elapsed: 0s, execs: 1 (1/sec), new interesting: 0\n" +
		"fuzz: elapsed: 2s, execs: " + strconv.Itoa(execs) + " (3/sec), new interesting: 0\nPASS\n")}
}

func (r *repo) Run(_ context.Context, c gate.Cmd) (gate.Output, error) {
	r.calls = append(r.calls, strings.Join(c.Argv, " "))
	switch {
	case c.Argv[1] == "list":
		return r.list, nil
	case c.Argv[2] == "-json":
		return r.listed, nil
	}
	return r.fuzz(strings.TrimSuffix(strings.TrimPrefix(c.Argv[3], "-fuzz=^"), "$"))
}

func (r *repo) run(targets []string, duration string) gate.Result {
	env := &gate.Env{Dir: r.root, Exec: r, Config: gate.Config{Fuzz: gate.FuzzConfig{Targets: targets, Duration: duration}}}
	return Layer{}.Run(context.Background(), env)
}

func mkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	mkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func wantResult(t *testing.T, got gate.Result, outcome gate.Outcome, reason string) {
	t.Helper()
	if got.Outcome != outcome || !strings.Contains(got.Reason, reason) {
		t.Errorf("result %s %q, want %s with %q", got.Outcome, got.Reason, outcome, reason)
	}
}

func TestLayerIdentity(t *testing.T) {
	l := Layer{}
	if l.ID() != "fuzz" || l.Tier() != 2 || l.Needs() != nil {
		t.Errorf("id %q tier %d needs %v", l.ID(), l.Tier(), l.Needs())
	}
	var registered bool
	for _, r := range gate.Layers() {
		_, real := r.(Layer)
		registered = registered || real
	}
	if !registered {
		t.Error("the layer did not register itself in place of the stub")
	}
}

func TestNoTargetsIsNotRun(t *testing.T) {
	r := newRepo(t)
	wantResult(t, r.run(nil, ""), gate.NotRun, "names no target")
	if len(r.calls) != 0 {
		t.Errorf("ran %v with no target", r.calls)
	}
}

func TestEveryMatchedFunctionRunsOnceInOrder(t *testing.T) {
	r := newRepo(t)
	got := r.run([]string{"./p:Fuzz*", "./...:FuzzA"}, "")
	wantResult(t, got, gate.Pass, "")
	want := []string{
		"go list -f={{.ImportPath}}\t{{.Dir}} ./p",
		"go test -json -list=^Fuzz ./p",
		"go list -f={{.ImportPath}}\t{{.Dir}} ./...",
		"go test -json -list=^Fuzz ./...",
		"go test -run=^$ -fuzz=^FuzzA$ -fuzztime=30s m/p",
		"go test -run=^$ -fuzz=^FuzzB$ -fuzztime=30s m/p",
	}
	if !slices.Equal(r.calls, want) {
		t.Errorf("calls:\n%s\nwant:\n%s", strings.Join(r.calls, "\n"), strings.Join(want, "\n"))
	}
	details := map[string]any{"duration": "30s", "targets": []any{
		map[string]any{"package": "m/p", "name": "FuzzA", "outcome": "pass", "execs": int64(7)},
		map[string]any{"package": "m/p", "name": "FuzzB", "outcome": "pass", "execs": int64(7)},
	}}
	if !reflect.DeepEqual(got.Details, details) {
		t.Errorf("details %#v", got.Details)
	}
}

func TestDurationIsTheConfiguredOne(t *testing.T) {
	r := newRepo(t)
	got := r.run([]string{"./p:FuzzA"}, "5m")
	if got.Details["duration"] != "5m" || !strings.Contains(r.calls[2], "-fuzztime=5m ") {
		t.Errorf("details %v call %q", got.Details["duration"], r.calls[2])
	}
}

func TestAGlobThatMatchesNothingIsNotRun(t *testing.T) {
	r := newRepo(t)
	wantResult(t, r.run([]string{"./p:FuzzA", "./p:Parse*"}, ""), gate.NotRun, `"./p:Parse*" matches no Fuzz function`)
	for _, c := range r.calls {
		if strings.Contains(c, "-fuzz=") {
			t.Errorf("fuzzed although a target matched nothing: %s", c)
		}
	}
}

func TestATargetThatCannotBeReadFails(t *testing.T) {
	for spec, want := range map[string]string{
		"FuzzA":       "is not <package pattern>:<function-name glob>",
		":FuzzA":      "is not <package pattern>:<function-name glob>",
		"-exec=x:Fu*": "is not <package pattern>:<function-name glob>",
		"./p:[":       "bad function-name glob",
	} {
		r := newRepo(t)
		got := r.run([]string{spec}, "")
		wantResult(t, got, gate.Fail, want)
		if got.Details["error"] != got.Reason || len(r.calls) != 0 {
			t.Errorf("%s: details %v calls %v", spec, got.Details, r.calls)
		}
	}
	if p, g, err := splitSpec("p:Fuzz*"); p != "p" || g != "Fuzz*" || err != nil {
		t.Errorf("splitSpec = %q %q %v", p, g, err)
	}
}

func TestAFailingGoCommandFails(t *testing.T) {
	r := newRepo(t)
	r.list = gate.Output{ExitCode: 1, Stderr: []byte("# m/p\nno such directory\n")}
	wantResult(t, r.run([]string{"./p:FuzzA"}, ""), gate.Fail, "go list exited 1: no such directory")

	r = newRepo(t)
	r.listed = gate.Output{ExitCode: 1, Stdout: []byte("build failed\n")}
	wantResult(t, r.run([]string{"./p:FuzzA"}, ""), gate.Fail, "go test exited 1: build failed")
}

func TestAStepThatCannotRun(t *testing.T) {
	r := newRepo(t)
	r.fuzz = func(string) (gate.Output, error) { return gate.Output{}, gate.ErrNotFound }
	wantResult(t, r.run([]string{"./p:FuzzA"}, ""), gate.ToolMissing, "tool go not found")

	r.fuzz = func(string) (gate.Output, error) { return gate.Output{}, errors.New("boom") }
	wantResult(t, r.run([]string{"./p:FuzzA"}, ""), gate.Fail, "did not run: boom")
}

func TestARunThatExecutedNothingFails(t *testing.T) {
	r := newRepo(t)
	r.fuzz = func(string) (gate.Output, error) {
		return gate.Output{Stdout: []byte("testing: warning: no fuzz tests to fuzz\nPASS\n")}, nil
	}
	got := r.run([]string{"./p:FuzzA"}, "")
	wantResult(t, got, gate.Fail, "m/p.FuzzA: go test reported no fuzz execution")
	row := rows(t, got, "targets")[0]
	if row["outcome"] != "fail" || row["execs"] != int64(0) {
		t.Errorf("row %v", row)
	}
}

// crash is a fuzz run that writes a failing input into the seed corpus, as go
// test does.
func (r *repo) crash(name string) (gate.Output, error) {
	write(r.t, filepath.Join(r.root, "p", "testdata", "fuzz", name, "c0ffee"), "go test fuzz v1\n")
	return gate.Output{ExitCode: 1, Stdout: []byte("fuzz: elapsed: 0s, execs: 3 (9/sec), new\n--- FAIL: " + name + "\n")}, nil
}

func TestACrasherFailsAndIsSavedBesideTheReport(t *testing.T) {
	r := newRepo(t)
	r.fuzz = func(name string) (gate.Output, error) {
		if name == "FuzzA" {
			return r.crash(name)
		}
		return ran(5), nil
	}
	got := r.run([]string{"./p:Fuzz*"}, "")
	saved := ".go-tops/fuzz/p/FuzzA/c0ffee"
	wantResult(t, got, gate.Fail, "m/p.FuzzA failed, input saved to "+saved+": --- FAIL: FuzzA")
	if !exists(filepath.Join(r.root, saved)) {
		t.Errorf("no crasher at %s", saved)
	}
	if exists(filepath.Join(r.root, "p", "testdata")) {
		t.Error("the source tree keeps the directories the run created")
	}
	all := rows(t, got, "targets")
	first := all[0]
	if first["outcome"] != "fail" || !reflect.DeepEqual(first["crashers"], []string{saved}) || first["execs"] != int64(3) {
		t.Errorf("first row %v", first)
	}
	second := all[1]
	if _, has := second["crashers"]; has || second["outcome"] != "pass" {
		t.Errorf("the target after the crasher: %v", second)
	}
}

func TestASeedCorpusAlreadyThereStays(t *testing.T) {
	r := newRepo(t)
	seed := filepath.Join(r.root, "p", "testdata", "fuzz", "FuzzA", "seed1")
	write(t, seed, "go test fuzz v1\n")
	r.fuzz = r.crash
	got := r.run([]string{"./p:FuzzA"}, "")
	wantResult(t, got, gate.Fail, "input saved to .go-tops/fuzz/p/FuzzA/c0ffee")
	if !exists(seed) || exists(filepath.Join(r.root, ".go-tops", "fuzz", "p", "FuzzA", "seed1")) {
		t.Error("the committed seed moved")
	}
}

func TestAFailureWithNoNewInput(t *testing.T) {
	r := newRepo(t)
	r.fuzz = func(string) (gate.Output, error) {
		return gate.Output{ExitCode: 1, Stdout: []byte("fuzz: elapsed: 0s, gathering\n\nfailure while testing seed corpus entry: FuzzA/seed#0\n"), Stderr: []byte("one\ntwo\nthree\n")}, nil
	}
	got := r.run([]string{"./p:FuzzA"}, "")
	wantResult(t, got, gate.Fail, "m/p.FuzzA failed: failure while testing seed corpus entry: FuzzA/seed#0 | one | two")
	if strings.Contains(got.Reason, "three") || strings.Contains(got.Reason, "gathering") {
		t.Errorf("excerpt %q", got.Reason)
	}
}

func TestAPackageOutsideTheRepositoryFails(t *testing.T) {
	r := newRepo(t)
	r.list = gate.Output{Stdout: []byte("m/p\t" + t.TempDir() + "\n")}
	wantResult(t, r.run([]string{"./p:FuzzA"}, ""), gate.Fail, "outside the repository")

	r.list = gate.Output{Stdout: []byte("m/p\t" + filepath.Join(r.root, "gone") + "\n")}
	wantResult(t, r.run([]string{"./p:FuzzA"}, ""), gate.Fail, "m/p: ")

	if _, err := packageRel(filepath.Join(r.root, "gone"), r.root); err == nil {
		t.Error("packageRel accepted a root that does not exist")
	}
}

func TestAnUnreadableCorpusFails(t *testing.T) {
	r := newRepo(t)
	write(t, filepath.Join(r.root, "p", "testdata"), "a file where the directory goes")
	wantResult(t, r.run([]string{"./p:FuzzA"}, ""), gate.Fail, "cannot read the seed corpus")

	r = newRepo(t)
	write(t, filepath.Join(r.root, "p", "testdata", "fuzz", "FuzzA"), "a file where the corpus goes")
	wantResult(t, r.run([]string{"./p:FuzzA"}, ""), gate.Fail, "cannot read the seed corpus")
}

func TestACrasherThatCannotBeSavedFails(t *testing.T) {
	r := newRepo(t)
	write(t, filepath.Join(r.root, ".go-tops"), "a file where the directory goes")
	r.fuzz = r.crash
	wantResult(t, r.run([]string{"./p:FuzzA"}, ""), gate.Fail, "m/p.FuzzA: cannot save the crasher")
}

func TestMoveNewReportsAnUnreadableCorpus(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "testdata", "fuzz", "FuzzA")
	c, err := snapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.made) != 3 || c.made[0] != dir {
		t.Fatalf("made %v, want the three directories, deepest first", c.made)
	}
	write(t, dir, "now a file")
	if _, err := c.moveNew(t.TempDir()); err == nil {
		t.Error("moveNew read a file as the corpus")
	}
}

func TestRemoveEmptyKeepsWhatHoldsSomething(t *testing.T) {
	root := t.TempDir()
	empty, full := filepath.Join(root, "empty"), filepath.Join(root, "full")
	mkdir(t, empty)
	write(t, filepath.Join(full, "kept"), "x")
	if err := removeEmpty([]string{filepath.Join(root, "absent"), empty, full}); err != nil {
		t.Fatal(err)
	}
	if exists(empty) || !exists(filepath.Join(full, "kept")) {
		t.Error("removeEmpty removed the wrong directories")
	}
	file := filepath.Join(root, "file")
	write(t, file, "x")
	if err := removeEmpty([]string{file}); err == nil {
		t.Error("removeEmpty took a file for a directory")
	}
}

func TestExecutionsTakesTheLastCount(t *testing.T) {
	for out, want := range map[string]int64{
		"":       0,
		"PASS\n": 0,
		"fuzz: elapsed: 3s, execs: 12 (4/sec)\nfuzz: elapsed: 6s, execs: 30 (6/sec)\n": 30,
		"fuzz: elapsed: 3s, execs: 99999999999999999999 (4/sec)\n":                     0,
		"a test log says fuzz: elapsed: 3s, execs: 5 (4/sec)\n":                        0,
	} {
		if got := executions([]byte(out)); got != want {
			t.Errorf("executions(%q) = %d, want %d", out, got, want)
		}
	}
}

// rows are the entries of one list in a layer's details.
func rows(t *testing.T, res gate.Result, key string) []map[string]any {
	t.Helper()
	list, ok := res.Details[key].([]any)
	if !ok {
		t.Fatalf("details have no %s list: %#v", key, res.Details)
	}
	out := make([]map[string]any, len(list))
	for i, v := range list {
		if out[i], ok = v.(map[string]any); !ok {
			t.Fatalf("%s %d is %#v", key, i, v)
		}
	}
	return out
}
