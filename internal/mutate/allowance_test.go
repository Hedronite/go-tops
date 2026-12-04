package mutate

import (
	"strings"
	"testing"
)

func survivorOf(file, mutator string, explained bool) Survivor {
	s := Survivor{Key: SurvivorKey{File: file, Function: "F", Mutator: mutator, LineHash: "h"}, Status: "LIVED"}
	if explained {
		by := "ledger"
		s.Explained = &by
	}
	return s
}

// §6.7: equality, with the one allowance of a key that timed out in the
// recording run, which may be counted or not.
func TestAProvisionalRecordAllowsOnlyTimedOutKeys(t *testing.T) {
	loose := survivorOf("a.go", "LOOSE", false)
	ev := Evaluation{
		Survivors: []Survivor{
			survivorOf("a.go", "X", false), loose,
			survivorOf("a.go", "EXPLAINED", true), survivorOf("b.go", "EXEMPT", false), survivorOf("c.go", "Y", false),
		},
		Exempt: []string{survivorOf("b.go", "EXEMPT", false).Key.String()},
	}
	if got := ev.UnexplainedByFile(); len(got) != 2 || got["a.go"] != 2 || got["c.go"] != 1 {
		t.Fatalf("by file %v", got)
	}
	timedOut := []string{loose.Key.String()}
	for name, c := range map[string]struct {
		files map[string]int
		ok    bool
	}{
		"exact":                {map[string]int{"a.go": 2, "c.go": 1}, true},
		"the loose one absent": {map[string]int{"a.go": 1, "c.go": 1}, true},
		"two below":            {map[string]int{"c.go": 1}, false},
		"above":                {map[string]int{"a.go": 3, "c.go": 1}, false},
		"a file with no entry": {map[string]int{"a.go": 2}, false},
		"an entry for nothing": {map[string]int{"a.go": 2, "c.go": 1, "gone.go": 1}, false},
	} {
		got := Allowance{Recorded: true, Files: c.files, TimedOut: timedOut}.Differs(ev)
		if (len(got) == 0) != c.ok {
			t.Errorf("%s: %v", name, got)
		}
	}
	if got := (Allowance{}).Differs(ev); len(got) != 1 || !strings.Contains(got[0], "no survivors record") {
		t.Errorf("no record: %v", got)
	}
	over := Allowance{Recorded: true, Files: map[string]int{"a.go": 2, "c.go": 1}}.Over(ev)
	if len(over) != 0 {
		t.Errorf("at the entries: %v", over)
	}
	if got := (Allowance{Files: map[string]int{"a.go": 9}}).Over(ev); len(got) != 2 {
		t.Errorf("not recorded: %v", got)
	}
}

// With no entry for a file, one survivor is one too many; an entry holds it.
func TestOverHoldsEachFileToItsEntry(t *testing.T) {
	ev := Evaluation{Survivors: []Survivor{survivorOf("a.go", "X", false), survivorOf("a.go", "Y", false), survivorOf("b.go", "X", false)}}
	got := Allowance{Recorded: true, Files: map[string]int{"a.go": 1, "b.go": 1}}.Over(ev)
	if len(got) != 1 || got[0] != "a.go: 2 unexplained survivor(s), over its survivors entry of 1" {
		t.Errorf("%v", got)
	}
}
