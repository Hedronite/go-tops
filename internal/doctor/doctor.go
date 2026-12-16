// Package doctor is `gotops doctor` (GO_TOPS.md §12.1): it diagnoses the
// environment the gate runs in and changes nothing.
package doctor

import (
	"context"
	"fmt"
	"go/version"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/Hedronite/go-tops/internal/lock"
)

// FloorGo is the language floor of the protocol (§2), as a go/version name.
const FloorGo = "go1.26"

// Status is the verdict on one check.
type Status string

// The statuses. Fail carries the exit code the problem maps to in §12.2.
const (
	OK   Status = "ok"
	Warn Status = "warn"
	Fail Status = "fail"
)

// Check is one diagnosis. Exit is the code a Fail maps to: 1 for a missing
// tool, 2 for a pin that does not match the lock, 3 for an environment error.
type Check struct {
	Name   string
	Status Status
	Detail string
	Exit   int
}

// Env is what doctor reads: the repository, the environment and the commands.
type Env struct {
	Dir      string
	Getenv   func(string) string
	Run      lock.Runner
	LookPath func(string) (string, error)
}

func (e Env) withDefaults() Env {
	if e.Getenv == nil {
		e.Getenv = os.Getenv
	}
	if e.Run == nil {
		e.Run = func(ctx context.Context, dir string, argv ...string) (string, error) {
			cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
			cmd.Dir = dir
			out, err := cmd.Output()
			return string(out), err
		}
	}
	if e.LookPath == nil {
		e.LookPath = exec.LookPath
	}
	return e
}

// Run performs every check and returns them in order.
func Run(ctx context.Context, e Env) []Check {
	e = e.withDefaults()
	var l *lock.Lock
	if got, err := lock.LoadDir(e.Dir); err == nil {
		l = got
	}
	out := []Check{goVersion(ctx, e, l), cCompiler(ctx, e), cgoState(ctx, e)}
	out = append(out, tools(ctx, e, l)...)
	return append(out, goflags(e), gotoolchain(e))
}

// ExitCode maps the checks to an exit code: 2 for a pin mismatch, else 3 for
// an environment error, else 1 for a missing tool, else 0. Warnings never fail.
func ExitCode(cs []Check) int {
	for _, code := range []int{2, 3, 1} {
		for _, c := range cs {
			if c.Status == Fail && c.Exit == code {
				return code
			}
		}
	}
	return 0
}

// floor is the oldest language version the run may use and how a message names it:
// the protocol's (§2), or the go_floor of go-tops.yaml when that is higher.
type floor struct{ lang, label string }

func floorOf(dir string) floor {
	f := floor{FloorGo, "the language floor " + FloorGo + " (§2)"}
	data, err := os.ReadFile(filepath.Join(dir, "go-tops.yaml"))
	if err != nil {
		return f
	}
	var doc struct {
		Toolchain struct {
			GoFloor string `yaml:"go_floor"`
		} `yaml:"toolchain"`
	}
	if yaml.Unmarshal(data, &doc) != nil || !version.IsValid("go"+doc.Toolchain.GoFloor) {
		return f
	}
	if lang := version.Lang("go" + doc.Toolchain.GoFloor); version.Compare(lang, f.lang) > 0 {
		return floor{lang, "go_floor " + doc.Toolchain.GoFloor + " of go-tops.yaml"}
	}
	return f
}

func goVersion(ctx context.Context, e Env, l *lock.Lock) Check {
	out, err := e.Run(ctx, e.Dir, "go", "env", "GOVERSION")
	if err != nil {
		return Check{"go", Fail, "go is not usable: " + err.Error(), 3}
	}
	got := strings.TrimSpace(out)
	release, _, _ := strings.Cut(got, " ") // GOVERSION may carry experiments: "go1.27.4 X:boringcrypto"
	if !version.IsValid(release) {
		return Check{"go", Fail, fmt.Sprintf("go env GOVERSION says %q, not a Go version", got), 3}
	}
	fl := floorOf(e.Dir)
	if version.Compare(version.Lang(release), fl.lang) < 0 {
		return Check{"go", Fail, fmt.Sprintf("%s is below %s", got, fl.label), 3}
	}
	switch {
	case l == nil:
		return Check{"go", Warn, got + ": no valid go-tops.lock here, so the pin is not checked", 0}
	case got != l.Toolchain:
		return Check{"go", Fail, fmt.Sprintf("%s is running, the lock pins %s (a different patch release passes silently under GOTOOLCHAIN=local)", got, l.Toolchain), 2}
	}
	return Check{"go", OK, got + ", the pin and above " + fl.label, 0}
}

// cCompiler finds the C compiler cgo needs: the -race detector, and so every
// test run of the gate, requires cgo.
func cCompiler(ctx context.Context, e Env) Check {
	cc := strings.TrimSpace(e.Getenv("CC"))
	if cc == "" {
		if out, err := e.Run(ctx, e.Dir, "go", "env", "CC"); err == nil {
			cc = strings.TrimSpace(out)
		}
	}
	if cc == "" {
		cc = "cc"
	}
	prog := strings.Fields(cc)
	if len(prog) == 0 {
		return Check{"c-compiler", Fail, "CC is blank: cgo needs a C compiler for -race", 3}
	}
	path, err := e.LookPath(prog[0])
	if err != nil {
		return Check{"c-compiler", Fail, fmt.Sprintf("no C compiler: %s is not on PATH; the gate runs tests with CGO_ENABLED=1 and -race", prog[0]), 3}
	}
	return Check{"c-compiler", OK, path, 0}
}

func cgoState(ctx context.Context, e Env) Check {
	out, err := e.Run(ctx, e.Dir, "go", "env", "CGO_ENABLED")
	if err != nil {
		return Check{"cgo", Warn, "cannot read CGO_ENABLED: " + err.Error(), 0}
	}
	switch got := strings.TrimSpace(out); got {
	case "1":
		return Check{"cgo", OK, "CGO_ENABLED=1", 0}
	default:
		return Check{"cgo", Warn, "CGO_ENABLED=" + got + " here; the gate sets CGO_ENABLED=1 for its test run, a build of your own needs it for -race", 0}
	}
}

// tools checks that each pinned tool can be found: a module tool through the
// Go tool command, a downloaded binary in .go-tops/bin or on PATH. Whether it
// is the pinned version is `gotops lock --verify`.
func tools(ctx context.Context, e Env, l *lock.Lock) []Check {
	var out []Check
	if l != nil {
		for _, b := range l.Binaries {
			out = append(out, binaryCheck(e, l, b.Name))
		}
	}
	data, err := os.ReadFile(filepath.Join(e.Dir, "tools", "go.mod"))
	if err != nil {
		return out
	}
	mods, err := lock.ParseToolsMod(data)
	if err != nil {
		return append(out, Check{"tools/go.mod", Fail, err.Error(), 2})
	}
	for _, t := range mods {
		out = append(out, moduleCheck(ctx, e, t))
	}
	return out
}

// binaryCheck finds a downloaded binary and checks it against the lock for this
// platform, as the gate does before it runs one: a binary the lock refuses is a pin
// mismatch (exit 2) however it got there.
func binaryCheck(e Env, l *lock.Lock, name string) Check {
	p, ok := lock.BinaryPath(lock.VerifyOptions{Dir: e.Dir, LookPath: e.LookPath}, name)
	if !ok {
		return Check{name, Fail, "neither in .go-tops/bin nor on PATH (tool-missing)", 1}
	}
	if err := l.VerifyBinary(name, p, lock.HostPlatform()); err != nil {
		return Check{name, Fail, err.Error(), 2}
	}
	return Check{name, OK, p, 0}
}

func moduleCheck(ctx context.Context, e Env, t lock.ModuleTool) Check {
	if _, err := e.Run(ctx, e.Dir, "go", "tool", "-modfile=tools/go.mod", "-n", t.Name); err != nil {
		return Check{t.Name, Fail, "not a tool of tools/go.mod, or its modules are missing (tool-missing): " + err.Error(), 1}
	}
	return Check{t.Name, OK, t.Module + " " + t.Version + " (tools/go.mod)", 0}
}

// goflags warns about GOFLAGS entries that change what the gate measures: the
// gate sets its own flags, and these edit go.mod or the test run.
func goflags(e Env) Check {
	flags := strings.TrimSpace(e.Getenv("GOFLAGS"))
	if flags == "" {
		return Check{"GOFLAGS", OK, "unset", 0}
	}
	var risky []string
	for _, f := range strings.Fields(flags) {
		for _, p := range []string{"-mod=", "-modfile=", "-tags", "-race", "-cover", "-count", "-shuffle", "-ldflags", "-gcflags"} {
			if strings.HasPrefix(f, p) {
				risky = append(risky, f)
			}
		}
	}
	if len(risky) > 0 {
		return Check{"GOFLAGS", Warn, "sets " + strings.Join(risky, " ") + ": it can change what the gate builds or measures", 0}
	}
	return Check{"GOFLAGS", OK, flags, 0}
}

func gotoolchain(e Env) Check {
	switch v := strings.TrimSpace(e.Getenv("GOTOOLCHAIN")); v {
	case "local":
		return Check{"GOTOOLCHAIN", OK, "local: the go command uses the toolchain it ships with, and the gate checks it against the pin", 0}
	case "":
		return Check{"GOTOOLCHAIN", Warn, "unset: the go command may download another toolchain; the gate checks GOVERSION against the pin either way", 0}
	default:
		return Check{"GOTOOLCHAIN", Warn, v + ": the go command may switch toolchain; the gate checks GOVERSION against the pin", 0}
	}
}
