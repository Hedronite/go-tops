package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var (
	goTopsPinRe = regexp.MustCompile("`gotops` (v[^ ]+) ")
	toolsPinRe  = regexp.MustCompile(`github\.com/Hedronite/go-tops\s+(v\S+)`)
)

// checkGoTopsPin compares the gotops version named by GO-TOPS.md item 3 with
// the version tools/go.mod pins (§11, §12.1). A repository without either file
// is not an adopter; one whose two pins disagree is refused.
func checkGoTopsPin(dir string) error {
	doc, err := os.ReadFile(filepath.Join(dir, "GO-TOPS.md"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	mod, err := os.ReadFile(filepath.Join(dir, "tools", "go.mod"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	dm := goTopsPinRe.FindSubmatch(doc)
	mm := toolsPinRe.FindSubmatch(mod)
	if dm == nil || mm == nil {
		return nil
	}
	if string(dm[1]) != string(mm[1]) {
		return fmt.Errorf("GO-TOPS.md item 3 pins gotops %s; tools/go.mod pins %s", dm[1], mm[1])
	}
	return nil
}
