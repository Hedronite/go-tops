// Package fuzz is the timed fuzzing class layer of GO_TOPS.md §7: one run per
// fuzz function that layers.fuzz.targets names, for a fixed time. A crasher
// fails the layer, and its input is saved under .go-tops/, beside the report.
//
// Importing the package registers the layer with the runner.
package fuzz

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/tests"
)

const (
	// ID is the layer's name in the config and the report.
	ID = "fuzz"
	// DefaultDuration is the -fuzztime of a target when
	// layers.fuzz.timed.duration is not set.
	DefaultDuration = "30s"
	// SavedDir is where a crasher's input is saved, by package and function.
	SavedDir = ".go-tops/fuzz"
)

func init() { gate.Register(Layer{}) }

// Layer is the timed fuzzing layer.
type Layer struct{}

// ID implements gate.Layer.
func (Layer) ID() string { return ID }

// Tier implements gate.Layer: fuzzing is a deep layer.
func (Layer) Tier() int { return 2 }

// Needs implements gate.Layer: fuzzing needs no other layer (§3.5).
func (Layer) Needs() []string { return nil }

// target is one fuzz function and the package that holds it.
type target struct{ pkg, dir, name string }

// Run implements gate.Layer.
func (Layer) Run(ctx context.Context, env *gate.Env) gate.Result {
	cfg := env.Config.Fuzz
	if len(cfg.Targets) == 0 {
		return gate.NoInput("layers.fuzz.targets names no target (§7)")
	}
	targets, stop := resolve(ctx, env, cfg.Targets)
	if stop != nil {
		return *stop
	}
	return fuzzAll(ctx, env, targets, cmp.Or(cfg.Duration, DefaultDuration))
}

// fuzzAll fuzzes every target, each judged: a crasher in one does not stop the
// others.
func fuzzAll(ctx context.Context, env *gate.Env, targets []target, duration string) gate.Result {
	rows := make([]any, 0, len(targets))
	var problems []string
	for _, t := range targets {
		o, stop := fuzzOne(ctx, env, t, duration)
		if stop != nil {
			return *stop
		}
		rows = append(rows, o.row(t))
		if o.problem != "" {
			problems = append(problems, o.problem)
		}
	}
	res := gate.Result{Outcome: gate.Pass, Details: map[string]any{"duration": duration, "targets": rows}}
	if len(problems) > 0 {
		res.Outcome, res.Reason = gate.Fail, strings.Join(problems, "; ")
	}
	return res
}

// resolve lists the fuzz functions the declared targets match, once each and in
// order. The second value is the layer's result when it cannot run: a target
// that cannot be read, a go command that fails, or a target that matches no
// function, which is not-run rather than silently nothing.
func resolve(ctx context.Context, env *gate.Env, specs []string) ([]target, *gate.Result) {
	var all []target
	for _, spec := range specs {
		matched, stop := matches(ctx, env, spec)
		if stop != nil {
			return nil, stop
		}
		if len(matched) == 0 {
			r := gate.NoInput(fmt.Sprintf("layers.fuzz.targets %q matches no Fuzz function (§7)", spec))
			return nil, &r
		}
		all = append(all, matched...)
	}
	slices.SortFunc(all, func(a, b target) int {
		return cmp.Or(strings.Compare(a.pkg, b.pkg), strings.Compare(a.name, b.name))
	})
	return slices.Compact(all), nil
}

// splitSpec splits "<go list package pattern>:<function-name glob>".
func splitSpec(spec string) (pattern, glob string, err error) {
	i := strings.LastIndex(spec, ":")
	if i < 1 || strings.HasPrefix(spec, "-") {
		return "", "", fmt.Errorf("layers.fuzz.targets %q is not <package pattern>:<function-name glob>", spec)
	}
	pattern, glob = spec[:i], spec[i+1:]
	if _, err := path.Match(glob, ""); err != nil {
		return "", "", fmt.Errorf("layers.fuzz.targets %q: bad function-name glob: %w", spec, err)
	}
	return pattern, glob, nil
}

// matches are the fuzz functions of the pattern's packages whose names the glob
// matches. go test lists them, so build constraints apply as in a run.
func matches(ctx context.Context, env *gate.Env, spec string) ([]target, *gate.Result) {
	pattern, glob, err := splitSpec(spec)
	if err != nil {
		r := gate.Failf("%v", err)
		return nil, &r
	}
	dirs, stop := succeed(ctx, env, "go", "list", "-f={{.ImportPath}}\t{{.Dir}}", pattern)
	if stop != nil {
		return nil, stop
	}
	listed, stop := succeed(ctx, env, "go", "test", "-json", "-list=^Fuzz", pattern)
	if stop != nil {
		return nil, stop
	}
	where := packageDirs(dirs.Stdout)
	var out []target
	for _, t := range listedFuncs(listed.Stdout) {
		// The glob was parsed by splitSpec, so Match cannot fail here.
		if ok, err := path.Match(glob, t.name); err == nil && ok {
			t.dir = where[t.pkg]
			out = append(out, t)
		}
	}
	return out, nil
}

// succeed runs one go command that must exit 0 for the layer to go on.
func succeed(ctx context.Context, env *gate.Env, argv ...string) (gate.Output, *gate.Result) {
	out, stop := env.Step(ctx, tests.Env, argv...)
	if stop == nil && out.ExitCode != 0 {
		r := gate.Failf("%s %s exited %d: %s", argv[0], argv[1], out.ExitCode, excerpt(out, 3))
		stop = &r
	}
	return out, stop
}

// packageDirs reads the "<import path>\t<directory>" lines of go list.
func packageDirs(stdout []byte) map[string]string {
	dirs := map[string]string{}
	for line := range strings.SplitSeq(string(stdout), "\n") {
		if pkg, dir, ok := strings.Cut(line, "\t"); ok {
			dirs[pkg] = dir
		}
	}
	return dirs
}

var fuzzNameRE = regexp.MustCompile(`^(Fuzz[\p{L}\p{Nd}_]*)\n$`)

// listedFuncs reads the fuzz function names of a `go test -json -list` stream.
func listedFuncs(stdout []byte) []target {
	var out []target
	sc := bufio.NewScanner(bytes.NewReader(stdout))
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		var e struct{ Action, Package, Output string }
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Action != "output" {
			continue
		}
		if m := fuzzNameRE.FindStringSubmatch(e.Output); m != nil {
			out = append(out, target{pkg: e.Package, name: m[1]})
		}
	}
	return out
}

// outcome is what one target's run came to.
type outcome struct {
	execs    int64
	crashers []string // saved inputs, as slash paths from the repository root
	problem  string
}

// row is the target's entry in the report.
func (o outcome) row(t target) map[string]any {
	row := map[string]any{"package": t.pkg, "name": t.name, "outcome": string(gate.Pass), "execs": o.execs}
	if o.problem != "" {
		row["outcome"] = string(gate.Fail)
	}
	if len(o.crashers) > 0 {
		row["crashers"] = o.crashers
	}
	return row
}

// fuzzOne runs one target and moves any input the run added to the seed corpus
// out of the source tree, under SavedDir.
func fuzzOne(ctx context.Context, env *gate.Env, t target, duration string) (outcome, *gate.Result) {
	rel, err := packageRel(env.Dir, t.dir)
	if err != nil {
		r := gate.Failf("%s: %v", t.pkg, err)
		return outcome{}, &r
	}
	before, err := snapshot(filepath.Join(t.dir, "testdata", "fuzz", t.name))
	if err != nil {
		r := gate.Failf("%s.%s: cannot read the seed corpus: %v", t.pkg, t.name, err)
		return outcome{}, &r
	}
	out, stop := env.Step(ctx, tests.Env,
		"go", "test", "-run=^$", "-fuzz=^"+t.name+"$", "-fuzztime="+duration, t.pkg)
	if stop != nil {
		return outcome{}, stop
	}
	saved := path.Join(SavedDir, rel, t.name)
	names, err := before.moveNew(filepath.Join(env.Dir, filepath.FromSlash(saved)))
	if err != nil {
		r := gate.Failf("%s.%s: cannot save the crasher: %v", t.pkg, t.name, err)
		return outcome{}, &r
	}
	o := outcome{execs: executions(out.Stdout)}
	for _, n := range names {
		o.crashers = append(o.crashers, path.Join(saved, n))
	}
	o.problem = o.judge(t, out)
	return o, nil
}

// judge says what is wrong with one target's run, or "". A run that exits 0
// without having executed the target proved nothing.
func (o outcome) judge(t target, out gate.Output) string {
	id := t.pkg + "." + t.name
	switch {
	case out.ExitCode == 0 && o.execs > 0:
		return ""
	case out.ExitCode == 0:
		return id + ": go test reported no fuzz execution"
	case len(o.crashers) > 0:
		return fmt.Sprintf("%s failed, input saved to %s: %s", id, strings.Join(o.crashers, ", "), excerpt(out, 3))
	}
	return fmt.Sprintf("%s failed: %s", id, excerpt(out, 3))
}

var execsRE = regexp.MustCompile(`(?m)^fuzz: elapsed: .*\bexecs: (\d+) `)

// executions is the count of the last status line go test printed.
func executions(stdout []byte) int64 {
	all := execsRE.FindAllSubmatch(stdout, -1)
	if len(all) == 0 {
		return 0
	}
	n, err := strconv.ParseInt(string(all[len(all)-1][1]), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// excerpt is the first n lines that say something: the fuzzer's status lines,
// package headers and blank lines left out.
func excerpt(out gate.Output, n int) string {
	var kept []string
	for line := range strings.SplitSeq(string(out.Stdout)+"\n"+string(out.Stderr), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "fuzz: ") || strings.HasPrefix(line, "#") {
			continue
		}
		kept = append(kept, line)
		if len(kept) == n {
			break
		}
	}
	return strings.Join(kept, " | ")
}

// packageRel is the package directory as a slash path from the repository root.
func packageRel(root, dir string) (string, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, dir)
	if err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("the package directory is outside the repository")
	}
	return filepath.ToSlash(rel), nil
}

// corpus is a target's seed corpus directory as it was before a run: go test
// writes a crasher into it.
type corpus struct {
	dir  string
	had  []string // the inputs it held
	made []string // the directories a run would create, deepest first
}

func snapshot(dir string) (corpus, error) {
	c := corpus{dir: dir}
	for _, d := range []string{dir, filepath.Dir(dir), filepath.Dir(filepath.Dir(dir))} {
		_, err := os.Stat(d)
		if errors.Is(err, fs.ErrNotExist) {
			c.made = append(c.made, d)
		} else if err != nil {
			return corpus{}, err
		}
	}
	var err error
	c.had, err = files(dir)
	return c, err
}

// files are the names in a directory, none when it does not exist.
func files(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names, nil
}

// moveNew moves every input the run added into saved and removes the
// directories the run created, so the source tree is left as it was. It returns
// the names it moved.
func (c corpus) moveNew(saved string) ([]string, error) {
	after, err := files(c.dir)
	if err != nil {
		return nil, err
	}
	var moved []string
	for _, name := range after {
		if slices.Contains(c.had, name) {
			continue
		}
		if err := move(filepath.Join(c.dir, name), saved); err != nil {
			return nil, err
		}
		moved = append(moved, name)
	}
	return moved, removeEmpty(c.made)
}

// move puts the file into the directory, which it creates.
func move(file, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.Rename(file, filepath.Join(dir, filepath.Base(file)))
}

// removeEmpty removes those of the directories that exist and hold nothing.
func removeEmpty(dirs []string) error {
	for _, d := range dirs {
		names, err := files(d)
		if err != nil {
			return err
		}
		if len(names) > 0 {
			continue
		}
		if err := os.Remove(d); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}
