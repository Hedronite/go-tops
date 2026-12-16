// Package config carries the repository configuration that config-aware
// analyzers read (G-27, G-43). The driver sets it before analysis and clears it
// after, so analyzers read the effective run settings without reloading
// go-tops.yaml themselves.
package config

import (
	"slices"
	"sync/atomic"
)

// Config is the configuration context the driver hands to analyzers.
type Config struct {
	// ModuleDir is the module root the run analyses.
	ModuleDir string
	// Race is gates.tests.race from the effective configuration.
	Race bool
	// FuzzCalls is layers.fuzz.calls from the effective configuration.
	FuzzCalls []string
}

var current atomic.Pointer[Config]

// Set makes c the active configuration for the run. It copies the slices so
// later caller edits cannot change what analyzers read.
func Set(c Config) {
	c.FuzzCalls = slices.Clone(c.FuzzCalls)
	current.Store(&c)
}

// Load returns the active configuration, or its zero value when none is set.
func Load() Config {
	c := current.Load()
	if c == nil {
		return Config{}
	}
	out := *c
	out.FuzzCalls = slices.Clone(c.FuzzCalls)
	return out
}

// Reset clears the active configuration after a run.
func Reset() { current.Store(nil) }
