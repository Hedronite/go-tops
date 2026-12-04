package gate

import (
	"context"
	"fmt"
	"strings"
)

// SurvivorsCustody is the name a run that fails the custody of the survivors
// kind lists in its summary.
const SurvivorsCustody = "survivors"

// CustodyJudge lists what the custody of the survivors kind forbids in this
// tree against the diff base (§6.7): the kind is tier 2 debt, so no layer of a
// merge gate judges it, and it is read under hard as well as under ratchet. A
// non-nil error is a fault that kept it from judging: the run fails.
type CustodyJudge func(ctx context.Context, env *Env) ([]string, error)

// DefaultCustody is the judge a run takes when its Deps name none. The command
// wiring sets it; with none, no custody is judged.
var DefaultCustody CustodyJudge

// custodyStage is the custody judgment of a run that reached its layers.
func (d Deps) custodyStage(ctx context.Context, cfg Config, env *Env, stopped bool) []string {
	judge := d.Custody
	if judge == nil {
		judge = DefaultCustody
	}
	if judge == nil || stopped || (cfg.Enforce != "hard" && cfg.Enforce != "ratchet") {
		return nil
	}
	problems, err := judge(ctx, env)
	if err != nil {
		return []string{err.Error()}
	}
	return problems
}

// custodyText is what the text output says of the problems, one line each.
func custodyText(problems []string) string {
	var b strings.Builder
	for _, p := range problems {
		fmt.Fprintf(&b, "survivors: %s\n", p)
	}
	return b.String()
}
