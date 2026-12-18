package laws

import "github.com/Hedronite/go-tops/internal/lawpass"

// Input is what the laws layer needs to know about the run.
type Input struct {
	Class   string
	MaxTier int
	// InRange is false when --only left the laws layer out of the run.
	InRange bool
	// Reached is false when --fail-fast stopped the run before the laws layer.
	Reached bool
	// Required is the profile's laws.required plus any IDs go-tops.yaml adds.
	Required []string
	// ReleaseRequired is laws.release_required: judged at tier 3 only.
	ReleaseRequired []string
	Evidence        Evidence
}

// Result is one law's outcome in one run.
type Result struct {
	ID       string
	Verdict  Verdict
	Reason   Reason // set exactly when Verdict is NotEvaluated
	Reader   Reader
	Required bool
	// OutOfRange: the run's range leaves the law out, by --max-tier or by
	// --only (§3.2, §3.5). The verdict is then not-evaluated, input_missing.
	OutOfRange bool
}

var analyzerLaws = map[string]bool{
	"G-05": true, "G-06": true, "G-08": true, "G-13": true, "G-15": true,
	"G-17": true, "G-19": true, "G-20": true, "G-23": true, "G-24": true,
	"G-25": true, "G-26": true, "G-27": true, "G-31": true, "G-32": true,
	"G-33": true, "G-38": true, "G-39": true, "G-42": true, "G-43": true,
	"G-44": true, "G-45": true, "G-46": true,
}

// Judge applies all v0.1 readers: analyzers and facts, delegated lint, hygiene.
func Judge(in Input) []Result {
	req := map[string]bool{}
	for _, id := range in.Required {
		req[id] = true
	}
	if in.MaxTier >= 3 {
		for _, id := range in.ReleaseRequired {
			req[id] = true
		}
	}
	applicable := Applicable(in.Class)
	out := make([]Result, 0, len(applicable))
	for _, l := range applicable {
		r := Result{ID: l.ID, Verdict: NotEvaluated, Reader: l.Reader, Required: req[l.ID]}
		switch {
		case !in.InRange || l.Tier > in.MaxTier:
			r.Reason, r.OutOfRange = InputMissing, true
		case !in.Reached:
			r.Reason = InputMissing
		default:
			judgeOne(&r, l, in)
		}
		out = append(out, r)
	}
	return out
}

func judgeOne(r *Result, l Law, in Input) {
	switch l.ID {
	case "G-22", "G-35":
		judgeTier3(r, l.ID, in.Evidence)
	case "G-34":
		judgeHygienePair(r, in.Evidence.Hygiene, in.Evidence.Hygiene.TidyPass && in.Evidence.Hygiene.VerifyPass)
	case "G-40":
		judgeHygienePair(r, in.Evidence.Hygiene, in.Evidence.Hygiene.VulnsPass)
	default:
		if lawpass.IsToolLaw(l.ID) {
			judgeTool(r, l.ID, in.Evidence)
			return
		}
		if analyzerLaws[l.ID] {
			judgeAnalyzer(r, l.ID, in.Evidence)
			return
		}
		r.Reason = NoReader
	}
}

func judgeTier3(r *Result, id string, ev Evidence) {
	t, ok := ev.Tier3[id]
	if !ok || !t.Ran {
		r.Reason = InputMissing
		return
	}
	if t.Pass && t.Instances == 0 {
		r.Verdict = Allow
		return
	}
	r.Verdict = verdictFor(id, ev, max(t.Instances, 1))
}

func judgeHygienePair(r *Result, h HygieneEvidence, ok bool) {
	if !h.Ran {
		r.Reason = InputMissing
		return
	}
	if ok {
		r.Verdict = Allow
		r.Reason = ""
		return
	}
	r.Verdict = Refuse
	r.Reason = ""
}

func judgeTool(r *Result, id string, ev Evidence) {
	if !ev.LintPassOK {
		r.Reason = InputMissing
		return
	}
	count := ev.Lint.ByLaw[id]
	if id == "G-11" && ev.AnalyzersOK {
		count += ev.Analyzers["G-11"]
	}
	r.Verdict = verdictFor(id, ev, count)
}

func judgeAnalyzer(r *Result, id string, ev Evidence) {
	if !ev.AnalyzersOK {
		r.Reason = InputMissing
		return
	}
	r.Verdict = verdictFor(id, ev, ev.Analyzers[id])
}

func verdictFor(id string, ev Evidence, instances int) Verdict {
	switch {
	case instances == 0:
		return Allow
	case lawSeverity(id) == SeverityR:
		return Refuse
	case acksCover(id, ev):
		return Ack
	default:
		return Refuse
	}
}

func lawSeverity(id string) Severity {
	for _, l := range Catalog() {
		if l.ID == id {
			return l.Severity
		}
	}
	return SeverityR
}
