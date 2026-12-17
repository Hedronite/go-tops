package lawpass_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/lawpass"
)

type fixedTool struct{ path string }

func (f fixedTool) Resolve(context.Context, string) ([]string, error) { return []string{f.path}, nil }

type recordingExec struct {
	bin string
	out lawpass.Output
}

func (r *recordingExec) Run(ctx context.Context, dir string, argv []string) (lawpass.Output, error) {
	cmd := exec.CommandContext(ctx, r.bin, argv[1:]...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	exit := 0
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return lawpass.Output{}, err
		}
		exit = ee.ExitCode()
	}
	r.out = lawpass.Output{ExitCode: exit, Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	return r.out, nil
}

func TestParseGitleaksJSONStrictAndRedacted(t *testing.T) {
	const good = `[{"File":"` + "@ROOT@" + `/sub/config.py","StartLine":7,"RuleID":"generic-api-key","Match":"api_key = \"REDACTED\"","Secret":"REDACTED","Entropy":4.2}]`
	root := t.TempDir()
	doc := strings.Replace(good, "@ROOT@", filepath.ToSlash(root), 1)
	got, err := lawpass.ParseGitleaksJSON(root, []byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].File != "sub/config.py" || got[0].StartLine != 7 || got[0].RuleID != "generic-api-key" {
		t.Fatalf("findings %+v", got)
	}
	if formatted := fmt.Sprintf("%+v", got); strings.Contains(formatted, "REDACTED") || strings.Contains(formatted, "Match") || strings.Contains(formatted, "Secret") {
		t.Fatalf("projection leaked non-redacted fields: %s", formatted)
	}
	if empty, err := lawpass.ParseGitleaksJSON(root, []byte("[]\n")); err != nil || len(empty) != 0 {
		t.Fatalf("empty array: %+v %v", empty, err)
	}
	bad := []string{
		"",
		"null",
		"{}",
		`[{"File":"a","StartLine":1}]`,
		`[{"File":"","StartLine":1,"RuleID":"r"}]`,
		`[{"File":"a","StartLine":0,"RuleID":"r"}]`,
		`[{"File":"a","StartLine":1,"RuleID":""}]`,
		`[{"File":"a","StartLine":"1","RuleID":"r"}]`,
		`[] []`,
		"not json",
	}
	for _, doc := range bad {
		if _, err := lawpass.ParseGitleaksJSON(root, []byte(doc)); err == nil {
			t.Errorf("ParseGitleaksJSON(%q) succeeded", doc)
		}
	}
}

func TestRunGitleaksRejectsBadRootAndToolErrors(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{file, filepath.Join(dir, "missing")} {
		if _, err := lawpass.RunGitleaks(context.Background(), root, &recordingExec{}, fixedTool{"/bin/true"}); err == nil {
			t.Errorf("root %s accepted", root)
		}
	}
	failTool := fixedTool{filepath.Join(dir, "absent-tool")}
	if _, err := lawpass.RunGitleaks(context.Background(), dir, &recordingExec{bin: "/bin/true"}, failTool); err == nil {
		t.Error("an executor error was ignored")
	}
	mk := func(exit int, stdout, stderr string) error {
		e := &recordingExec{bin: "/bin/sh", out: lawpass.Output{ExitCode: exit, Stdout: []byte(stdout), Stderr: []byte(stderr)}}
		_, err := lawpass.RunGitleaks(context.Background(), dir, &staticExec{e: e}, fixedTool{"gitleaks"})
		return err
	}
	if err := mk(1, "", "FTL stat /x: no such file or directory\n"); err == nil {
		t.Error("FTL with empty stdout was accepted as a clean scan")
	}
	if err := mk(1, "[]\n", "FTL unable to load gitleaks config\n"); err == nil {
		t.Error("exit 1 with empty array was accepted")
	}
	if err := mk(0, `[{"File":"a","StartLine":1,"RuleID":"r"}]`, ""); err == nil {
		t.Error("exit 0 with findings was accepted")
	}
	if err := mk(126, "", "unknown flag"); err == nil {
		t.Error("unknown flag exit was accepted")
	}
	// Valid clean result on exit 0.
	e := &staticExec{out: lawpass.Output{ExitCode: 0, Stdout: []byte("[]\n")}}
	res, err := lawpass.RunGitleaks(context.Background(), dir, e, fixedTool{"gitleaks"})
	if err != nil || len(res.Findings) != 0 || res.ByLaw["G-36"] != 0 {
		t.Fatalf("clean result %+v %v", res, err)
	}
}

type staticExec struct {
	e   *recordingExec
	out lawpass.Output
}

func (s *staticExec) Run(context.Context, string, []string) (lawpass.Output, error) {
	if s.e != nil {
		return s.e.out, nil
	}
	return s.out, nil
}

type hybridExec struct {
	t        *testing.T
	gitleaks string
	out      lawpass.Output
}

func (h *hybridExec) Run(ctx context.Context, dir string, argv []string) (lawpass.Output, error) {
	for _, a := range argv {
		if p, ok := strings.CutPrefix(a, "--output.json.path="); ok {
			if err := os.WriteFile(p, []byte(`{"Issues":[],"Report":{"Linters":[]}}`), 0o644); err != nil {
				return lawpass.Output{}, err
			}
			return lawpass.Output{ExitCode: 0}, nil
		}
	}
	cmd := exec.CommandContext(ctx, h.gitleaks, argv[1:]...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	exit := 0
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return lawpass.Output{}, err
		}
		exit = ee.ExitCode()
	}
	h.out = lawpass.Output{ExitCode: exit, Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	return h.out, nil
}

type hybridTools struct{ gitleaks string }

func (h hybridTools) Resolve(_ context.Context, name string) ([]string, error) {
	if name == "gitleaks" {
		return []string{h.gitleaks}, nil
	}
	return []string{name}, nil
}

// syntheticLeak returns a config.py body whose secret is assembled from split
// fragments at run time, so no committed file carries a contiguous secret.
func syntheticLeak() (body, value string) {
	head := "Q7vM4nB9xK2p"
	tail := "R8sT5wY3zA6cL1fJ8hD3sV6mN0bX"
	value = strings.Join([]string{"synth", "key", head + tail}, "_")
	keyword := strings.Join([]string{"api", "key"}, "_")
	return keyword + " = \"" + value + "\"\n", value
}

func TestGitleaksSyntheticLeakInTempDirAndCleanRepos(t *testing.T) {
	gl, err := exec.LookPath("gitleaks")
	if err != nil {
		t.Skip("gitleaks not on PATH")
	}
	dir := t.TempDir()
	body, value := syntheticLeak()
	if err := os.WriteFile(filepath.Join(dir, "config.py"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := &recordingExec{bin: gl}
	res, err := lawpass.RunGitleaks(context.Background(), dir, rec, fixedTool{gl})
	if err != nil {
		t.Fatalf("run gitleaks: %v", err)
	}
	if rec.out.ExitCode != 1 {
		t.Fatalf("gitleaks exit = %d, want 1", rec.out.ExitCode)
	}
	if len(res.Findings) != 1 || res.ByLaw["G-36"] != 1 {
		t.Fatalf("findings %+v byLaw %v", res.Findings, res.ByLaw)
	}
	f := res.Findings[0]
	if f.File != "config.py" || f.StartLine != 1 || f.RuleID == "" {
		t.Fatalf("finding %+v", f)
	}
	for name, data := range map[string][]byte{
		"stdout": rec.out.Stdout, "stderr": rec.out.Stderr,
		"findings": []byte(fmt.Sprintf("%+v", res.Findings)),
	} {
		if bytes.Contains(data, []byte(value)) {
			t.Fatalf("%s contains the synthesized secret", name)
		}
	}

	// lawpass.Run merges the G-36 finding into the lint result.
	hy := &hybridExec{t: t, gitleaks: gl}
	merged, err := lawpass.Run(context.Background(), dir, hy, hybridTools{gitleaks: gl})
	if err != nil {
		t.Fatalf("lawpass.Run: %v", err)
	}
	if hy.out.ExitCode != 1 || merged.ByLaw["G-36"] != 1 || len(merged.Gitleaks) != 1 {
		t.Fatalf("merged exit %d byLaw %v gitleaks %+v", hy.out.ExitCode, merged.ByLaw, merged.Gitleaks)
	}
	if bytes.Contains(hy.out.Stdout, []byte(value)) || bytes.Contains(hy.out.Stderr, []byte(value)) {
		t.Fatal("lawpass.Run leaked the secret in scanner output")
	}
	found := false
	for _, is := range merged.Issues {
		if is.FromLinter == "gitleaks" {
			found = true
			if is.Pos.Filename != "config.py" || is.Pos.Line != 1 || is.Text != f.RuleID {
				t.Fatalf("mapped issue %+v", is)
			}
		}
	}
	if !found {
		t.Fatal("no gitleaks issue merged into LintResult")
	}

	// Clean scans over the whole kit tree and poire/go, with no testdata exclusion.
	for _, rel := range []string{filepath.Join("..", ".."), filepath.Join("..", "..", "poire", "go")} {
		root, err := filepath.Abs(rel)
		if err != nil {
			t.Fatal(err)
		}
		clean, err := lawpass.RunGitleaks(context.Background(), root, rec, fixedTool{gl})
		if err != nil {
			t.Fatalf("clean scan %s: %v", root, err)
		}
		if rec.out.ExitCode != 0 || len(clean.Findings) != 0 || clean.ByLaw["G-36"] != 0 {
			t.Fatalf("clean scan %s: exit %d findings %+v", root, rec.out.ExitCode, clean.Findings)
		}
	}
}
