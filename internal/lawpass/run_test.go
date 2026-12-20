package lawpass_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Hedronite/go-tops/internal/lawpass"
)

func TestEmbeddedYAMLUncapsIssues(t *testing.T) {
	t.Parallel()
	if err := lawpass.WriteLawsConfig(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	// Embedded bytes ship with the binary; spot-check via written file.
	b, err := os.ReadFile(filepath.Join(t.TempDir(), ".go-tops", "laws.golangci.yml"))
	if err != nil {
		// WriteLawsConfig wrote to temp above — re-write
		dir := t.TempDir()
		if err := lawpass.WriteLawsConfig(dir); err != nil {
			t.Fatal(err)
		}
		b, err = os.ReadFile(filepath.Join(dir, lawpass.LawsConfigRel))
		if err != nil {
			t.Fatal(err)
		}
	}
	s := string(b)
	for _, want := range []string{
		"max-issues-per-linter: 0",
		"max-same-issues: 0",
		"uniq-by-line: false",
		"relative-path-mode: gomod",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("embedded config missing %q", want)
		}
	}
}

func TestParseLintLawsJSONRejectsGarbage(t *testing.T) {
	t.Parallel()
	if _, err := lawpass.ParseLintLawsJSON([]byte("{")); err == nil {
		t.Fatal("want error on bad JSON")
	}
	if _, err := lawpass.ParseLintLawsJSON([]byte(`{"Report":{}}`)); err == nil {
		t.Fatal("want error when Issues missing")
	}
	if _, err := lawpass.ParseLintLawsJSON([]byte(`{"Issues":null,"Report":{"Linters":[]}}`)); err == nil {
		t.Fatal("want error when Issues is null")
	}
	if _, err := lawpass.ParseLintLawsJSON([]byte(`{"Issues":[]}`)); err == nil {
		t.Fatal("want error when Report missing")
	}
	if _, err := lawpass.ParseLintLawsJSON([]byte(`{"Issues":[],"Report":{"Linters":{}}}`)); err == nil {
		t.Fatal("want error when Report.Linters is not an array")
	}
	if _, err := lawpass.ParseLintLawsJSON([]byte(`{"Issues":[],"Report":{"Linters":[]},"Version":1}`)); err != nil {
		t.Fatalf("extra top-level keys are allowed: %v", err)
	}
	if _, err := lawpass.ParseLintLawsJSON([]byte(`{"Issues":[],"Report":[]}`)); err == nil {
		t.Fatal("want error when Report is not an object")
	}
	if _, err := lawpass.ParseLintLawsJSON([]byte(`{"Issues":[],"Report":{}}`)); err == nil {
		t.Fatal("want error when Report.Linters missing")
	}
}

func TestParseLintLawsJSONAcceptsGolangciV215EmptyRun(t *testing.T) {
	t.Parallel()
	doc, err := os.ReadFile(filepath.Join("testdata", "golangci-v2.15.0-clean.json"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := lawpass.ParseLintLawsJSON(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Issues) != 0 {
		t.Fatalf("Issues len = %d", len(res.Issues))
	}
}

func TestMissingAndTamperedLintLawsJSONFailClosed(t *testing.T) {
	dir := t.TempDir()
	if err := lawpass.WriteLawsConfig(dir); err != nil {
		t.Fatal(err)
	}
	_, err := lawpass.Run(context.Background(), dir, nopExec{}, fakeTools{})
	if err == nil {
		t.Fatal("want fail-closed when JSON missing")
	}
	var le lawpass.ErrLintPass
	if !errors.As(err, &le) {
		t.Fatalf("want ErrLintPass, got %T: %v", err, err)
	}
	path := filepath.Join(dir, lawpass.LintLawsJSON)
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = lawpass.Run(context.Background(), dir, touchExec{path: path}, fakeTools{})
	if err == nil {
		t.Fatal("want fail-closed on tampered JSON")
	}
	if !errors.As(err, &le) {
		t.Fatalf("want ErrLintPass, got %T", err)
	}
}

func TestGosecRuleMapsFromText(t *testing.T) {
	res, err := lawpass.ParseLintLawsJSON([]byte(`{"Issues":[{"FromLinter":"gosec","Text":"G401: Use of weak cryptographic primitive","Pos":{"Filename":"a.go","Line":1}}],"Report":{"Linters":[{"Name":"gosec","Enabled":true}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	res.ByLaw = lawpass.CountByLaw(res.Issues)
	if res.ByLaw["G-37"] != 1 {
		t.Fatalf("G-37 = %d", res.ByLaw["G-37"])
	}
}

func TestNoctxFourIdenticalFireL14(t *testing.T) {
	gcl, err := exec.LookPath("golangci-lint")
	if err != nil {
		t.Skip("golangci-lint not on PATH")
	}
	dir, err := filepath.Abs("testdata/noctxfour")
	if err != nil {
		t.Fatal(err)
	}
	res, err := lawpass.Run(context.Background(), dir, execRunner{bin: gcl}, toolBin{gcl})
	if err != nil {
		t.Fatal(err)
	}
	if n := res.ByLaw["G-16"]; n != 4 {
		t.Fatalf("G-16 findings %d, want 4 (L14 uncapped)", n)
	}
}

func TestOracleKitDelegatedLintCounts(t *testing.T) {
	gcl, err := exec.LookPath("golangci-lint")
	if err != nil {
		t.Skip("golangci-lint not on PATH")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	res, err := lawpass.Run(context.Background(), root, execRunner{bin: gcl}, toolBin{gcl})
	if err != nil {
		t.Fatal(err)
	}
	// GO_TOPS.md G0 oracle @ kit 44c1586 / G0-run.md (not read from code constants elsewhere).
	if res.ByLaw["G-16"] != 0 {
		t.Fatalf("kit G-16 = %d, want 0", res.ByLaw["G-16"])
	}
	if res.ByLaw["G-47"] != 0 {
		t.Fatalf("kit G-47 = %d, want 0 modernize findings", res.ByLaw["G-47"])
	}
}

type fakeTools struct{}

func (fakeTools) Resolve(context.Context, string) ([]string, error) {
	return []string{"golangci-lint"}, nil
}

type nopExec struct{}

func (nopExec) Run(context.Context, string, []string) (lawpass.Output, error) {
	return lawpass.Output{ExitCode: 0}, nil
}

type touchExec struct{ path string }

func (touchExec) Run(context.Context, string, []string) (lawpass.Output, error) {
	return lawpass.Output{ExitCode: 0}, nil
}

type execRunner struct{ bin string }

func (e execRunner) Resolve(context.Context, string) ([]string, error) {
	return []string{e.bin}, nil
}

func (e execRunner) Run(ctx context.Context, dir string, argv []string) (lawpass.Output, error) {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	exit := 0
	if err != nil {
		if ee, ok := errors.AsType[*exec.ExitError](err); ok {
			exit = ee.ExitCode()
		} else {
			return lawpass.Output{}, err
		}
	}
	return lawpass.Output{ExitCode: exit, Stdout: []byte(stdout.String()), Stderr: []byte(stderr.String())}, nil
}

type toolBin struct{ bin string }

func (t toolBin) Resolve(_ context.Context, name string) ([]string, error) {
	if name == "gitleaks" {
		p, err := exec.LookPath("gitleaks")
		return []string{p}, err
	}
	return []string{t.bin}, nil
}

// copyLawModule copies a fixture module's Go files and go.mod: two law passes in
// one test must not share a directory.
func copyLawModule(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		if !strings.HasSuffix(p, ".go") && filepath.Base(p) != "go.mod" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// M5-R9 F3: two law passes that start together share a TMPDIR. Without
// --allow-serial-runners the second golangci-lint exits with "parallel
// golangci-lint is running" and judges nothing.
func TestParallelLawPassesSerialize(t *testing.T) {
	gcl, err := exec.LookPath("golangci-lint")
	if err != nil {
		t.Skip("golangci-lint not on PATH")
	}
	t.Setenv("TMPDIR", t.TempDir())
	src, err := filepath.Abs("testdata/noctxfour")
	if err != nil {
		t.Fatal(err)
	}
	dirs := []string{copyLawModule(t, src), copyLawModule(t, src)}
	errs := make([]error, len(dirs))
	var wg sync.WaitGroup
	for i, dir := range dirs {
		wg.Add(1)
		go func(i int, dir string) {
			defer wg.Done()
			_, errs[i] = lawpass.Run(context.Background(), dir, execRunner{bin: gcl}, toolBin{bin: gcl})
		}(i, dir)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("pass %d: %v", i, err)
		}
	}
}
