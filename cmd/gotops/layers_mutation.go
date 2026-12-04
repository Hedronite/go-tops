package main

import (
	"context"
	"path/filepath"
	"time"

	"github.com/Hedronite/go-tops/internal/baseline"
	"github.com/Hedronite/go-tops/internal/gobuild"

	_ "github.com/Hedronite/go-tops/internal/layers/mutation"
	"github.com/Hedronite/go-tops/internal/mutate"
	"github.com/Hedronite/go-tops/internal/survivors"
)

// The mutation layer judges survivors against the ledger of §6.4.
func init() {
	mutate.DefaultLedger = loadLedger
	mutate.DefaultAllowance = survivorsAllowance
}

// survivorsAllowance is what the baseline's survivors kind allows a tier 2 run
// of this build (§6.7). The entries are the ledger build's: any other run
// holds the kind at its hard form.
func survivorsAllowance(ctx context.Context, dir string, build gobuild.Build) (mutate.Allowance, error) {
	_, _, rel, err := loadBaselineConfig(ctx, dir)
	if err != nil {
		return mutate.Allowance{}, err
	}
	f, exists, err := readLedger(filepath.Join(dir, filepath.FromSlash(rel)), rel)
	switch {
	case err != nil:
		return mutate.Allowance{}, err
	case !exists || f.Ledger.Survivors == nil:
		return mutate.Allowance{}, nil
	case !build.Equal(f.Build):
		return mutate.Allowance{OtherBuild: baseline.DescribeBuild(f.Build)}, nil
	}
	return mutate.Allowance{Recorded: true, Files: f.Ledger.Survivors, TimedOut: f.SurvivorsTimedOut}, nil
}

// ledgerOn is a ledger as the gate judges it on one day.
type ledgerOn struct {
	ledger survivors.Ledger
	today  time.Time
}

func (l ledgerOn) Explains(k mutate.SurvivorKey) bool { return l.ledger.Explains(k, l.today) }

func loadLedger(dir, rel string, today time.Time) (mutate.Ledger, error) {
	l, err := survivors.Load(dir, rel)
	if err != nil {
		return nil, err
	}
	return ledgerOn{ledger: l, today: today}, nil
}
