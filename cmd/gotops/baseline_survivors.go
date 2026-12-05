package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/Hedronite/go-tops/internal/baseline"
	"github.com/Hedronite/go-tops/internal/cli"
	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/mutation"
)

// survivorsKind is the one value of --kind: the ledger kind fed by tier 2.
const survivorsKind = "survivors"

// measureSurvivors runs the tier 2 mutation, or reads its shards, and returns
// what the survivors kind records. It is a seam: the default runs the engine.
var measureSurvivors = func(ctx context.Context, env *gate.Env, build baseline.Build) (baseline.Survivors, error) {
	ev, err := mutation.Whole(ctx, env, build)
	if err != nil {
		return baseline.Survivors{}, err
	}
	if len(ev.ExemptionProblems) > 0 {
		return baseline.Survivors{}, errors.New(ev.ExemptionProblems[0].Message)
	}
	return baseline.Survivors{Files: ev.UnexplainedByFile(), TimedOut: ev.TimedOutKeys}, nil
}

// survivorsMain is `baseline --kind survivors` in its three modes (§6.7).
func survivorsMain(ctx context.Context, env cli.Env, a baselineArgs) error {
	r, exists, err := openSurvivors(ctx, env, a)
	if err != nil {
		return err
	}
	run, err := measureSurvivors(ctx, &gate.Env{Dir: r.dir, Config: r.cfg, Exec: gate.OS{}, MutationShards: a.shards}, r.build)
	if err != nil {
		return bfail(baselineRefused, "the tier 2 mutation run did not finish, so nothing is recorded: %v", err)
	}
	next, err := r.nextSurvivors(ctx, exists, run)
	if err != nil {
		return err
	}
	if err := writeLedger(r.path, baseline.Marshal(next)); err != nil {
		return err
	}
	total := 0
	for _, n := range next.Ledger.Survivors {
		total += n
	}
	r.env.Stdout.Printf("%s written: survivors %d in %d file(s), %d timed-out key(s). Commit it unchanged.\n",
		r.rel, total, len(next.Ledger.Survivors), len(next.SurvivorsTimedOut))
	return nil
}

// openSurvivors loads the configuration and the baseline and refuses, before
// the long run, what the write could not do.
func openSurvivors(ctx context.Context, env cli.Env, a baselineArgs) (*baselineRun, bool, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, false, bfail(baselineEnv, "%v", err)
	}
	cfg, acks, rel, err := loadBaselineConfig(ctx, dir)
	if err != nil {
		return nil, false, err
	}
	if cfg.Enforce == "advisory" {
		return nil, false, bfail(baselineRefused, "refused under enforce: advisory: the baseline cannot be written (GO_TOPS.md §6.7)")
	}
	if sw, ok := cfg.Layers[mutation.ID]; ok && !sw.Enabled {
		return nil, false, bfail(baselineRefused, "the mutation gate is off, so there are no survivors to record")
	}
	r := &baselineRun{env: env, a: a, dir: dir, rel: rel, path: filepath.Join(dir, filepath.FromSlash(rel)), acks: acks, cfg: cfg}
	old, exists, err := readLedger(r.path, rel)
	if err != nil {
		return nil, false, err
	}
	r.old = old
	if why := survivorsRefusal(a, old, exists, trackedAtHead(ctx, dir, rel)); why != "" {
		return nil, false, bfail(baselineRefused, "%s %s", rel, why)
	}
	if exists {
		if err := r.requireClean(ctx); err != nil {
			return nil, false, err
		}
	}
	return r, exists, r.checkSurvivorsLeg(ctx, exists)
}

// survivorsRefusal says why the mode cannot write this baseline, or "".
func survivorsRefusal(a baselineArgs, old baseline.File, exists, tracked bool) string {
	recorded := exists && old.Ledger.Survivors != nil
	switch {
	case a.init && recorded:
		return "already records the survivors kind: a later write is `gotops baseline --kind survivors`"
	case a.init && !exists && tracked:
		return "is deleted from the tree but tracked at HEAD: deleting the file is not a reset"
	case !a.init && !recorded:
		return "records no survivors kind: record it with `gotops baseline --init --kind survivors`"
	}
	return ""
}

// checkSurvivorsLeg refuses a write from any run but the ledger leg. With no
// baseline yet, this run's build becomes the ledger's.
func (r *baselineRun) checkSurvivorsLeg(ctx context.Context, exists bool) error {
	build, err := runBuild(ctx, r.dir)
	if err != nil {
		return bfail(baselineEnv, "read the build: %v", err)
	}
	r.build = build
	if exists && !build.Equal(r.old.Build) {
		return bfail(baselineRefused, "this run's build (%s) is not the ledger build (%s): the baseline is written only on the ledger leg (GO_TOPS.md §6.7)", baseline.DescribeBuild(build), baseline.DescribeBuild(r.old.Build))
	}
	return nil
}

// nextSurvivors is the baseline the mode writes. Recording the kind where there
// is no baseline also measures judged_laws, which every baseline records.
func (r *baselineRun) nextSurvivors(ctx context.Context, exists bool, run baseline.Survivors) (baseline.File, error) {
	var next baseline.File
	var err error
	switch {
	case r.a.init && exists:
		next, err = baseline.InitSurvivors(&r.old, baseline.Measure{}, run)
	case r.a.init:
		var m baseline.Measure
		if m, err = measure(ctx, r.dir, r.cfg, r.acks, r.build); err != nil {
			return next, err
		}
		next, err = baseline.InitSurvivors(nil, m, run)
	case r.a.accept:
		next, err = baseline.AcceptSurvivors(r.old, run, r.a.reason, r.a.owner)
	default:
		next, err = baseline.LowerSurvivors(r.old, run)
	}
	if err != nil {
		return next, refusal(err)
	}
	return next, nil
}
