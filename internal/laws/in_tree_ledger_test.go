package laws

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInTreeLawCountsDefaultBaselinePath(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, defaultLedgerPath)
	if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
		t.Fatal(err)
	}
	raw := `{
  "build": {"goos":"linux","goarch":"amd64","tags":[],"cgo_enabled":true},
  "judged_laws": 1,
  "ledger": {"laws": {"G-12": {"a.go": 2}}}
}`
	if err := os.WriteFile(base, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := InTreeLawCounts(dir)
	if err != nil || got["G-12"]["a.go"] != 2 {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestInTreeLawCountsCustomBaselineFromConfig(t *testing.T) {
	dir := t.TempDir()
	rel := "ledger/custom.json"
	if err := os.MkdirAll(filepath.Join(dir, "ledger"), 0o755); err != nil {
		t.Fatal(err)
	}
	raw := `{
  "build": {"goos":"linux","goarch":"amd64","tags":[],"cgo_enabled":true},
  "judged_laws": 1,
  "ledger": {"laws": {"G-11": {"b.go": 1}}}
}`
	if err := os.WriteFile(filepath.Join(dir, rel), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go-tops.yaml"), []byte("baseline: "+rel+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := InTreeLawCounts(dir)
	if err != nil || got["G-11"]["b.go"] != 1 {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestInTreeLawCountsMissingLedgerIsNil(t *testing.T) {
	got, err := InTreeLawCounts(t.TempDir())
	if err != nil || got != nil {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestInTreeLawCountsEmptyLawsIsNil(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, defaultLedgerPath)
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
	got, err := InTreeLawCounts(dir)
	if err != nil || got != nil {
		t.Fatalf("got=%v err=%v", got, err)
	}
}
