package laws

import "testing"

func TestTier3LawsUseTheReleaseLayers(t *testing.T) {
	base := []string{"G-02", "G-07", "G-08", "G-11", "G-12", "G-16", "G-17", "G-18", "G-19", "G-25", "G-26", "G-33", "G-34", "G-37", "G-38", "G-40", "G-42"}
	in := Input{
		Class: "library-core", MaxTier: 3, InRange: true, Reached: true,
		Required: base, ReleaseRequired: []string{"G-22", "G-35"},
		Evidence: Evidence{Tier3: map[string]Tier3Evidence{
			"G-35": {Ran: true, Instances: 1},
			"G-22": {Ran: true, Pass: true},
		}},
	}
	m := byID(Judge(in))
	if r := m["G-35"]; r.Verdict != Refuse || !r.Required {
		t.Fatalf("G-35 = %+v, want refuse and required at tier 3", r)
	}
	if r := m["G-22"]; r.Verdict != Allow || !r.Required {
		t.Fatalf("G-22 = %+v, want allow and required at tier 3", r)
	}

	in.MaxTier = 1
	m = byID(Judge(in))
	if r := m["G-35"]; !r.OutOfRange || r.Required {
		t.Fatalf("G-35 at tier 1 = %+v, want out of range and not required (no partial)", r)
	}
	if r := m["G-22"]; !r.OutOfRange || r.Required {
		t.Fatalf("G-22 at tier 1 = %+v, want out of range and not required", r)
	}
}

func TestTier3EvidenceMissingAndSoftPass(t *testing.T) {
	base := Input{Class: "library-core", MaxTier: 3, InRange: true, Reached: true, ReleaseRequired: []string{"G-35"}}
	m := byID(Judge(base))
	if r := m["G-35"]; r.Verdict != NotEvaluated || r.Reason != InputMissing {
		t.Fatalf("missing evidence = %+v", r)
	}
	base.Evidence = Evidence{Tier3: map[string]Tier3Evidence{"G-35": {Ran: false}}}
	if r := byID(Judge(base))["G-35"]; r.Verdict != NotEvaluated || r.Reason != InputMissing {
		t.Fatalf("unrun layer = %+v", r)
	}
	base.Evidence = Evidence{Tier3: map[string]Tier3Evidence{"G-35": {Ran: true, Pass: true, Instances: 1}}}
	m = byID(Judge(base))
	if r := m["G-35"]; r.Verdict != Refuse {
		t.Fatalf("soft law with an instance = %+v", r)
	}
	base.Evidence.Tier3["G-35"] = Tier3Evidence{Ran: true, Pass: true}
	if r := byID(Judge(base))["G-35"]; r.Verdict != Allow {
		t.Fatalf("clean soft law = %+v", r)
	}
}
