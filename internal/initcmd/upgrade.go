package initcmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/version"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	gotops "github.com/Hedronite/go-tops"
	"github.com/Hedronite/go-tops/internal/config"
)

// UpgradeOptions are the inputs of one upgrade run.
type UpgradeOptions struct {
	Dir        string
	Owner      string // required only when .github/CODEOWNERS is absent
	Offline    bool   // do not run go mod tidy for tools/go.sum
	DryRun     bool   // report planned changes and write nothing
	Assets     fs.FS  // the kit's embedded files, in repo layout: profiles/, config/
	KitVersion string // the gotops release; pins gotops in tools/go.mod when semver
	// Tidy fills tools/go.sum after tools/go.mod changes. Nil runs `go -C tools mod tidy`.
	Tidy func(context.Context, string) error
}

// upgradePlan is every change upgrade would make, checked before any write.
type upgradePlan struct {
	changes      []file
	kept         []string
	toolsChanged bool
}

var (
	protocolTopRe    = regexp.MustCompile(`^protocol[ \t]*:`)
	protocolLineRe   = regexp.MustCompile(`^(protocol[ \t]*:[ \t]*)(?:"[^"]*"|'[^']*'|[0-9A-Za-z._-]+)([ \t]*(?:#.*)?)$`)
	gotopsRequireRe  = regexp.MustCompile(`^(\s*(?:require\s+)?)(github\.com/Hedronite/go-tops)(\s+)(\S+)(.*)$`)
	upgradeTemplates = []struct{ path, template string }{
		{".go-tops/golangci.yml", "golangci.yml"},
		{".github/workflows/go-tops.yml", "workflow.yml"},
		{".github/workflows/go-tops-deep.yml", "deep.yml"},
		{".github/workflows/go-tops-release.yml", "release.yml"},
		{"justfile", "justfile"},
		{"GO-TOPS.md", "go-tops-record.md"},
	}
)

// RunUpgrade refreshes the kit drop-ins and edits only the protocol line of
// go-tops.yaml. It validates the result before writing anything.
func RunUpgrade(ctx context.Context, o UpgradeOptions, stdout, stderr Printer) int {
	p, err := buildUpgradePlan(ctx, o)
	if err != nil {
		stderr.Printf("gotops upgrade: %v\n", err)
		return codeOf(err)
	}
	if o.DryRun {
		printUpgradeDryRun(stdout, p)
		return ExitOK
	}
	if err := applyUpgrade(o.Dir, p, stdout); err != nil {
		stderr.Printf("gotops upgrade: %v\n", err)
		return ExitFailure
	}
	for _, k := range p.kept {
		stdout.Printf("kept %s\n", k)
	}
	if len(p.changes) == 0 {
		stdout.Printf("up to date: nothing to write\n")
	}
	if !p.toolsChanged {
		return ExitOK
	}
	if o.Offline {
		stdout.Printf("note: --offline: tools/go.sum is not refreshed; run go -C tools mod tidy\n")
		return ExitOK
	}
	return runUpgradeTidy(ctx, o, stderr)
}

func printUpgradeDryRun(stdout Printer, p *upgradePlan) {
	for _, k := range p.kept {
		stdout.Printf("would keep %s\n", k)
	}
	for _, f := range p.changes {
		stdout.Printf("would write %s\n", f.path)
	}
	if len(p.changes) == 0 {
		stdout.Printf("dry run: nothing to write\n")
		return
	}
	stdout.Printf("dry run: %d file(s) would change; nothing was written\n", len(p.changes))
}

func applyUpgrade(dir string, p *upgradePlan, stdout Printer) error {
	for _, f := range p.changes {
		if err := writeChanged(dir, f.path, f.data); err != nil {
			return err
		}
		stdout.Printf("wrote %s\n", f.path)
	}
	return nil
}

func writeChanged(dir, rel string, data []byte) error {
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	return os.WriteFile(path, data, mode)
}

func runUpgradeTidy(ctx context.Context, o UpgradeOptions, stderr Printer) int {
	tidy := o.Tidy
	if tidy == nil {
		tidy = goModTidy
	}
	if err := tidy(ctx, o.Dir); err != nil {
		stderr.Printf("gotops upgrade: go mod tidy for tools/go.mod: %v\n", err)
		return ExitFailure
	}
	return ExitOK
}

func buildUpgradePlan(ctx context.Context, o UpgradeOptions) (*upgradePlan, error) {
	src, err := readExistingConfig(o.Dir)
	if err != nil {
		return nil, err
	}
	proto, err := gotops.Protocol()
	if err != nil {
		return nil, err
	}
	edited, err := setProtocol(src, proto)
	if err != nil {
		return nil, err
	}
	cfg, err := validateUpgradeConfig(o.Dir, edited)
	if err != nil {
		return nil, err
	}
	in, err := newUpgradeInputs(ctx, o, cfg, proto)
	if err != nil {
		return nil, err
	}
	return planUpgrade(o.Dir, o, in, edited)
}

func readExistingConfig(dir string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(dir, "go-tops.yaml"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, refuse("no go-tops.yaml in %s: upgrade needs an adopted module", dir)
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

// setProtocol replaces only the value of the single top-level protocol line,
// preserving every other byte of the file, including comments and ordering.
func setProtocol(data []byte, protocol string) ([]byte, error) {
	lines := strings.Split(string(data), "\n")
	hits := 0
	for i, raw := range lines {
		line, cr := splitCR(raw)
		if !protocolTopRe.MatchString(line) {
			continue
		}
		hits++
		m := protocolLineRe.FindStringSubmatch(line)
		if m == nil {
			return nil, refuse("top-level protocol line is not a simple scalar: %q", line)
		}
		lines[i] = m[1] + `"` + protocol + `"` + m[2] + cr
	}
	if hits == 0 {
		return nil, refuse("go-tops.yaml has no top-level protocol: line")
	}
	if hits > 1 {
		return nil, refuse("go-tops.yaml has %d top-level protocol: lines, want one", hits)
	}
	return []byte(strings.Join(lines, "\n")), nil
}

func splitCR(line string) (string, string) {
	if strings.HasSuffix(line, "\r") {
		return strings.TrimSuffix(line, "\r"), "\r"
	}
	return line, ""
}

// validateUpgradeConfig applies the embedded config schema and the semantic
// rules upgrade needs before it may write a file.
func validateUpgradeConfig(dir string, data []byte) (*config.Config, error) {
	cfg, issues, err := config.Load(data)
	if err != nil {
		return nil, err
	}
	if len(issues) > 0 {
		return nil, refuse("go-tops.yaml is invalid: %v", issues[0])
	}
	if err := checkUpgradeIdentity(dir, cfg); err != nil {
		return nil, err
	}
	if err := checkUpgradeToolchain(cfg); err != nil {
		return nil, err
	}
	return cfg, checkUpgradeLimits(cfg)
}

func checkUpgradeIdentity(dir string, cfg *config.Config) error {
	if !contains(launchClasses, cfg.Class) {
		return refuse("unknown class %q: the classes with a profile are %s", cfg.Class, strings.Join(launchClasses, ", "))
	}
	if strings.TrimSpace(cfg.Version) == "" {
		return refuse("go-tops.yaml needs a non-empty version")
	}
	if cfg.Module == "" {
		return refuse("go-tops.yaml needs the module path")
	}
	mod, err := readModulePath(dir)
	if err != nil {
		return err
	}
	if mod != cfg.Module {
		return refuse("go-tops.yaml module %q differs from go.mod module %q", cfg.Module, mod)
	}
	return nil
}

func readModulePath(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", refuse("no go.mod next to go-tops.yaml")
	}
	if err != nil {
		return "", err
	}
	for _, raw := range strings.Split(string(data), "\n") {
		if m := moduleRe.FindStringSubmatch(strings.TrimSpace(raw)); m != nil {
			return m[2], nil
		}
	}
	return "", refuse("go.mod has no module line")
}

func checkUpgradeToolchain(cfg *config.Config) error {
	floor, current := cfg.Toolchain.GoFloor, cfg.Toolchain.GoCurrent
	if floor == "" || current == "" {
		return refuse("go-tops.yaml toolchain needs go_floor and go_current")
	}
	if version.Compare("go"+floor, "go"+current) > 0 {
		return refuse("go-tops.yaml go_floor %s is above go_current %s", floor, current)
	}
	return nil
}

func checkUpgradeLimits(cfg *config.Config) error {
	lim := config.LimitsFor(cfg.Class)
	if fl := cfg.Gates.Coverage.StatementsFloor; fl != nil && *fl < lim.Floor {
		return refuse("go-tops.yaml statements_floor %v is below the class floor %v", *fl, lim.Floor)
	}
	if cp := cfg.Gates.Crap.Cap; cp != nil && *cp > lim.Cap {
		return refuse("go-tops.yaml cap %v is above the class cap %v", *cp, lim.Cap)
	}
	return nil
}

func newUpgradeInputs(ctx context.Context, o UpgradeOptions, cfg *config.Config, proto string) (*inputs, error) {
	in := &inputs{
		o: Options{
			Class: cfg.Class, Dir: o.Dir, Owner: normalizeOwner(o.Owner),
			Offline: o.Offline, Assets: o.Assets, KitVersion: o.KitVersion,
		},
		protocol:  proto,
		module:    cfg.Module,
		goFloor:   cfg.Toolchain.GoFloor,
		goCurrent: cfg.Toolchain.GoCurrent,
		depguard:  depguardEnabled(cfg),
		enforce:   cfg.Enforce,
		owner:     normalizeOwner(o.Owner),
	}
	if err := in.loadProfile(); err != nil {
		return nil, err
	}
	applyConfigThresholds(in, cfg)
	in.resolveDefaultBranch(ctx)
	in.resolveKit()
	toolsText, err := upgradeToolsMod(o.Dir, in)
	if err != nil {
		return nil, err
	}
	in.toolsText = toolsText
	in.pinned = pinnedKit(toolsText)
	return in, nil
}

func normalizeOwner(owner string) string {
	owner = strings.TrimSpace(owner)
	if owner == "" {
		return ""
	}
	return "@" + strings.TrimPrefix(owner, "@")
}

func depguardEnabled(cfg *config.Config) bool {
	d := cfg.Gates.Hygiene.Deps.Depguard
	return d != nil && *d
}

func applyConfigThresholds(in *inputs, cfg *config.Config) {
	if fl := cfg.Gates.Coverage.StatementsFloor; fl != nil {
		in.profile.Gates.Coverage.Floor = *fl
	}
	if cp := cfg.Gates.Crap.Cap; cp != nil {
		in.profile.Gates.Crap.Cap = *cp
	}
}

// upgradeToolsMod bumps only the gotops pin when KitVersion is a release; a
// development build leaves tools/go.mod alone. A missing file gets the init
// template.
func upgradeToolsMod(dir string, in *inputs) (string, error) {
	existing, found, err := existingToolsMod(dir)
	if err != nil {
		return "", err
	}
	if !found {
		return in.freshToolsMod(), nil
	}
	if !in.kitTool {
		return existing, nil
	}
	return bumpGotopsPin(existing, in.o.KitVersion), nil
}

// bumpGotopsPin rewrites the version token of an existing gotops require line
// in place, preserving indentation, comments and every other line. When no
// require line exists it appends the gotops tool and require directives.
func bumpGotopsPin(text, version string) string {
	lines := strings.Split(text, "\n")
	found := false
	for i, line := range lines {
		m := gotopsRequireRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		lines[i] = m[1] + gotopsModule + m[3] + version + m[5]
		found = true
	}
	if found {
		return strings.Join(lines, "\n")
	}
	return appendGotopsPin(text, version)
}

func appendGotopsPin(text, version string) string {
	st := readToolsMod(text)
	var add []string
	if !st.tools[gotopsPackage] {
		add = append(add, "tool "+gotopsPackage)
	}
	if _, ok := st.requires[gotopsModule]; !ok {
		add = append(add, "require "+gotopsModule+" "+version)
	}
	if len(add) == 0 {
		return text
	}
	const note = "// Added by gotops upgrade: the kit's tool pins (GO_TOPS.md §10).\n"
	return strings.TrimRight(text, "\n") + "\n\n" + note + strings.Join(add, "\n") + "\n"
}

func planUpgrade(dir string, o UpgradeOptions, in *inputs, edited []byte) (*upgradePlan, error) {
	p := &upgradePlan{}
	if _, err := p.addIfChanged(dir, "go-tops.yaml", edited); err != nil {
		return nil, err
	}
	if err := planCodeowners(o, in, p); err != nil {
		return nil, err
	}
	if err := planUpgradeTemplates(dir, in, p); err != nil {
		return nil, err
	}
	if _, err := p.addIfChanged(dir, "go-tops.lock", []byte(lockText(in.protocol))); err != nil {
		return nil, err
	}
	toolsChanged, err := p.addIfChanged(dir, "tools/go.mod", []byte(in.toolsText))
	if err != nil {
		return nil, err
	}
	p.toolsChanged = toolsChanged
	if err := planUpgradeMerges(dir, in, p); err != nil {
		return nil, err
	}
	return p, nil
}

func planCodeowners(o UpgradeOptions, in *inputs, p *upgradePlan) error {
	path := filepath.Join(o.Dir, ".github", "CODEOWNERS")
	_, err := os.ReadFile(path)
	switch {
	case err == nil:
		p.kept = append(p.kept, ".github/CODEOWNERS")
		return nil
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	if normalizeOwner(o.Owner) == "" {
		return refuse(".github/CODEOWNERS is absent: pass --owner <handle> (a user or @org/team); a module path names only an organisation and is never derived")
	}
	raw, err := templates.ReadFile("templates/codeowners")
	if err != nil {
		return err
	}
	text, err := in.fill(string(raw))
	if err != nil {
		return fmt.Errorf(".github/CODEOWNERS: %w", err)
	}
	_, err = p.addIfChanged(o.Dir, ".github/CODEOWNERS", []byte(text))
	return err
}

func planUpgradeTemplates(dir string, in *inputs, p *upgradePlan) error {
	for _, tf := range upgradeTemplates {
		raw, err := templates.ReadFile("templates/" + tf.template)
		if err != nil {
			return err
		}
		text, err := in.fill(string(raw))
		if err != nil {
			return fmt.Errorf("%s: %w", tf.path, err)
		}
		if _, err := p.addIfChanged(dir, tf.path, []byte(text)); err != nil {
			return err
		}
	}
	return nil
}

func planUpgradeMerges(dir string, in *inputs, p *upgradePlan) error {
	agents, err := renderAgents(in.o, in)
	if err != nil {
		return err
	}
	if _, err := p.addIfChanged(dir, agentsFile, agents); err != nil {
		return err
	}
	ignore, err := renderGitignore(dir)
	if err != nil {
		return err
	}
	_, err = p.addIfChanged(dir, gitignoreFile, ignore)
	return err
}

func (p *upgradePlan) addIfChanged(dir, rel string, data []byte) (bool, error) {
	same, err := sameFile(dir, rel, data)
	if err != nil || same {
		return false, err
	}
	p.changes = append(p.changes, file{path: rel, data: data})
	return true, nil
}

func sameFile(dir, rel string, data []byte) (bool, error) {
	existing, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return bytes.Equal(existing, data), nil
}
