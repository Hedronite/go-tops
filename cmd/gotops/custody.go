package main

import (
	"context"
	"path/filepath"

	"github.com/Hedronite/go-tops/internal/baseline"
	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/ratchet"
)

// Wiring the custody of the survivors kind into the runner (§6.7).
func init() { gate.DefaultCustody = survivorsCustody }

// survivorsCustody compares the baseline in the tree with its copy at the diff
// base, on the ledger leg. A repository with no baseline anywhere has nothing
// to hold.
func survivorsCustody(ctx context.Context, env *gate.Env) ([]string, error) {
	rel := env.Config.BaselinePath
	if rel == "" {
		return nil, nil
	}
	cur, exists, err := readLedger(filepath.Join(env.Dir, filepath.FromSlash(rel)), rel)
	if err != nil {
		return nil, err
	}
	base := ratchet.ReadBase(ctx, env.Dir, env.Config.BaseRef(env.Base), rel)
	if base.Err != nil {
		if !exists {
			return nil, nil
		}
		return nil, base.Err
	}
	var was, now *baseline.File
	if base.Ledger != nil {
		f := base.Ledger.File()
		was = &f
	}
	if exists {
		build, err := runBuild(ctx, env.Dir)
		if err != nil {
			return nil, err
		}
		if !build.Equal(cur.Build) {
			return nil, nil // only the ledger leg judges
		}
		now = &cur
	}
	return baseline.SurvivorsCustody(was, now, env.Config.Enforce == "hard"), nil
}
