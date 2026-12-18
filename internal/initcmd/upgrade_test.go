package initcmd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/config"
)

func copyFixture(t *testing.T, name string) string {
	t.Helper()
	src := filepath.Join("testdata", "upgrade", name)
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

func upgradeOpts(dir string) UpgradeOptions {
	return UpgradeOptions{Dir: dir, Offline: true, Assets: os.DirFS(repoRoot), KitVersion: "v0.3.0"}
}

func runUp(o UpgradeOptions) (int, string, string) {
	var out, errp printer
	code := RunUpgrade(context.Background(), o, &out, &errp)
	return code, out.String(), errp.String()
}

func treeSnapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, rel := range listing(t, dir) {
		out[rel] = read(t, dir, rel)
	}
	return out
}

func TestUpgradeOculusShapeSnapshots(t *testing.T) {
	cases := []struct {
		name, floor, current string
	}{
		{"service-a", "1.27.0", "1.27.5"},
		{"service-b", "1.27.0", "1.27.5"},
		{"service-c", "1.26", "1.27.5"},
		{"service-d", "1.27.5", "1.27.5"},
		{"service-e", "1.26", "1.27"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := copyFixture(t, c.name)
			write(t, dir, "AGENTS.md", "# Local notes\n\n"+beginMarker+"\nold block\n"+endMarker+"\nTail stays.\n")
			write(t, dir, ".gitignore", "custom-output/\n")
			origYAML := read(t, dir, "go-tops.yaml")
			origCO := read(t, dir, ".github/CODEOWNERS")
			origTools := read(t, dir, "tools/go.mod")
			o := upgradeOpts(dir)
			code, out, errs := runUp(o)
			if code != ExitOK {
				t.Fatalf("exit %d\n%s%s", code, out, errs)
			}
			if !strings.Contains(out, "kept .github/CODEOWNERS") {
				t.Errorf("upgrade did not report the preserved CODEOWNERS:\n%s", out)
			}
			if got := read(t, dir, "go-tops.yaml"); got != origYAML {
				t.Errorf("go-tops.yaml changed when protocol already matched:\n%s\n---\n%s", origYAML, got)
			}
			if got := read(t, dir, ".github/CODEOWNERS"); got != origCO {
				t.Errorf("CODEOWNERS was not preserved byte-for-byte:\n%s\n---\n%s", origCO, got)
			}
			wantTools := strings.Replace(origTools, "github.com/Hedronite/go-tops v0.2.1", "github.com/Hedronite/go-tops v0.3.0", 1)
			if got := read(t, dir, "tools/go.mod"); got != wantTools {
				t.Errorf("tools/go.mod pin bump changed more than the gotops require line:\n%s\n---\n%s", wantTools, got)
			}
			wf := read(t, dir, ".github/workflows/go-tops.yml")
			for _, want := range []string{`go: "` + c.floor + `"`, `go: "1.27.5"`, "go" + c.floor} {
				if !strings.Contains(wf, want) {
					t.Errorf("go-tops.yml lacks %q", want)
				}
			}
			rel := read(t, dir, ".github/workflows/go-tops-release.yml")
			if !strings.Contains(rel, `go-version: "`+c.current+`"`) {
				t.Errorf("go-tops-release.yml does not render go_current %s", c.current)
			}
			deep := read(t, dir, ".github/workflows/go-tops-deep.yml")
			if !strings.Contains(deep, `go-version: "1.27.5"`) {
				t.Error("go-tops-deep.yml does not render the pinned toolchain")
			}
			rec := read(t, dir, "GO-TOPS.md")
			for _, want := range []string{"2. **Protocol version.** " + mustProtocol(t), "`binary-", "`enforce: ratchet`", "v0.3.0"} {
				if !strings.Contains(rec, want) {
					t.Errorf("GO-TOPS.md lacks %q", want)
				}
			}
			if !strings.Contains(read(t, dir, ".go-tops/golangci.yml"), "depguard") {
				t.Error("golangci.yml lost the depguard block for deps.depguard: true")
			}
			if !strings.Contains(read(t, dir, "justfile"), "gate:") {
				t.Error("justfile lacks the gate recipe")
			}
			if !strings.Contains(read(t, dir, "go-tops.lock"), `protocol: "`+mustProtocol(t)+`"`) {
				t.Error("go-tops.lock lacks the protocol pin")
			}
			agents := read(t, dir, "AGENTS.md")
			if !strings.Contains(agents, "# Local notes") || !strings.Contains(agents, "Tail stays.") || strings.Contains(agents, "old block") {
				t.Errorf("AGENTS.md merge did not replace only the kit block:\n%s", agents)
			}
			if !strings.Contains(agents, "**Module:** `github.com/example/"+c.name+"`") {
				t.Errorf("AGENTS.md lacks the module:\n%s", agents)
			}
			ignore := read(t, dir, ".gitignore")
			if !strings.Contains(ignore, "custom-output/") || !strings.Contains(ignore, ignoreBegin) {
				t.Errorf(".gitignore merge did not preserve outside text and add the block:\n%s", ignore)
			}
			afterFirst := treeSnapshot(t, dir)
			code, out, errs = runUp(o)
			if code != ExitOK || strings.Contains(out, "wrote ") || !strings.Contains(out, "nothing to write") {
				t.Fatalf("second run: exit %d out %q err %q", code, out, errs)
			}
			if afterSecond := treeSnapshot(t, dir); !reflect.DeepEqual(afterFirst, afterSecond) {
				t.Error("the second upgrade changed files")
			}
		})
	}
}

func TestUpgradeEditsOnlyTheProtocolLine(t *testing.T) {
	dir := copyFixture(t, "service-a")
	orig := read(t, dir, "go-tops.yaml")
	oldLine := `protocol: "1.0.0"  # keep this comment`
	if strings.Count(orig, `protocol: "1.2.0"`) != 1 {
		t.Fatal("fixture has no protocol line")
	}
	edited := strings.Replace(orig, `protocol: "1.2.0"`, oldLine, 1)
	write(t, dir, "go-tops.yaml", edited)
	code, out, errs := runUp(upgradeOpts(dir))
	if code != ExitOK {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	want := strings.Replace(edited, oldLine, `protocol: "`+mustProtocol(t)+`"  # keep this comment`, 1)
	if got := read(t, dir, "go-tops.yaml"); got != want {
		t.Errorf("upgrade edited more than the protocol line:\n%s\n---\n%s", want, got)
	}
}

func TestSetProtocolRefusesMissingAmbiguousOrNonScalar(t *testing.T) {
	cases := map[string]string{
		"missing":      "class: binary-cli\n",
		"commented":    "# protocol: \"1.0.0\"\nclass: binary-cli\n",
		"nested":       "toolchain:\n  protocol: \"1.0.0\"\n",
		"duplicate":    "protocol: \"1.0.0\"\nprotocol: \"1.0.0\"\n",
		"non-scalar":   "protocol:\n",
		"block-scalar": "protocol: >\n  \"1.0.0\"\n",
		"anchor":       "protocol: &v \"1.0.0\"\n",
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := setProtocol([]byte(text), "1.2.0"); err == nil || codeOf(err) != ExitRefused {
				t.Fatalf("setProtocol(%q) err = %v, want exit-2 refusal", text, err)
			}
		})
	}
}

func TestUpgradeDryRunWritesNothingThenApplies(t *testing.T) {
	dir := copyFixture(t, "service-b")
	write(t, dir, "go-tops.yaml", strings.Replace(read(t, dir, "go-tops.yaml"), `protocol: "1.2.0"`, `protocol: "1.0.0"`, 1))
	before := treeSnapshot(t, dir)
	o := upgradeOpts(dir)
	o.DryRun = true
	calls := 0
	o.Offline = false
	o.Tidy = func(context.Context, string) error { calls++; return nil }
	code, out, errs := runUp(o)
	if code != ExitOK || !strings.Contains(out, "would write go-tops.yaml") || !strings.Contains(out, "dry run:") {
		t.Fatalf("dry run: exit %d out %q err %q", code, out, errs)
	}
	if calls != 0 {
		t.Errorf("dry run called tidy %d times", calls)
	}
	if after := treeSnapshot(t, dir); !reflect.DeepEqual(before, after) {
		t.Error("a dry run changed the tree")
	}
	o.DryRun = false
	code, out, errs = runUp(o)
	if code != ExitOK || !strings.Contains(out, "wrote go-tops.yaml") {
		t.Fatalf("real run: exit %d out %q err %q", code, out, errs)
	}
	if calls != 1 {
		t.Errorf("real run tidy calls = %d, want 1", calls)
	}
	o.DryRun = true
	code, out, errs = runUp(o)
	if code != ExitOK || !strings.Contains(out, "dry run: nothing to write") || strings.Contains(out, "would write") {
		t.Fatalf("up-to-date dry run: exit %d out %q err %q", code, out, errs)
	}
}

func TestUpgradeRefusals(t *testing.T) {
	type plant func(t *testing.T, dir string) UpgradeOptions
	removeConfig := func(t *testing.T, dir string) UpgradeOptions {
		if err := os.Remove(filepath.Join(dir, "go-tops.yaml")); err != nil {
			t.Fatal(err)
		}
		return upgradeOpts(dir)
	}
	replace := func(old, new string) plant {
		return func(t *testing.T, dir string) UpgradeOptions {
			write(t, dir, "go-tops.yaml", strings.Replace(read(t, dir, "go-tops.yaml"), old, new, 1))
			return upgradeOpts(dir)
		}
	}
	cases := []struct {
		name, fixture, want string
		plant               plant
	}{
		{"missing-config", "service-a", "no go-tops.yaml", removeConfig},
		{"invalid-yaml", "service-a", "invalid", func(_ *testing.T, dir string) UpgradeOptions {
			write(t, dir, "go-tops.yaml", "protocol: \"1.2.0\"\nclass: [\n")
			return upgradeOpts(dir)
		}},
		{"unknown-class", "service-a", "unknown class", replace("class: binary-service", "class: tui-app")},
		{"bad-class-schema", "service-a", "invalid", replace("class: binary-service", "class: no-such-class")},
		{"module-mismatch", "service-a", "differs from go.mod", replace("github.com/example/service-a", "github.com/example/other")},
		{"floor-above-current", "service-a", "above go_current", replace(`go_floor: "1.27.0"`, `go_floor: "1.28"`)},
		{"floor-below-class", "service-a", "below the class floor", replace("statements_floor: 75", "statements_floor: 50")},
		{"cap-above-class", "service-a", "above the class cap", replace("cap: 10", "cap: 20")},
		{"missing-codeowners-no-owner", "hard-library", "--owner", func(_ *testing.T, dir string) UpgradeOptions {
			return upgradeOpts(dir)
		}},
		{"bad-agents-markers", "service-a", "AGENTS.md", func(_ *testing.T, dir string) UpgradeOptions {
			write(t, dir, "AGENTS.md", beginMarker+"\nunclosed\n")
			return upgradeOpts(dir)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := copyFixture(t, c.fixture)
			o := c.plant(t, dir)
			before := treeSnapshot(t, dir)
			code, _, errs := runUp(o)
			if code != ExitRefused || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d, err %q, want %d naming %q", code, errs, ExitRefused, c.want)
			}
			if after := treeSnapshot(t, dir); !reflect.DeepEqual(before, after) {
				t.Error("a refusal wrote or changed files")
			}
		})
	}
}

func TestUpgradeWritesCodeownersFromOwnerWhenAbsent(t *testing.T) {
	dir := copyFixture(t, "hard-library")
	o := upgradeOpts(dir)
	o.KitVersion = "v0.0.0-dev"
	o.Owner = "@example-owner"
	code, out, errs := runUp(o)
	if code != ExitOK {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	co := read(t, dir, ".github/CODEOWNERS")
	if !strings.Contains(co, "/go-tops.yaml                    @example-owner") || !strings.Contains(co, "/.go-tops/                       @example-owner") {
		t.Errorf("CODEOWNERS not rendered with explicit owner:\n%s", co)
	}
	if strings.Contains(co, "@example-owner\n@example-owner") || strings.Contains(co, "organisation") {
		t.Errorf("unexpected derived owner:\n%s", co)
	}
	// A second run keeps the freshly written file byte-for-byte.
	code, out, errs = runUp(o)
	if code != ExitOK || read(t, dir, ".github/CODEOWNERS") != co {
		t.Fatalf("second run changed CODEOWNERS: exit %d out %q err %q", code, out, errs)
	}
}

func TestUpgradeRefusesEmptyToolchainVersions(t *testing.T) {
	cases := []struct {
		name string
		cfg  config.Config
	}{
		{"both-empty", config.Config{}},
		{"floor-empty", config.Config{Toolchain: config.Toolchain{GoCurrent: "1.27"}}},
		{"current-empty", config.Config{Toolchain: config.Toolchain{GoFloor: "1.26"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := checkUpgradeToolchain(&c.cfg); err == nil || !strings.Contains(fmt.Sprint(err), "needs go_floor and go_current") {
				t.Fatalf("err = %v, want refusal", err)
			}
		})
	}
	ok := config.Config{Toolchain: config.Toolchain{GoFloor: "1.26", GoCurrent: "1.27"}}
	if err := checkUpgradeToolchain(&ok); err != nil {
		t.Fatalf("valid toolchain refused: %v", err)
	}
}

func TestUpgradeHonorsDepguardFalseAndConfiguredThresholds(t *testing.T) {
	dir := copyFixture(t, "service-a")
	cfgText := read(t, dir, "go-tops.yaml")
	cfgText = strings.Replace(cfgText, "statements_floor: 75", "statements_floor: 80", 1)
	cfgText = strings.Replace(cfgText, "cap: 10", "cap: 9", 1)
	cfgText = strings.Replace(cfgText, "depguard: true", "depguard: false", 1)
	write(t, dir, "go-tops.yaml", cfgText)
	code, out, errs := runUp(upgradeOpts(dir))
	if code != ExitOK {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	if lint := read(t, dir, ".go-tops/golangci.yml"); strings.Contains(lint, "depguard") {
		t.Errorf("depguard false must omit the linter:\n%s", lint)
	}
	rec := read(t, dir, "GO-TOPS.md")
	for _, want := range []string{"statement coverage floor 80%", "CRAP cap 9"} {
		if !strings.Contains(rec, want) {
			t.Errorf("GO-TOPS.md does not carry configured threshold %q:\n%s", want, rec)
		}
	}
	agents := read(t, dir, "AGENTS.md")
	for _, want := range []string{"Statement coverage ≥ `80%`", "CRAP cap ≤ `9`"} {
		if !strings.Contains(agents, want) {
			t.Errorf("AGENTS.md does not carry configured threshold %q:\n%s", want, agents)
		}
	}
}

func TestUpgradeHardSnapshots(t *testing.T) {
	cases := []struct {
		name, owner, class, floor, current string
		hasCodeowners                      bool
	}{
		{"hard-selfhost", "", "binary-cli", "1.26", "1.27", true},
		{"hard-library", "@example-owner", "library-core", "1.27", "1.27", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := copyFixture(t, c.name)
			origYAML := read(t, dir, "go-tops.yaml")
			origTools := read(t, dir, "tools/go.mod")
			origCO := ""
			if c.hasCodeowners {
				origCO = read(t, dir, ".github/CODEOWNERS")
			}
			o := upgradeOpts(dir)
			o.KitVersion = "v0.0.0-dev"
			o.Owner = c.owner
			code, out, errs := runUp(o)
			if code != ExitOK {
				t.Fatalf("exit %d\n%s%s", code, out, errs)
			}
			if got := read(t, dir, "go-tops.yaml"); got != origYAML {
				t.Errorf("hard config changed:\n%s\n---\n%s", origYAML, got)
			}
			if got := read(t, dir, "tools/go.mod"); got != origTools {
				t.Errorf("a development build changed tools/go.mod:\n%s\n---\n%s", origTools, got)
			}
			if c.hasCodeowners && read(t, dir, ".github/CODEOWNERS") != origCO {
				t.Error("custom hard CODEOWNERS was not preserved byte-for-byte")
			}
			wf := read(t, dir, ".github/workflows/go-tops.yml")
			for _, want := range []string{`go: "` + c.floor + `"`, `go: "1.27.5"`} {
				if !strings.Contains(wf, want) {
					t.Errorf("go-tops.yml lacks %q", want)
				}
			}
			rel := read(t, dir, ".github/workflows/go-tops-release.yml")
			if !strings.Contains(rel, `go-version: "`+c.current+`"`) {
				t.Errorf("release workflow does not use configured go_current %s", c.current)
			}
			rec := read(t, dir, "GO-TOPS.md")
			for _, want := range []string{"`" + c.class + "`", "`enforce: hard`"} {
				if !strings.Contains(rec, want) {
					t.Errorf("GO-TOPS.md lacks %q", want)
				}
			}
			if !strings.Contains(read(t, dir, "AGENTS.md"), "**Enforce:** `hard`") {
				t.Error("AGENTS block did not keep enforce: hard")
			}
		})
	}
}

func TestUpgradeRefreshesStaleDropIns(t *testing.T) {
	dir := copyFixture(t, "service-a")
	for rel, old := range map[string]string{
		".github/workflows/go-tops.yml": "old workflow\n",
		"GO-TOPS.md":                    "old record\n",
		"go-tops.lock":                  "old lock\n",
		".go-tops/golangci.yml":         "old lint\n",
		"justfile":                      "old justfile\n",
	} {
		write(t, dir, rel, old)
	}
	code, out, errs := runUp(upgradeOpts(dir))
	if code != ExitOK {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	for rel, want := range map[string]string{
		".github/workflows/go-tops.yml": "name: go-tops",
		"GO-TOPS.md":                    "# Go-TOPS adoption record",
		"go-tops.lock":                  "binaries:",
		".go-tops/golangci.yml":         "relative-path-mode: gomod",
		"justfile":                      "gotops := ",
	} {
		if !strings.Contains(read(t, dir, rel), want) {
			t.Errorf("%s was not refreshed with %q", rel, want)
		}
	}
}

func TestUpgradeToolsModPreservesCustomLinesAndBumpsPin(t *testing.T) {
	dir := copyFixture(t, "service-d")
	custom := `module github.com/example/service-d/tools

go 1.27.5

// kept: the adopter's own words
tool github.com/Hedronite/go-tops/cmd/gotops
tool example.com/other/cmd/lint

require (
	github.com/Hedronite/go-tops v0.2.1 // indirect
	example.com/other v1.2.3 // indirect
)

replace example.com/other => ../other
`
	write(t, dir, "tools/go.mod", custom)
	code, out, errs := runUp(upgradeOpts(dir))
	if code != ExitOK {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	want := strings.Replace(custom, "github.com/Hedronite/go-tops v0.2.1 // indirect", "github.com/Hedronite/go-tops v0.3.0 // indirect", 1)
	if got := read(t, dir, "tools/go.mod"); got != want {
		t.Errorf("custom tools/go.mod changed beyond the gotops pin:\n%s\n---\n%s", want, got)
	}
	for _, keep := range []string{"// kept: the adopter's own words", "tool example.com/other/cmd/lint", "example.com/other v1.2.3 // indirect", "replace example.com/other => ../other"} {
		if !strings.Contains(read(t, dir, "tools/go.mod"), keep) {
			t.Errorf("lost %q", keep)
		}
	}
}

func TestUpgradeToolsModAddsMissingGotopsPinOnRelease(t *testing.T) {
	dir := copyFixture(t, "hard-selfhost")
	orig := read(t, dir, "tools/go.mod")
	code, out, errs := runUp(upgradeOpts(dir))
	if code != ExitOK {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	got := read(t, dir, "tools/go.mod")
	if !strings.HasPrefix(got, strings.TrimRight(orig, "\n")) {
		t.Errorf("existing tools/go.mod was not preserved:\n%s", got)
	}
	for _, want := range []string{"tool github.com/Hedronite/go-tops/cmd/gotops", "require github.com/Hedronite/go-tops v0.3.0"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
}

func TestUpgradeOfflineAndTidyFailure(t *testing.T) {
	dir := copyFixture(t, "service-a")
	o := upgradeOpts(dir)
	calls := 0
	o.Tidy = func(context.Context, string) error { calls++; return nil }
	code, out, errs := runUp(o)
	if code != ExitOK || calls != 0 || !strings.Contains(out, "--offline") {
		t.Fatalf("offline: exit %d calls %d out %q err %q", code, calls, out, errs)
	}
	dir2 := copyFixture(t, "service-a")
	o2 := upgradeOpts(dir2)
	o2.Offline = false
	o2.Tidy = func(context.Context, string) error { return errors.New("no network") }
	code, _, errs = runUp(o2)
	if code != ExitFailure || !strings.Contains(errs, "no network") {
		t.Fatalf("tidy failure: exit %d err %q", code, errs)
	}
}

func TestInitForceKeepsRepoOwnedFilesAndResetReplacesThem(t *testing.T) {
	dir := newModule(t, "github.com/Acme/demo", "1.26")
	if code, _, errs := run(opts(dir, "binary-cli")); code != ExitOK {
		t.Fatal(errs)
	}
	const customYAML = "# repo-owned\nprotocol: \"1.2.0\"\ncustom: true\n"
	const customCO = "# custom owners\n/go-tops.yaml @example-owner\n"
	write(t, dir, "go-tops.yaml", customYAML)
	write(t, dir, ".github/CODEOWNERS", customCO)
	write(t, dir, "GO-TOPS.md", "stale record\n")
	force := opts(dir, "binary-cli")
	force.Force, force.Owner = true, "@new-owner"
	code, out, errs := run(force)
	if code != ExitOK {
		t.Fatalf("force: exit %d\n%s%s", code, out, errs)
	}
	if read(t, dir, "go-tops.yaml") != customYAML {
		t.Error("--force clobbered repo-owned go-tops.yaml")
	}
	if read(t, dir, ".github/CODEOWNERS") != customCO {
		t.Error("--force clobbered repo-owned CODEOWNERS")
	}
	for _, want := range []string{"kept go-tops.yaml", "kept .github/CODEOWNERS"} {
		if !strings.Contains(out, want) {
			t.Errorf("force output lacks %q:\n%s", want, out)
		}
	}
	if read(t, dir, "GO-TOPS.md") == "stale record\n" {
		t.Error("--force did not refresh non-repo-owned GO-TOPS.md")
	}
	reset := opts(dir, "binary-cli")
	reset.Force, reset.ResetRepoOwned, reset.Owner = true, true, "@new-owner"
	code, out, errs = run(reset)
	if code != ExitOK {
		t.Fatalf("reset: exit %d\n%s%s", code, out, errs)
	}
	if got := read(t, dir, "go-tops.yaml"); got == customYAML || !strings.Contains(got, "class: binary-cli") {
		t.Errorf("--reset-repo-owned did not replace go-tops.yaml:\n%s", got)
	}
	if got := read(t, dir, ".github/CODEOWNERS"); strings.Contains(got, "@example-owner") || !strings.Contains(got, "@new-owner") {
		t.Errorf("--reset-repo-owned did not replace CODEOWNERS with the new owner:\n%s", got)
	}
	if strings.Contains(out, "kept ") {
		t.Errorf("reset output still prints kept notes:\n%s", out)
	}
}
