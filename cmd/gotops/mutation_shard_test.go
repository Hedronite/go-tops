package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// §6.4: with the mutation gate off a shard runs no mutant, writes no result and
// says why.
func TestMutationShardSkipsWithTheReasonWhileTheGateIsOff(t *testing.T) {
	dir := tierTwoRepo(t, "")
	cfg := fileBytes(t, dir, "go-tops.yaml") + "gates:\n  mutation: {enabled: false, reason: \"the engine is not wired yet\", expires: \"2099-01-01\"}\n"
	writeFile(t, dir, "go-tops.yaml", cfg)
	code, stdout, stderr := gotopsIn(t, dir, "mutation-shard", "--shard", "2/3")
	if code != 0 || stdout != "shard 2 of 3 skipped: the mutation gate is off: the engine is not wired yet\n" {
		t.Fatalf("%d %q %q", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, ".go-tops")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a skipped shard left .go-tops: %v", err)
	}
}
