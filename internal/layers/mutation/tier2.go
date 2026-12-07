package mutation

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/gobuild"
	"github.com/Hedronite/go-tops/internal/mutate"
)

// shownProblems is how many files a failed tier 2 run names in its reason.
const shownProblems = 5

// runWhole is the layer at --max-tier 2 (§6.4): the whole module in place of
// the diff, run here or read from shard results, and judged per file against
// the survivors kind of the baseline (§6.7).
func runWhole(ctx context.Context, env *gate.Env, build gobuild.Build) gate.Result {
	ev, err := Whole(ctx, env, build)
	if err != nil {
		if errors.Is(err, gate.ErrToolMissing) || errors.Is(err, gate.ErrNotFound) {
			return gate.MissingTool("go", err)
		}
		return failure(err)
	}
	var allow mutate.Allowance
	if mutate.DefaultAllowance != nil {
		if allow, err = mutate.DefaultAllowance(ctx, env.Dir, build); err != nil {
			return failure(err)
		}
	}
	return judgeWhole(ev, allow, env.FirstRecord)
}

// Whole evaluates a tier 2 run: every production line, with the outcomes of
// the engine or, with env.MutationShards, of the shards under that directory.
// `baseline --kind survivors` records what it returns.
func Whole(ctx context.Context, env *gate.Env, build gobuild.Build) (mutate.Evaluation, error) {
	whole, err := mutate.WholeModule(ctx, env.Exec, env.Dir, build)
	if err != nil {
		return mutate.Evaluation{}, err
	}
	outcomes, err := wholeOutcomes(ctx, env, whole, build)
	if err != nil {
		return mutate.Evaluation{}, err
	}
	return mutate.Evaluate(env.Config.Mutation, env.Config.Exemptions, whole, env.Dir, time.Now(), outcomes)
}

func wholeOutcomes(ctx context.Context, env *gate.Env, whole mutate.DiffResult, build gobuild.Build) ([]mutate.FileOutcome, error) {
	if env.MutationShards == "" {
		return mutate.Outcomes(ctx, *env, whole, build, mutate.OverlayOptions{MaxRSSMB: env.Config.Mutation.MaxRSSMB})
	}
	root := env.MutationShards
	if !filepath.IsAbs(root) {
		root = filepath.Join(env.Dir, root)
	}
	shards, err := mutate.ReadShards(root)
	if err != nil {
		return nil, err
	}
	return mutate.Merge(env.Dir, shards, whole, build)
}

// judgeWhole judges the survivors of a tier 2 run per file: no more than the
// entry of each, or, for a provisional record, exactly what the record says.
// unexplained_survivors_max binds tier 1 only.
func judgeWhole(ev mutate.Evaluation, allow mutate.Allowance, firstRecord bool) gate.Result {
	problems := allow.Over(ev)
	if firstRecord {
		problems = allow.Differs(ev)
	}
	for _, p := range ev.ExemptionProblems {
		problems = append(problems, p.Message)
	}
	res := gate.Result{Outcome: gate.Pass, Details: ev.Details()}
	parts := []string{"whole module", countNote(ev)}
	if ev.NotMeasured > 0 {
		parts = append(parts, fmt.Sprintf("%d not measured under build tags", ev.NotMeasured))
	}
	if ev.TimedOut > 0 {
		parts = append(parts, fmt.Sprintf("%d timed out", ev.TimedOut))
	}
	if allow.OtherBuild != "" {
		parts = append(parts, "the survivors entries apply to the ledger build only ("+allow.OtherBuild+")")
	}
	if firstRecord {
		parts = append(parts, "checking the provisional survivors record")
	}
	if len(problems) > 0 {
		res.Outcome = gate.Fail
		shown := problems[:min(len(problems), shownProblems)]
		if more := len(problems) - len(shown); more > 0 {
			shown = append(shown[:len(shown):len(shown)], fmt.Sprintf("and %d more", more))
		}
		parts = append(parts, shown...)
	}
	res.Reason = strings.Join(parts, "; ")
	return res
}
