package laws

import (
	"context"
	"fmt"
	"maps"

	"github.com/Hedronite/go-tops/internal/analyzers/driver"
	"github.com/Hedronite/go-tops/internal/gobuild"
)

// RunnerResult is the outcome of facts plus in-process analyzers.
type RunnerResult struct {
	OK        bool
	ByLaw     map[string]int
	ByLawFile map[string]map[string]int
}

// GoEnvFunc returns go env GOVERSION (injectable for tests).
type GoEnvFunc func() (string, error)

// AnalyzerConfig is the repository configuration context passed to
// config-aware analyzers (G-27, G-43).
type AnalyzerConfig struct {
	Race      bool
	FuzzCalls []string
}

// Run evaluates fact laws and custom analyzers on the module at dir under the
// environment's own build.
func Run(ctx context.Context, dir, class string, goEnv GoEnvFunc) (RunnerResult, error) {
	return RunBuildConfig(ctx, dir, class, goEnv, gobuild.Build{}, AnalyzerConfig{})
}

// RunBuild is Run under one gobuild.Build (§6.4, G-42).
func RunBuild(ctx context.Context, dir, class string, goEnv GoEnvFunc, build gobuild.Build) (RunnerResult, error) {
	return RunBuildConfig(ctx, dir, class, goEnv, build, AnalyzerConfig{})
}

// RunBuildConfig is RunBuild with the repository configuration context that
// config-aware analyzers read from the driver.
func RunBuildConfig(ctx context.Context, dir, class string, goEnv GoEnvFunc, build gobuild.Build, cfg AnalyzerConfig) (RunnerResult, error) {
	byLaw := map[string]int{}

	facts, err := CheckFacts(ctx, dir, class, goEnv)
	if err != nil {
		return RunnerResult{}, fmt.Errorf("facts: %w", err)
	}
	maps.Copy(byLaw, facts)

	res, err := driver.RunBuildConfig(ctx, dir, &build, driver.Config{Race: cfg.Race, FuzzCalls: cfg.FuzzCalls})
	if err != nil {
		return RunnerResult{}, fmt.Errorf("analyzers: %w", err)
	}
	for id, n := range res.ByLaw {
		byLaw[id] += n
	}
	byFile := map[string]map[string]int{}
	maps.Copy(byFile, res.ByLawFile)
	for id, n := range facts {
		if n > 0 {
			if byFile[id] == nil {
				byFile[id] = map[string]int{}
			}
			byFile[id]["(module)"] += n
		}
	}

	return RunnerResult{OK: true, ByLaw: byLaw, ByLawFile: byFile}, nil
}
