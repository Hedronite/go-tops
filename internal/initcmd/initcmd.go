// Package initcmd implements `gotops init --class <c>` (GO_TOPS.md §12.1,
// §4.1): it writes the drop-in file set of a Go-TOPS adopter. It runs no gate
// and never writes a baseline.
package initcmd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
)

// Exit codes (§12.2). A refusal is a configuration or custody problem: exit 2.
const (
	ExitOK      = 0
	ExitFailure = 1
	ExitRefused = 2
)

// Options are the inputs of one init run.
type Options struct {
	Class          string
	Dir            string // the module root
	Owner          string // CODEOWNERS owner (required: a user or @org/team)
	Force          bool
	ResetRepoOwned bool   // with Force, also replace repo-owned go-tops.yaml and .github/CODEOWNERS
	Offline        bool   // do not run go mod tidy for tools/go.sum
	Assets         fs.FS  // the kit's embedded files, in repo layout: profiles/, config/
	KitVersion     string // the gotops release; empty or not a release leaves gotops out of tools/go.mod
	// Tidy fills tools/go.sum. Nil runs `go -C tools mod tidy` in Dir.
	Tidy func(context.Context, string) error
}

// refusal is an error that exits 2.
type refusal struct{ msg string }

func (r refusal) Error() string { return r.msg }

func refuse(format string, a ...any) error { return refusal{fmt.Sprintf(format, a...)} }

// Printer is where init prints: cli.Out satisfies it and remembers a lost write.
type Printer interface {
	Printf(format string, a ...any)
}

// Run writes the files and returns the exit code.
func Run(ctx context.Context, o Options, stdout, stderr Printer) int {
	p, err := buildPlan(ctx, o)
	if err != nil {
		stderr.Printf("gotops init: %v\n", err)
		return codeOf(err)
	}
	if err := p.write(o.Dir); err != nil {
		stderr.Printf("gotops init: %v\n", err)
		return ExitFailure
	}
	for _, k := range p.kept {
		stdout.Printf("kept %s (repo-owned; pass --reset-repo-owned with --force to replace it)\n", k)
	}
	for _, f := range p.files {
		stdout.Printf("wrote %s\n", f.path)
	}
	stdout.Printf("wrote %s\n", agentsFile)
	for _, n := range p.notes {
		stdout.Printf("note: %s\n", n)
	}
	stdout.Printf("next: %s\n", nextStep)
	if o.Offline {
		stdout.Printf("note: --offline: tools/go.sum is not written; run go -C tools mod tidy\n")
		stdout.Printf("note: until tools/go.sum exists, the workflow's setup-go cache (cache-dependency-path: go.sum and tools/go.sum) finds no file in a module with no dependencies, and the job can fail at setup\n")
		return ExitOK
	}
	return runTidy(ctx, o, stderr)
}

func codeOf(err error) int {
	if _, ok := errors.AsType[refusal](err); ok {
		return ExitRefused
	}
	return ExitFailure
}

func runTidy(ctx context.Context, o Options, stderr Printer) int {
	tidy := o.Tidy
	if tidy == nil {
		tidy = goModTidy
	}
	if err := tidy(ctx, o.Dir); err != nil {
		stderr.Printf("gotops init: go mod tidy for tools/go.mod: %v\n", err)
		return ExitFailure
	}
	return ExitOK
}

func goModTidy(ctx context.Context, dir string) error {
	// Inside tools/, so the tools module is tidied on its own. From the module root,
	// -modfile=tools/go.mod would read the adopter's packages as packages of the
	// tools module and fail as soon as one imports another.
	cmd := exec.CommandContext(ctx, "go", "-C", "tools", "mod", "tidy")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w\n%s", err, out)
	}
	return nil
}

type file struct {
	path   string
	data   []byte
	merged bool // init adds to the existing file and never replaces it: no --force needed
}

// plan is everything init will write, built and checked before any write.
type plan struct {
	files  []file // every file except AGENTS.md
	agents []byte // the full new AGENTS.md
	kept   []string
	notes  []string
}

const agentsFile = "AGENTS.md"

// nextStep is what follows init (GO_TOPS.md §6.7, §12.1): the first ledger is
// measured on the ledger leg's build, then committed. Under ratchet the gate
// fails until it exists.
const nextStep = "open the pull request: its ubuntu leg is the ledger leg, so it runs gotops baseline --init on its own build, uploads the file as the go-tops-baseline artifact and fails the run; download it and commit .go-tops/baseline.json unchanged, never a ledger written on another build (once the workflow is on the default branch you can also run it by hand, workflow_dispatch). Until that ledger is committed, a local `gotops check` or `gotops gate` exits 2 under ratchet: there is no baseline to read."

func buildPlan(ctx context.Context, o Options) (*plan, error) {
	in, err := gatherInputs(ctx, o)
	if err != nil {
		return nil, err
	}
	files, err := renderFiles(in)
	if err != nil {
		return nil, err
	}
	agents, err := renderAgents(o, in)
	if err != nil {
		return nil, err
	}
	if err := checkConflicts(o, files); err != nil {
		return nil, err
	}
	p := &plan{files: files, agents: agents, notes: in.notes()}
	if o.Force && !o.ResetRepoOwned {
		p.kept, p.files = keepRepoOwned(o.Dir, files)
	}
	return p, nil
}

// keepRepoOwned drops existing repo-owned files from the write set on --force:
// they are the repository's, not the template's, unless --reset-repo-owned
// asks for a full reset.
func keepRepoOwned(dir string, files []file) (kept []string, out []file) {
	for _, f := range files {
		if !repoOwned(f.path) {
			out = append(out, f)
			continue
		}
		if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(f.path))); err == nil {
			kept = append(kept, f.path)
			continue
		}
		out = append(out, f)
	}
	sort.Strings(kept)
	return kept, out
}

// repoOwned reports whether init treats the file as the repository's own on
// --force: go-tops.yaml and .github/CODEOWNERS.
func repoOwned(path string) bool {
	return path == "go-tops.yaml" || path == ".github/CODEOWNERS"
}

// checkConflicts refuses to overwrite an existing file without Force, listing
// every one so a single run says everything.
func checkConflicts(o Options, files []file) error {
	if o.Force {
		return nil
	}
	var existing []string
	for _, f := range files {
		if f.merged {
			continue
		}
		if _, err := os.Lstat(filepath.Join(o.Dir, filepath.FromSlash(f.path))); err == nil {
			existing = append(existing, f.path)
		}
	}
	sort.Strings(existing)
	if len(existing) > 0 {
		return refuse("refusing to overwrite %v without --force; nothing was written", existing)
	}
	return nil
}

func (p *plan) write(dir string) error {
	all := append([]file{{path: agentsFile, data: p.agents}}, p.files...)
	for _, f := range all {
		path := filepath.Join(dir, filepath.FromSlash(f.path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, f.data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
