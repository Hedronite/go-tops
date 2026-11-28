package laws

import "testing"

func TestLawHeldAtEntryPasses(t *testing.T) {
	run := map[string]int{"a.go": 2}
	ledger := map[string]int{"a.go": 2}
	if !lawHeldAtLedger(run, ledger) {
		t.Fatal("at entry should be held")
	}
}

func TestLawOneOverRefuses(t *testing.T) {
	run := map[string]int{"a.go": 3}
	ledger := map[string]int{"a.go": 2}
	if lawHeldAtLedger(run, ledger) {
		t.Fatal("over entry must not be held")
	}
}

func TestLawNewFileRefuses(t *testing.T) {
	run := map[string]int{"new.go": 1}
	if lawHeldAtLedger(run, nil) {
		t.Fatal("file with no entry starts at 0")
	}
}

func TestApplyRatchetHeldHardUnchanged(t *testing.T) {
	in := []Result{{ID: "G-12", Verdict: Refuse}}
	got := ApplyRatchetHeld("hard", in, FileCounts{"G-12": {"a.go": 1}}, FileCounts{"G-12": {"a.go": 1}})
	if got[0].Verdict != Refuse {
		t.Fatalf("hard: %+v", got[0])
	}
}

func TestApplyRatchetHeldRewritesFullyHeld(t *testing.T) {
	in := []Result{{ID: "G-12", Verdict: Refuse, Required: true}}
	ref := FileCounts{"G-12": {"a.go": 2, "b.go": 1}}
	led := FileCounts{"G-12": {"a.go": 2, "b.go": 3}}
	got := ApplyRatchetHeld("ratchet", in, ref, led)
	if got[0].Verdict != Held {
		t.Fatalf("got %+v", got[0])
	}
}

func TestApplyRatchetHeldLeavesPartialOver(t *testing.T) {
	in := []Result{{ID: "G-12", Verdict: Refuse}}
	ref := FileCounts{"G-12": {"a.go": 1, "b.go": 2}}
	led := FileCounts{"G-12": {"a.go": 1, "b.go": 1}}
	got := ApplyRatchetHeld("ratchet", in, ref, led)
	if got[0].Verdict != Refuse {
		t.Fatalf("got %+v", got[0])
	}
}

func TestApplyRatchetHeldNoPerFileLeavesRefuse(t *testing.T) {
	in := []Result{{ID: "G-34", Verdict: Refuse}}
	got := ApplyRatchetHeld("ratchet", in, nil, FileCounts{"G-34": {"x.go": 0}})
	if got[0].Verdict != Refuse {
		t.Fatalf("hygiene refuse without counts stays refuse: %+v", got[0])
	}
}
