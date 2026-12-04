package gate

import (
	"context"
	"errors"
	"strings"
)

// Step runs one argv step of a layer in the repository, with extra environment
// entries. The second value, when not nil, is the layer's result because the
// step could not run at all: a missing program is tool-missing. A step that ran
// and exited non-zero is an Output, which the layer judges.
func (e *Env) Step(ctx context.Context, extraEnv []string, argv ...string) (Output, *Result) {
	out, err := e.Exec.Run(ctx, Cmd{Dir: e.Dir, Argv: argv, Env: extraEnv})
	if errors.Is(err, ErrNotFound) {
		r := MissingTool(argv[0], err)
		return out, &r
	}
	if err != nil {
		r := Failf("%s did not run: %v", strings.Join(argv, " "), err)
		return out, &r
	}
	return out, nil
}
