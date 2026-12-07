package main

import (
	"os"
	"path/filepath"
	"testing"
)

func pinTree(t *testing.T, doc, mod string) string {
	t.Helper()
	dir := t.TempDir()
	if doc != "" {
		if err := os.WriteFile(filepath.Join(dir, "GO-TOPS.md"), []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if mod != "" {
		if err := os.MkdirAll(filepath.Join(dir, "tools"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "tools", "go.mod"), []byte(mod), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCheckComparesTheGotopsPin(t *testing.T) {
	doc := "3. **`gotops` and pinned tools.** `gotops` v0.0.0-1 (pinned in tools/go.mod).\n"
	mod := "module example.com/tools\n\nrequire github.com/Hedronite/go-tops v0.0.0-1 // indirect\n"
	if err := checkGoTopsPin(pinTree(t, doc, mod)); err != nil {
		t.Fatalf("equal pins: %v", err)
	}
	mismatch := "module example.com/tools\n\nrequire github.com/Hedronite/go-tops v0.0.0-2 // indirect\n"
	if err := checkGoTopsPin(pinTree(t, doc, mismatch)); err == nil {
		t.Fatal("mismatched pins passed")
	}
	for name, dir := range map[string]string{
		"no record":     pinTree(t, "", mod),
		"no tools":      pinTree(t, doc, ""),
		"no doc pin":    pinTree(t, "no pin here", mod),
		"no module pin": pinTree(t, doc, "module example.com/tools\n"),
	} {
		if err := checkGoTopsPin(dir); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
