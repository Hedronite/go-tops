// Package apicompat is the Tier 3 release layer of GO_TOPS.md §7: a
// library-core module at v1 or later is compared with its previous release by
// gorelease. It feeds G-22.
package apicompat

import (
	"context"
	"strings"

	"github.com/Hedronite/go-tops/internal/gate"
)

// ID is the layer's name.
const ID = "api-compat"

const gorelease = "gorelease"

func init() { gate.Register(Layer{}) }

// Layer is the API compatibility layer.
type Layer struct{}

// ID implements gate.Layer.
func (Layer) ID() string { return ID }

// Tier implements gate.Layer.
func (Layer) Tier() int { return 3 }

// Needs implements gate.Layer.
func (Layer) Needs() []string { return nil }

// SkipHere reports that only a library-core module has a public API surface.
func (Layer) SkipHere(env *gate.Env) string {
	if env.Config.Class != "library-core" {
		return "class " + env.Config.Class + " has no public library API"
	}
	return ""
}

// Preflight resolves the pinned tool.
func (Layer) Preflight(ctx context.Context, env *gate.Env) error {
	return gate.PreflightTools(ctx, env, gorelease)
}

// Run implements gate.Layer.
func (Layer) Run(ctx context.Context, env *gate.Env) gate.Result {
	tool, err := env.Tools.Resolve(ctx, gorelease)
	if err != nil {
		return gate.MissingTool(gorelease, err)
	}
	out, stop := env.Step(ctx, nil, tool...)
	if stop != nil {
		return *stop
	}
	text := string(out.Stdout) + "\n" + string(out.Stderr)
	if strings.Contains(text, "Inferred base version: none") || strings.Contains(text, "could not find base version") {
		return gate.Result{Outcome: gate.Pass, Reason: "no previous release: gorelease inferred no base version (§7)"}
	}
	if strings.Contains(text, "Incompatible changes") || strings.Contains(text, "incompatible") {
		return gate.Result{Outcome: gate.Fail, Reason: "gorelease reports an incompatible API change: " + firstLine(text), Details: map[string]any{"error": strings.TrimSpace(text)}}
	}
	if out.ExitCode != 0 {
		return gate.Failf("gorelease exited %d: %s", out.ExitCode, firstLine(text))
	}
	return gate.Result{Outcome: gate.Pass, Details: map[string]any{"tool": gorelease}}
}

func firstLine(s string) string { return strings.TrimSpace(strings.SplitN(s, "\n", 2)[0]) }
