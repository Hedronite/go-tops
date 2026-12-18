package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func upgradeFixture(t *testing.T, name string) string {
	t.Helper()
	src := filepath.Join("..", "..", "internal", "initcmd", "testdata", "upgrade", name)
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		return os.WriteFile(out, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func cmdTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func readCmdFile(t *testing.T, dir, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func writeCmdFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestUpgradeIsListedInHelp(t *testing.T) {
	_, stdout, _ := gotopsCmd(t, "--help")
	if !strings.Contains(stdout, "upgrade ") {
		t.Errorf("--help does not list upgrade:\n%s", stdout)
	}
}

func TestUpgradeUsageErrorsExitTwo(t *testing.T) {
	cases := map[string][]string{
		"unknown-flag": {"upgrade", "--bogus"},
		"argument":     {"upgrade", "extra"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			dir := upgradeFixture(t, "service-a")
			before := cmdTree(t, dir)
			code, stdout, stderr := initCmdIn(t, dir, args...)
			if code != 2 || stdout != "" || !strings.Contains(stderr, "Usage: gotops upgrade") {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
			if after := cmdTree(t, dir); !reflect.DeepEqual(before, after) {
				t.Error("a usage error wrote files")
			}
		})
	}
}

func TestUpgradeHelpExitsZero(t *testing.T) {
	code, stdout, stderr := gotopsCmd(t, "upgrade", "--help")
	if code != 0 || !strings.Contains(stdout, "--offline") || !strings.Contains(stdout, "--owner") || !strings.Contains(stdout, "--dry-run") || stderr != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestUpgradeRequiresExistingConfig(t *testing.T) {
	dir := goModule(t, "github.com/acme/demo")
	code, _, stderr := initCmdIn(t, dir, "upgrade", "--offline")
	if code != 2 || !strings.Contains(stderr, "no go-tops.yaml") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
}

func TestUpgradeCLIDryRunApplyIdempotenceAndProtocolLine(t *testing.T) {
	dir := upgradeFixture(t, "service-a")
	origYAML := readCmdFile(t, dir, "go-tops.yaml")
	oldYAML := strings.Replace(origYAML, `protocol: "1.1.0"`, `protocol: "1.0.0"`, 1)
	writeCmdFile(t, dir, "go-tops.yaml", oldYAML)
	origCO := readCmdFile(t, dir, ".github/CODEOWNERS")
	before := cmdTree(t, dir)

	code, stdout, stderr := initCmdIn(t, dir, "upgrade", "--offline", "--dry-run")
	if code != 0 || !strings.Contains(stdout, "would write go-tops.yaml") || stderr != "" {
		t.Fatalf("dry run: exit %d out %q err %q", code, stdout, stderr)
	}
	if after := cmdTree(t, dir); !reflect.DeepEqual(before, after) {
		t.Error("--dry-run changed the tree")
	}

	code, stdout, stderr = initCmdIn(t, dir, "upgrade", "--offline")
	if code != 0 || !strings.Contains(stdout, "wrote go-tops.yaml") {
		t.Fatalf("upgrade: exit %d out %q err %q", code, stdout, stderr)
	}
	wantYAML := strings.Replace(origYAML, `protocol: "1.1.0"`, `protocol: "`+protocolID+`"`, 1)
	if got := readCmdFile(t, dir, "go-tops.yaml"); got != wantYAML {
		t.Errorf("only the protocol line must change:\n%s\n---\n%s", wantYAML, got)
	}
	if got := readCmdFile(t, dir, ".github/CODEOWNERS"); got != origCO {
		t.Error("CODEOWNERS was not preserved byte-for-byte")
	}
	wf := readCmdFile(t, dir, ".github/workflows/go-tops.yml")
	if !strings.Contains(wf, `go: "1.27.0"`) || !strings.Contains(wf, `go: "1.27.5"`) {
		t.Error("workflow did not render configured go_floor and go_current")
	}
	if !strings.Contains(readCmdFile(t, dir, ".github/workflows/go-tops-release.yml"), `go-version: "1.27.5"`) {
		t.Error("release workflow did not render go_current")
	}

	afterFirst := cmdTree(t, dir)
	code, stdout, stderr = initCmdIn(t, dir, "upgrade", "--offline")
	if code != 0 || strings.Contains(stdout, "wrote ") || !strings.Contains(stdout, "nothing to write") || stderr != "" {
		t.Fatalf("second run: exit %d out %q err %q", code, stdout, stderr)
	}
	if afterSecond := cmdTree(t, dir); !reflect.DeepEqual(afterFirst, afterSecond) {
		t.Error("second upgrade changed the tree")
	}
}

func TestUpgradeCLIOwnerWhenCodeownersAbsent(t *testing.T) {
	dir := upgradeFixture(t, "hard-library")
	code, _, stderr := initCmdIn(t, dir, "upgrade", "--offline")
	if code != 2 || !strings.Contains(stderr, "--owner") {
		t.Fatalf("missing owner: exit %d stderr %q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, ".github", "CODEOWNERS")); err == nil {
		t.Fatal("upgrade wrote CODEOWNERS without --owner")
	}
	code, stdout, stderr := initCmdIn(t, dir, "upgrade", "--offline", "--owner", "example-owner")
	if code != 0 {
		t.Fatalf("with owner: exit %d out %q err %q", code, stdout, stderr)
	}
	if co := readCmdFile(t, dir, ".github/CODEOWNERS"); !strings.Contains(co, "@example-owner") || strings.Contains(co, "@Hedronite") {
		t.Errorf("CODEOWNERS owner wrong:\n%s", co)
	}
}

func TestUpgradeCLIRefusesUnknownClass(t *testing.T) {
	dir := upgradeFixture(t, "service-a")
	writeCmdFile(t, dir, "go-tops.yaml", strings.Replace(readCmdFile(t, dir, "go-tops.yaml"), "class: binary-service", "class: tui-app", 1))
	before := cmdTree(t, dir)
	code, _, stderr := initCmdIn(t, dir, "upgrade", "--offline")
	if code != 2 || !strings.Contains(stderr, "unknown class") {
		t.Fatalf("exit %d stderr %q", code, stderr)
	}
	if after := cmdTree(t, dir); !reflect.DeepEqual(before, after) {
		t.Error("a refusal changed the tree")
	}
}

func TestInitForceIsNonDestructiveAndResetRepoOwnedReplaces(t *testing.T) {
	dir := goModule(t, "github.com/Acme/demo")
	code, stdout, stderr := initCmdIn(t, dir, "init", "--class", "binary-cli", "--owner", "acme", "--offline")
	if code != 0 {
		t.Fatalf("init: exit %d out %q err %q", code, stdout, stderr)
	}
	const customYAML = "# repo-owned\nprotocol: \"1.1.0\"\ncustom: true\n"
	const customCO = "# custom owners\n/go-tops.yaml @example-owner\n"
	writeCmdFile(t, dir, "go-tops.yaml", customYAML)
	writeCmdFile(t, dir, ".github/CODEOWNERS", customCO)
	code, stdout, stderr = initCmdIn(t, dir, "init", "--class", "binary-cli", "--owner", "other", "--force", "--offline")
	if code != 0 {
		t.Fatalf("force: exit %d out %q err %q", code, stdout, stderr)
	}
	if readCmdFile(t, dir, "go-tops.yaml") != customYAML || readCmdFile(t, dir, ".github/CODEOWNERS") != customCO {
		t.Error("--force clobbered repo-owned files")
	}
	for _, want := range []string{"kept go-tops.yaml", "kept .github/CODEOWNERS"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("force output lacks %q:\n%s", want, stdout)
		}
	}
	code, stdout, stderr = initCmdIn(t, dir, "init", "--class", "binary-cli", "--owner", "other", "--force", "--reset-repo-owned", "--offline")
	if code != 0 {
		t.Fatalf("reset: exit %d out %q err %q", code, stdout, stderr)
	}
	if got := readCmdFile(t, dir, "go-tops.yaml"); got == customYAML || !strings.Contains(got, "class: binary-cli") {
		t.Errorf("--reset-repo-owned did not replace go-tops.yaml:\n%s", got)
	}
	if got := readCmdFile(t, dir, ".github/CODEOWNERS"); !strings.Contains(got, "@other") || strings.Contains(got, "@example-owner") {
		t.Errorf("--reset-repo-owned did not replace CODEOWNERS:\n%s", got)
	}
}

func TestInitCLIBareOrgOwnerIsRefused(t *testing.T) {
	dir := goModule(t, "github.com/Acme/demo")
	before := cmdTree(t, dir)
	code, stdout, stderr := initCmdIn(t, dir, "init", "--class", "binary-cli", "--offline")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "--owner") || !strings.Contains(stderr, "organisation") {
		t.Fatalf("exit %d out %q err %q", code, stdout, stderr)
	}
	if after := cmdTree(t, dir); !reflect.DeepEqual(before, after) {
		t.Error("a bare-owner refusal wrote files")
	}
}
