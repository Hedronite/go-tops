package gate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Hedronite/go-tops/internal/laws"
)

func TestApplyRatchetHeldIfReadySkipsHard(t *testing.T) {
	in := []laws.Result{{ID: "G-12", Verdict: laws.Refuse}}
	got := applyRatchetHeldIfReady(Config{Enforce: "hard"}, false, t.TempDir(), in, laws.FileCounts{"G-12": {"a.go": 1}})
	if got[0].Verdict != laws.Refuse {
		t.Fatalf("hard: %+v", got[0])
	}
}

func TestApplyRatchetHeldIfReadyRewrites(t *testing.T) {
	dir := t.TempDir()
	writeHeldLedger(t, dir, 2)
	in := []laws.Result{{ID: "G-12", Verdict: laws.Refuse}}
	ref := laws.FileCounts{"G-12": {"a.go": 2}}
	got := applyRatchetHeldIfReady(Config{Enforce: "ratchet"}, false, dir, in, ref)
	if got[0].Verdict != laws.Held {
		t.Fatalf("ratchet: %+v", got[0])
	}
}

func TestApplyRatchetHeldIfReadyBadLedger(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".go-tops", "baseline.json")
	if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(base, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	in := []laws.Result{{ID: "G-12", Verdict: laws.Refuse}}
	ref := laws.FileCounts{"G-12": {"a.go": 1}}
	got := applyRatchetHeldIfReady(Config{Enforce: "ratchet"}, false, dir, in, ref)
	if got[0].Verdict != laws.Refuse {
		t.Fatalf("parse error: %+v", got[0])
	}
}

func TestApplyRatchetHeldIfReadyEmptyLawsKind(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".go-tops", "baseline.json")
	if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
		t.Fatal(err)
	}
	raw := `{
  "build": {"goos":"linux","goarch":"amd64","tags":[],"cgo_enabled":true},
  "judged_laws": 0,
  "ledger": {}
}`
	if err := os.WriteFile(base, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	in := []laws.Result{{ID: "G-12", Verdict: laws.Refuse}}
	ref := laws.FileCounts{"G-12": {"a.go": 1}}
	got := applyRatchetHeldIfReady(Config{Enforce: "ratchet"}, false, dir, in, ref)
	if got[0].Verdict != laws.Refuse {
		t.Fatalf("empty laws kind: %+v", got[0])
	}
}

func TestApplyRatchetHeldIfReadyWhenStopped(t *testing.T) {
	dir := t.TempDir()
	writeHeldLedger(t, dir, 2)
	in := []laws.Result{{ID: "G-12", Verdict: laws.Refuse}}
	ref := laws.FileCounts{"G-12": {"a.go": 2}}
	got := applyRatchetHeldIfReady(Config{Enforce: "ratchet"}, true, dir, in, ref)
	if got[0].Verdict != laws.Refuse {
		t.Fatalf("stopped: %+v", got[0])
	}
}
