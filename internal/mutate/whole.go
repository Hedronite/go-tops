package mutate

import (
	"context"
	"fmt"
	"strings"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/gobuild"
)

// WholeModule is the scope of a tier 2 run (§6.4): every line of every
// production file, so the mutators, statuses and keys are those of tier 1 and
// no mutant is left out. The files are the ones the diff of tier 1 can name.
func WholeModule(ctx context.Context, ex gate.Executor, dir string, build gobuild.Build) (DiffResult, error) {
	head, err := HeadCommit(ctx, ex, dir)
	if err != nil {
		return DiffResult{}, err
	}
	idx, err := ScanModule(dir)
	if err != nil {
		return DiffResult{}, err
	}
	lines := map[string]map[int]bool{}
	for _, rel := range idx.Files() {
		addAllFileLines(dir, rel, lines)
	}
	return classifyDiff(dir, "HEAD", head, "", "", "", lines, nil, build)
}

// HeadCommit is the commit checked out in dir.
func HeadCommit(ctx context.Context, ex gate.Executor, dir string) (string, error) {
	res, err := overlayExecutor(ex).Run(ctx, gate.Cmd{Dir: dir, Argv: []string{"git", "rev-parse", "HEAD"}})
	if err != nil {
		return "", fmt.Errorf("read HEAD: %w", err)
	}
	if res.ExitCode != 0 {
		return "", fmt.Errorf("read HEAD: %s", strings.TrimSpace(string(res.Stderr)))
	}
	return strings.TrimSpace(string(res.Stdout)), nil
}
