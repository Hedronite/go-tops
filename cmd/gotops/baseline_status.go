package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Hedronite/go-tops/internal/baseline"
	"github.com/Hedronite/go-tops/internal/cli"
	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/mutation"
	"github.com/Hedronite/go-tops/internal/ratchet"
)

// Exit codes of `baseline --status`: the answer to "is a write due?".
const (
	statusDue     = 0 // a first ledger, law rows or a survivors record is due
	statusNotDue  = 1 // present, deleted or not-ratchet
	statusUnknown = 2 // the base cannot be read, or the configuration is invalid
)

// statusLine is the one JSON line `baseline --status` prints. Base is null when
// the answer did not need the diff base; Build is this run's build, set when a
// write is due; Laws are the laws whose rows are due; Reason says why a run
// could not tell.
type statusLine struct {
	State   string          `json:"state"`
	Path    string          `json:"path,omitempty"`
	BaseRef string          `json:"base_ref,omitempty"`
	Tree    bool            `json:"tree"`
	Base    *bool           `json:"base"`
	Build   *baseline.Build `json:"build,omitempty"`
	Laws    []string        `json:"laws,omitempty"`
	Reason  string          `json:"reason,omitempty"`
}

// runStatus prints the status line and returns its exit code. It reads the tree
// and git and writes nothing.
func runStatus(ctx context.Context, env cli.Env, a baselineArgs) int {
	line, code := status(ctx, a)
	out, err := json.Marshal(line)
	if err != nil {
		env.Stderr.Printf("gotops baseline: %v\n", err)
		return baselineEnv
	}
	env.Stdout.Printf("%s\n", out)
	return code
}

func status(ctx context.Context, a baselineArgs) (statusLine, int) {
	dir, err := os.Getwd()
	if err != nil {
		return cannotTell(statusLine{}, err.Error())
	}
	cfg, _, rel, err := loadBaselineConfig(ctx, dir)
	if err != nil {
		return cannotTell(statusLine{}, err.Error())
	}
	line := statusLine{Path: rel, BaseRef: cfg.BaseRef(a.base)}
	sw, set := cfg.Layers[mutation.ID]
	mutationOn := !set || sw.Enabled
	switch treeState(ctx, cfg.Enforce, dir, rel) {
	case "advisory":
		line.State = "not-ratchet"
		return line, statusNotDue
	case "present":
		return presentOrDue(ctx, dir, line, cfg, mutationOn)
	case "deleted":
		line.State = "deleted"
		return line, statusNotDue
	}
	return noLedger(ctx, dir, line, cfg.Enforce, mutationOn)
}

// treeState is what the tree and HEAD say: advisory writes no ledger, a ledger
// in the tree is present, and one the head tracks that the tree lost is deleted
// (`baseline --init` refuses it too). "" means neither has one.
func treeState(ctx context.Context, enforce, dir, rel string) string {
	if enforce == "advisory" {
		return "advisory"
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err == nil {
		return "present"
	}
	if trackedAtHead(ctx, dir, rel) {
		return "deleted"
	}
	return ""
}

// presentOrDue answers for a tree that has a ledger. Law rows are due first,
// under ratchet, when the class has a judged law the ledger does not hold; then
// the survivors record, when the mutation gate is on and the ledger lacks the
// kind, under ratchet or hard. Otherwise the ledger is present under ratchet,
// and under hard no write is due.
func presentOrDue(ctx context.Context, dir string, line statusLine, cfg gate.Config, mutationOn bool) (statusLine, int) {
	line.Tree = true
	ratchetOn := cfg.Enforce == "ratchet"
	if ratchetOn || mutationOn {
		f, _, err := readLedger(filepath.Join(dir, filepath.FromSlash(line.Path)), line.Path)
		if err != nil {
			return cannotTell(line, err.Error())
		}
		if ratchetOn {
			line.Laws = lawsDue(f, cfg.Class)
		}
		switch {
		case len(line.Laws) > 0:
			return due(ctx, dir, line, "law-rows-due")
		case mutationOn && f.Ledger.Survivors == nil:
			return due(ctx, dir, line, "survivors-due")
		}
	}
	line.State = "present"
	if !ratchetOn {
		line.State, line.Tree = "not-ratchet", false
	}
	return line, statusNotDue
}

// noLedger reads the diff base as the ratchet does. A base that has the ledger
// the tree lacks is a deletion, which is not a reset. A base with none makes
// the first ledger due under ratchet, and under hard the survivors record when
// the mutation gate is on.
func noLedger(ctx context.Context, dir string, line statusLine, enforce string, mutationOn bool) (statusLine, int) {
	if enforce != "ratchet" && !mutationOn {
		line.State = "not-ratchet"
		return line, statusNotDue
	}
	b := ratchet.ReadBase(ctx, dir, line.BaseRef, line.Path)
	if b.Err != nil {
		return cannotTell(line, b.Err.Error())
	}
	has := b.Ledger != nil
	line.Base = &has
	switch {
	case has:
		line.State = "deleted"
		return line, statusNotDue
	case enforce != "ratchet":
		return due(ctx, dir, line, "survivors-due")
	}
	return due(ctx, dir, line, "first-ledger-due")
}

// due is a state with a write to make, which names this run's build.
func due(ctx context.Context, dir string, line statusLine, state string) (statusLine, int) {
	build, err := runBuild(ctx, dir)
	if err != nil {
		return cannotTell(line, "read the build: "+err.Error())
	}
	if build.Tags == nil {
		build.Tags = []string{}
	}
	line.State, line.Build = state, &build
	return line, statusDue
}

func cannotTell(line statusLine, reason string) (statusLine, int) {
	line.State, line.Reason = "error", reason
	return line, statusUnknown
}
