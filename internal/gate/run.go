package gate

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Hedronite/go-tops/internal/lawpass"
	"github.com/Hedronite/go-tops/internal/laws"
	"github.com/Hedronite/go-tops/internal/report"
)

// LawsLayer is the name `--only` takes for the laws layer. It is not a
// registered Layer: the report keeps laws apart from layers (§12.3).
const LawsLayer = "laws"

// Options are the flags of `gotops gate` (§12.1).
type Options struct {
	MaxTier int
	// MutationShards is the directory of shard results a tier 2 run reads
	// instead of running the mutation engine (§6.4).
	MutationShards string
	// FirstRecord applies the check of a provisional survivors record (§6.7).
	FirstRecord bool
	FailFast    bool
	DryRun      bool
	// Only names the layers requested with --only. Values may repeat and hold
	// comma-separated names; they are split, trimmed and normalized to plan
	// order before the run. Empty means the full range. "laws" is a boolean
	// include and "ratchet" is not a layer.
	Only []string
	Base string
}

// Deps are the run's collaborators. Zero values take the real ones.
type Deps struct {
	Dir         string
	Layers      []Layer // default: Layers()
	Exec        Executor
	Tools       Resolver
	CI          bool // CI=true: refuse --dry-run and a partial range (§3.4 rule 6)
	Now         func() time.Time
	ToolVersion string
	// Laws judges the laws layer; default laws.Judge.
	Laws func(laws.Input) []laws.Result
	// LawPass runs the delegated law lint pass; default lawpass.Run.
	LawPass func(context.Context, *Env) (lawpass.LintResult, error)
	// LawsRun runs fact laws and analyzers; default laws.Run.
	LawsRun func(context.Context, string, string) (laws.RunnerResult, error)
	// ScanAcks counts //tops:ack and acks.yaml; wired from cmd/gotops to avoid an import cycle.
	ScanAcks func(dir, ackPath string) (laws.FileCounts, error)
	// Ratchet judges the run against the debt ledger under enforce: ratchet
	// (§6.7); default DefaultRatchet. See ratchet.go.
	Ratchet RatchetJudge
	// Custody judges the survivors kind under hard and ratchet (§6.7); default
	// DefaultCustody. See custody.go.
	Custody CustodyJudge
}

// BinaryVerifier builds the verify hook of the default ToolResolver for a
// repository: it checks a downloaded binary against go-tops.lock for the host
// platform before the binary runs (§10). It is nil until the command wiring
// sets it from internal/lock, so the runner does not import the lock.
var BinaryVerifier func(dir string) func(name, path string) error

// Run is the result of a gate run that got as far as a plan.
type Run struct {
	Report   report.Report
	ExitCode int
	Text     string
	// LawRefusals is the per-law per-file count the run measured, the rows a
	// ledger records under `laws` (§6.7). It is empty when the run judged no
	// laws or its delegated lint pass did not run.
	LawRefusals laws.FileCounts
	// LawFindings are the law pass's own findings, with positions: the ledger
	// subtracts exactly those from the adopter lint's findings, so a finding the
	// law pass did not count stays a `findings` row (M5-R9 F2, per instance).
	LawFindings []lawpass.LintIssue
	// DryRun is set for a --dry-run: Text is the plan, nothing ran, and there
	// is no report to write.
	DryRun bool
}

type planned struct {
	layer   Layer
	inRange bool
	cfg     LayerConfig
}

func (p planned) enabled() bool { return p.cfg.Enabled }

// Execute plans and runs the gate. A run refused or stopped before any layer
// ran returns an error carrying its exit code (§12.2: 2, 3 or 4). A run that
// starts returns a Run, whose exit code is 0 or 1, and whose report the caller
// writes.
func Execute(ctx context.Context, cfg Config, opts Options, d Deps) (*Run, error) {
	fillDefaultDeps(&d)
	if err := check(d.Layers); err != nil {
		return nil, exitf(ExitEnv, "%v", err)
	}
	sel, err := normalizeOnly(d.Layers, cfg, opts)
	if err != nil {
		return nil, err
	}
	opts.Only = sel.only
	only := reportOnly(d.Layers, cfg, opts, sel)
	base := cfg.base(opts.Base)
	plan := makePlan(d.Layers, cfg, opts, sel)
	if run, err := tryDryRun(cfg, opts, d, plan); run != nil || err != nil {
		return run, err
	}
	return executeRun(ctx, cfg, opts, d, base, plan, only)
}

// reportOnly is the report's optional only field. It is the normalized explicit
// selection in config order when a selection excludes an enabled layer in range
// or leaves the laws layer out; it is nil for a full run or a selection
// equivalent to the full enabled range with laws included.
func reportOnly(ls []Layer, cfg Config, opts Options, sel selection) []string {
	if len(opts.Only) == 0 {
		return nil
	}
	if !lawsInRange(opts) {
		return append([]string(nil), opts.Only...)
	}
	for _, l := range ls {
		if l.Tier() > opts.MaxTier || !cfg.layer(l.ID()).Enabled {
			continue
		}
		if !sel.include[l.ID()] {
			return append([]string(nil), opts.Only...)
		}
	}
	return nil
}

// makePlan decides, for each layer, whether it is in range (§3.2, §3.5) and
// what its switch says.
func makePlan(ls []Layer, cfg Config, opts Options, sel selection) []planned {
	out := make([]planned, 0, len(ls))
	selected := len(opts.Only) > 0
	for _, l := range ls {
		in := l.Tier() <= opts.MaxTier
		if selected {
			in = in && sel.include[l.ID()]
		}
		out = append(out, planned{layer: l, inRange: in, cfg: cfg.layer(l.ID())})
	}
	return out
}

// selection is the normalized --only request: explicit names in config/plan
// order (laws last), and every layer to run including Needs closure.
type selection struct {
	only    []string
	include map[string]bool
}

// normalizeOnly splits repeated and comma-separated --only values, deduplicates
// and orders them to the configured layer order, includes each layer's Needs
// closure, and fails closed (exit 2) on an empty token, unknown layer, disabled
// layer or a layer above --max-tier. Runtime SkipHere is not config-disabled
// and stays an in-range skip. No selection means the full range.
func normalizeOnly(ls []Layer, cfg Config, opts Options) (selection, error) {
	sel := selection{include: map[string]bool{}}
	if len(opts.Only) == 0 {
		return sel, nil
	}
	raw, err := splitOnly(opts.Only)
	if err != nil {
		return selection{}, exitf(ExitConfig, "--only: %v", err)
	}
	known, order := layerIndex(ls)
	requested, wantLaws, err := resolveOnly(ls, known, raw, sel.include)
	if err != nil {
		return selection{}, err
	}
	sel.only = explicitOrder(order, requested, wantLaws)
	if err := validateOnly(known, order, sel.include, cfg, opts.MaxTier); err != nil {
		return selection{}, err
	}
	return sel, nil
}

func layerIndex(ls []Layer) (map[string]Layer, []string) {
	known := map[string]Layer{}
	order := make([]string, 0, len(ls))
	for _, l := range ls {
		known[l.ID()] = l
		order = append(order, l.ID())
	}
	return known, order
}

func resolveOnly(ls []Layer, known map[string]Layer, raw []string, include map[string]bool) (map[string]bool, bool, error) {
	requested := map[string]bool{}
	wantLaws := false
	for _, name := range raw {
		if name == LawsLayer {
			wantLaws = true
			continue
		}
		if _, ok := known[name]; !ok {
			return nil, false, noSuchLayer(ls, name)
		}
		requested[name] = true
		addWithNeeds(known, name, include)
	}
	return requested, wantLaws, nil
}

func explicitOrder(order []string, requested map[string]bool, wantLaws bool) []string {
	var out []string
	for _, id := range order {
		if requested[id] {
			out = append(out, id)
		}
	}
	if wantLaws {
		out = append(out, LawsLayer)
	}
	return out
}

func validateOnly(known map[string]Layer, order []string, include map[string]bool, cfg Config, maxTier int) error {
	for _, id := range order {
		if !include[id] {
			continue
		}
		if lc := cfg.layer(id); !lc.Enabled {
			return disabledLayer(id, lc)
		}
		if l := known[id]; l.Tier() > maxTier {
			return exitf(ExitConfig, "layer %s is tier %d, above --max-tier %d", id, l.Tier(), maxTier)
		}
	}
	return nil
}

// splitOnly turns repeated/comma-separated --only values into trimmed tokens
// and rejects an empty token.
func splitOnly(vals []string) ([]string, error) {
	var out []string
	for _, v := range vals {
		for part := range strings.SplitSeq(v, ",") {
			name := strings.TrimSpace(part)
			if name == "" {
				return nil, errors.New("empty layer name")
			}
			out = append(out, name)
		}
	}
	return out, nil
}

func disabledLayer(id string, lc LayerConfig) error {
	if lc.Reason != "" {
		return exitf(ExitConfig, "layer %s is disabled: %s", id, lc.Reason)
	}
	return exitf(ExitConfig, "layer %s is disabled", id)
}

// lawsInRange reports whether this run judges the laws layer: a full run or a
// selection that includes the laws pseudo-layer.
func lawsInRange(opts Options) bool {
	return len(opts.Only) == 0 || slices.Contains(opts.Only, LawsLayer)
}

func noSuchLayer(ls []Layer, only string) error {
	var names []string
	for _, l := range ls {
		names = append(names, l.ID())
	}
	return exitf(ExitConfig, "--only %q: no such layer; layers are %s, %s", only, strings.Join(names, ", "), LawsLayer)
}

// addWithNeeds adds a layer to the set, and then the layers it needs.
func addWithNeeds(known map[string]Layer, id string, set map[string]bool) {
	if set[id] {
		return
	}
	set[id] = true
	for _, n := range known[id].Needs() {
		addWithNeeds(known, n, set)
	}
}

// layerSlot is one plan-indexed result and duration. Slots are pre-allocated
// in plan order so concurrent lanes write their own slots and join before
// report assembly.
type layerSlot struct {
	result   Result
	duration time.Duration
	filled   bool
}

// parallelRange finds the hygiene lane and the serial tests -> coverage -> crap
// chain at the head of the plan. It is true only when both hygiene and tests
// are scheduled (in range and enabled); coverage and crap are included while
// they follow tests in plan order. Any other arrangement runs sequentially.
func parallelRange(plan []planned) (int, bool) {
	if len(plan) < 2 {
		return 0, false
	}
	if plan[0].layer.ID() != "hygiene" || plan[1].layer.ID() != "tests" {
		return 0, false
	}
	if !wantsWork(plan[0]) || !wantsWork(plan[1]) {
		return 0, false
	}
	end := 1
	for end+1 < len(plan) && isChainLayer(plan[end+1].layer.ID()) {
		end++
	}
	return end, true
}

func wantsWork(p planned) bool { return p.inRange && p.enabled() }

func isChainLayer(id string) bool { return id == "coverage" || id == "crap" }

// runLayers runs every layer in range in gate order, each judged (§3.5): a
// failure does not stop the layers that do not depend on it. When hygiene and
// the tests chain are both scheduled, hygiene runs concurrently beside the
// serial chain; results and durations land in plan-order slots so assembly is
// deterministic. It returns the plan-order runs, whether --fail-fast stopped
// the run, and the vulnerability DB timestamp.
func runLayers(ctx context.Context, env *Env, plan []planned, opts Options) ([]report.Layer, bool, string) {
	slots := make([]layerSlot, len(plan))
	outcomes := map[string]Outcome{}
	stopped := false
	next := 0
	if end, ok := parallelRange(plan); ok {
		stopped = runParallel(ctx, env, plan[:end+1], opts, slots[:end+1], outcomes)
		next = end + 1
	}
	for i := next; i < len(plan); i++ {
		p := plan[i]
		if !p.inRange {
			continue
		}
		slot := timedLayerResult(ctx, env, p, outcomes, stopped)
		slots[i] = slot
		outcomes[p.layer.ID()] = slot.result.Outcome
		stopped = stopped || stopsRun(p, slot.result, opts)
	}
	layers, vulnDB := collectRuns(plan, slots)
	return layers, stopped, vulnDB
}

// runParallel runs hygiene and the tests chain in two goroutines, joins both,
// and merges into plan-order slots. Hygiene failing under --fail-fast cancels
// the later chain's context; the earlier hygiene lane is always awaited so a
// later failure never discards an earlier layer's result.
func runParallel(ctx context.Context, env *Env, plan []planned, opts Options, slots []layerSlot, outcomes map[string]Outcome) bool {
	chainCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	chainSlots := make([]layerSlot, len(plan))
	var hygiene layerSlot
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		hygiene = timedLayerResult(ctx, env, plan[0], map[string]Outcome{}, false)
		if stopsRun(plan[0], hygiene.result, opts) {
			cancel()
		}
	}()
	go func() {
		defer wg.Done()
		runChain(chainCtx, env, plan, chainSlots)
	}()
	wg.Wait()
	return mergeParallel(ctx, env, plan, opts, hygiene, chainSlots, slots, outcomes)
}

// runChain runs tests -> coverage -> crap in plan order in its own goroutine.
// A canceled chain context (hygiene stopped under --fail-fast) leaves the
// remaining slots unfilled for mergeParallel to mark not-reached.
func runChain(ctx context.Context, env *Env, plan []planned, slots []layerSlot) {
	outcomes := map[string]Outcome{}
	for i := 1; i < len(plan); i++ {
		if ctx.Err() != nil {
			return
		}
		p := plan[i]
		if !p.inRange {
			continue
		}
		slot := timedLayerResult(ctx, env, p, outcomes, false)
		slots[i] = slot
		outcomes[p.layer.ID()] = slot.result.Outcome
	}
}

// mergeParallel joins the two lanes into plan-order slots deterministically.
// Under --fail-fast the first stopping layer in plan order wins; every later
// in-range slot becomes skip/not-run/not-reached through layerResult with
// stopped=true, exactly as the sequential runner would decide, regardless of
// which goroutine finished first.
func mergeParallel(ctx context.Context, env *Env, plan []planned, opts Options, hygiene layerSlot, chainSlots, slots []layerSlot, outcomes map[string]Outcome) bool {
	stopped := false
	for i, p := range plan {
		if !p.inRange {
			continue
		}
		slot := hygiene
		if i > 0 {
			slot = chainSlots[i]
		}
		if stopped || !slot.filled {
			slot = layerSlot{result: layerResult(ctx, env, p, outcomes, true)}
		}
		slots[i] = slot
		outcomes[p.layer.ID()] = slot.result.Outcome
		stopped = stopped || stopsRun(p, slot.result, opts)
	}
	return stopped
}

func timedLayerResult(ctx context.Context, env *Env, p planned, outcomes map[string]Outcome, stopped bool) layerSlot {
	started := time.Now()
	res := layerResult(ctx, env, p, outcomes, stopped)
	return layerSlot{result: res, duration: time.Since(started), filled: true}
}

func collectRuns(plan []planned, slots []layerSlot) ([]report.Layer, string) {
	layers := make([]report.Layer, 0, len(plan))
	vulnDB := ""
	for i, p := range plan {
		if !p.inRange {
			continue
		}
		slot := slots[i]
		entry := reportEntry(p, slot.result)
		secs := slot.duration.Seconds()
		entry.Seconds = &secs
		layers = append(layers, entry)
		if slot.result.VulnDBTimestamp != "" {
			vulnDB = slot.result.VulnDBTimestamp
		}
	}
	return layers, vulnDB
}

// skip says whether the runner skips a layer, and why: the layer is switched
// off, or it says it may not run here.
func (p planned) skip(env *Env) (reason string, skipped bool) {
	if !p.enabled() {
		return p.skipReason(), true
	}
	if s, ok := p.layer.(Skipper); ok {
		reason = s.SkipHere(env)
	}
	return reason, reason != ""
}

// layerResult is what a layer in range gets: a skip when it is switched off or may not run here, not-run
// when it has no command, not-reached when --fail-fast stopped the run or a layer
// it needs did not pass, and otherwise its own judged result.
func layerResult(ctx context.Context, env *Env, p planned, outcome map[string]Outcome, stopped bool) Result {
	l := p.layer
	if reason, skipped := p.skip(env); skipped {
		return Result{Outcome: Skip, Reason: reason}
	}
	switch {
	case !hasCommand(l):
		// Before the needs rule and --fail-fast: not-run is "no command
		// mapped", not-reached is "has a command, but a layer it needs did
		// not pass" (§3.3).
		return NoCommand(l.ID())
	case stopped:
		return Result{Outcome: NotReached, Reason: "--fail-fast stopped the run before this layer"}
	}
	if n := unmet(l, outcome); n != "" {
		return Result{Outcome: NotReached, Reason: fmt.Sprintf("needs %s, which is %s", n, describe(outcome[n]))}
	}
	return judge(l, l.Run(ctx, env))
}

// skipReason is why a layer switched off in go-tops.yaml is skipped.
func (p planned) skipReason() string {
	if p.cfg.Reason == "" {
		return "disabled in go-tops.yaml"
	}
	return p.cfg.Reason
}

// reportEntry is the report's entry for a layer and its result. A skipped layer
// carries the expiry of its switch.
func reportEntry(p planned, res Result) report.Layer {
	entry := report.Layer{ID: p.layer.ID(), Tier: p.layer.Tier(), Outcome: string(res.Outcome), Reason: res.Reason, Details: res.Details}
	if !p.enabled() {
		entry.Expires = p.cfg.Expires
	}
	return entry
}

// stopsRun reports whether a layer's result stops the run under --fail-fast: an
// enabled layer that failed, did not run or lacks a tool.
func stopsRun(p planned, res Result, opts Options) bool {
	return opts.FailFast && p.enabled() && (res.Outcome == Fail || res.Outcome == NotRun || res.Outcome == ToolMissing)
}

func describe(o Outcome) string {
	if o == "" {
		return "not in this run"
	}
	return string(o)
}

// unmet returns the first layer l needs that did not pass, or "".
func unmet(l Layer, outcome map[string]Outcome) string {
	for _, n := range l.Needs() {
		if outcome[n] != Pass {
			return n
		}
	}
	return ""
}

// judge refuses a result no layer may return. An empty or invalid result is
// no result (§3.4 rule 5): the layer fails, and says why in details.error,
// the form of the report schema for a failed layer that has no figures. skip
// and not-reached belong to the runner, and vacuous is for the empty mutation
// diff only (§3.3).
func judge(l Layer, r Result) Result {
	bad := func(format string, a ...any) Result {
		msg := fmt.Sprintf(format, a...) + "; an empty or invalid result is a failure"
		return Result{Outcome: Fail, Reason: msg, Details: map[string]any{"error": msg}}
	}
	switch {
	case !r.Outcome.valid():
		return bad("the %s layer returned no valid outcome (%q)", l.ID(), r.Outcome)
	case r.Outcome == Skip || r.Outcome == NotReached:
		return bad("the %s layer returned %s, which only the runner decides", l.ID(), r.Outcome)
	case r.Outcome == Vacuous && l.ID() != "mutation":
		return bad("the %s layer returned vacuous, which only an empty mutation diff may be (§3.3)", l.ID())
	}
	return r
}
